package download

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/xxanqw/gtasa-open-downgrader/internal/applog"
	"github.com/xxanqw/gtasa-open-downgrader/internal/fsutil"
)

const maxBrowserArchive = 512 << 20

type observedDownload struct {
	info    os.FileInfo
	since   time.Time
	members []browserFolderFile
}

// DownloadWatch observes a requested archive and browser duplicate names. On
// macOS it also observes folders created when the browser unpacks a ZIP.
type DownloadWatch struct {
	directory string
	names     *regexp.Regexp
	folders   *regexp.Regexp
	baseline  map[string]os.FileInfo
	observed  map[string]observedDownload
	rejected  map[string]os.FileInfo
}

func WatchDownloads(directory, filename string) (*DownloadWatch, error) {
	return watchDownloads(directory, filename, runtime.GOOS == "darwin")
}

func watchDownloads(directory, filename string, unpackedZIPs bool) (*DownloadWatch, error) {
	if filepath.Base(filename) != filename || filename == "." || filename == "" {
		return nil, fmt.Errorf("invalid browser archive filename")
	}
	ext := filepath.Ext(filename)
	if !strings.EqualFold(ext, ".zip") && !strings.EqualFold(ext, ".7z") {
		return nil, fmt.Errorf("browser download must be a ZIP or 7z archive")
	}
	info, err := os.Stat(directory)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("browser download location is not a directory")
	}
	prefix := `(?i)^` + regexp.QuoteMeta(strings.TrimSuffix(filename, ext))
	w := &DownloadWatch{directory: directory, names: regexp.MustCompile(prefix + `(?: ?\([0-9]+\)|\.[0-9]+)?` + regexp.QuoteMeta(ext) + `$`), observed: map[string]observedDownload{}, rejected: map[string]os.FileInfo{}}
	if unpackedZIPs && strings.EqualFold(ext, ".zip") {
		w.folders = regexp.MustCompile(prefix + `(?: ?\([0-9]+\)|[. ][0-9]+)?$`)
	}
	files, err := w.files()
	if err != nil {
		return nil, err
	}
	w.baseline = files
	return w, nil
}

func (w *DownloadWatch) files() (map[string]os.FileInfo, error) {
	entries, err := os.ReadDir(w.directory)
	if err != nil {
		return nil, err
	}
	files := map[string]os.FileInfo{}
	for _, entry := range entries {
		archive := entry.Type().IsRegular() && w.names.MatchString(entry.Name())
		folder := entry.IsDir() && w.folders != nil && w.folders.MatchString(entry.Name())
		if !archive && !folder {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		if archive && info.Mode().IsRegular() || folder && info.IsDir() {
			files[entry.Name()] = info
		}
	}
	return files, nil
}

func (w *DownloadWatch) Wait(ctx context.Context, destination, checksum string, notify func(string)) (resultErr error) {
	ctx, finish := applog.Begin(ctx, "browser.watch", "directory", w.directory, "filename_pattern", w.names.String(), "destination", destination, "expected_sha256", checksum)
	defer func() { finish(resultErr) }()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		files, err := w.files()
		if err != nil {
			return fmt.Errorf("watch browser downloads: %w", err)
		}
		for name, info := range files {
			baseline := w.baseline[name]
			folder := info.IsDir()
			if folder {
				if baseline != nil && os.SameFile(info, baseline) {
					continue
				}
			} else if info.Size() <= 0 || sameBrowserFile(info, baseline) || sameBrowserFile(info, w.rejected[name]) {
				continue
			}
			source := filepath.Join(w.directory, name)
			partial := false
			for _, suffix := range []string{".crdownload", ".part", ".tmp", ".download"} {
				if downloadExists(source+suffix) || folder && downloadExists(source+".zip"+suffix) {
					partial = true
					break
				}
			}
			if partial {
				delete(w.observed, name)
				continue
			}
			var members []browserFolderFile
			if folder {
				if checksum != "" {
					w.reject(name, info, "checksum verification requires the original ZIP", notify)
					continue
				}
				members, err = readBrowserFolder(ctx, source)
				if err != nil {
					delete(w.observed, name)
					w.reject(name, info, err.Error(), notify)
					continue
				}
				if len(members) == 0 {
					delete(w.observed, name)
					continue
				}
			}
			previous, ok := w.observed[name]
			if !ok || !sameBrowserFile(previous.info, info) || !sameBrowserFolder(previous.members, members) {
				delete(w.rejected, name)
				w.observed[name] = observedDownload{info: info, since: time.Now(), members: members}
				continue
			}
			if time.Since(previous.since) < 2*time.Second || sameBrowserFile(info, w.rejected[name]) {
				continue
			}
			if notify != nil {
				notify("Download detected · checking " + name)
			}
			if folder {
				err = copyBrowserFolder(ctx, source, destination, members)
			} else {
				err = CopyBrowserArchive(ctx, source, destination, checksum)
			}
			if err == nil {
				return nil
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			var fileError *os.PathError
			if errors.As(err, &fileError) || errors.Is(err, errBrowserFolderChanged) {
				// Downloads may still be changing or briefly locked.
				delete(w.observed, name)
				continue
			}
			w.reject(name, info, err.Error(), notify)
		}
		// A disappeared candidate must become stable again if it returns.
		for name := range w.observed {
			if _, ok := files[name]; !ok {
				delete(w.observed, name)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func downloadExists(path string) bool {
	_, err := os.Lstat(path)
	return !os.IsNotExist(err)
}

func (w *DownloadWatch) reject(name string, info os.FileInfo, reason string, notify func(string)) {
	if sameBrowserFile(info, w.rejected[name]) {
		return
	}
	w.rejected[name] = info
	if notify != nil {
		notify(fmt.Sprintf("Ignored %s: %s. Download the matching official archive or cancel.", name, reason))
	}
}

// CopyBrowserArchive stages a private, verified copy. User downloads are never
// moved/deleted, and a changing, substituted, or invalid archive is not committed.
func CopyBrowserArchive(ctx context.Context, source, destination, checksum string) (resultErr error) {
	ctx, finish := applog.Begin(ctx, "browser.archive", "source", source, "destination", destination, "expected_sha256", checksum)
	defer func() { finish(resultErr) }()
	if checksum != "" {
		digest, err := hex.DecodeString(checksum)
		if err != nil || len(digest) != sha256.Size {
			return fmt.Errorf("invalid expected archive checksum")
		}
	}
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxBrowserArchive {
		return fmt.Errorf("download is not a regular archive within 512 MiB")
	}
	file, err := os.Open(source)
	if err != nil {
		return err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, opened) {
		return fmt.Errorf("download changed while opening")
	}
	var header [6]byte
	if _, err := io.ReadFull(file, header[:]); err != nil {
		return fmt.Errorf("incomplete archive: %w", err)
	}
	isZip := bytes.Equal(header[:4], []byte{'P', 'K', 3, 4}) || bytes.Equal(header[:4], []byte{'P', 'K', 5, 6})
	sevenZip := bytes.Equal(header[:], []byte{0x37, 0x7a, 0xbc, 0xaf, 0x27, 0x1c})
	if !isZip && !sevenZip {
		return fmt.Errorf("download is not a ZIP or 7z archive")
	}
	if isZip {
		if _, err := zip.NewReader(file, opened.Size()); err != nil {
			return fmt.Errorf("incomplete ZIP archive: %w", err)
		}
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	return fsutil.Write(ctx, destination, 0600, func(out io.Writer) error {
		hash := sha256.New()
		n, err := fsutil.Copy(ctx, io.MultiWriter(out, hash), io.LimitReader(file, maxBrowserArchive+1))
		if err != nil {
			return err
		}
		final, err := file.Stat()
		if err != nil {
			return err
		}
		current, err := os.Lstat(source)
		if err != nil {
			return err
		}
		if n != opened.Size() || final.Size() != opened.Size() || !final.ModTime().Equal(opened.ModTime()) || !os.SameFile(current, opened) || !current.Mode().IsRegular() {
			return fmt.Errorf("download changed while copying; wait for completion")
		}
		actual := hex.EncodeToString(hash.Sum(nil))
		applog.Event(ctx, "DEBUG", "browser.archive.verify", "bytes", n, "actual_sha256", actual, "expected_sha256", checksum, "matched", checksum == "" || strings.EqualFold(actual, checksum))
		if checksum != "" && !strings.EqualFold(actual, checksum) {
			return fmt.Errorf("download does not match the reviewed package checksum")
		}
		return nil
	})
}
