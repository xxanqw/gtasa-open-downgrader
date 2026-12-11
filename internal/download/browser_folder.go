package download

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"

	"github.com/xxanqw/gtasa-open-downgrader/internal/fsutil"
)

var errBrowserFolderChanged = errors.New("unpacked download changed while copying")

type browserFolderFile struct {
	name string
	info fs.FileInfo
}

func sameBrowserFile(a, b fs.FileInfo) bool {
	return a != nil && b != nil && a.Mode() == b.Mode() && a.Size() == b.Size() &&
		a.ModTime().Equal(b.ModTime()) && os.SameFile(a, b)
}

func sameBrowserFolder(a, b []browserFolderFile) bool {
	return slices.EqualFunc(a, b, func(a, b browserFolderFile) bool {
		return a.name == b.name && sameBrowserFile(a.info, b.info)
	})
}

func readBrowserFolder(ctx context.Context, source string) ([]browserFolderFile, error) {
	root, err := os.OpenRoot(source)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if err := checkBrowserFolderRoot(root); err != nil {
		return nil, err
	}
	return browserFolderFiles(ctx, root)
}

func checkBrowserFolderRoot(root *os.Root) error {
	current, err := os.Lstat(root.Name())
	if err != nil {
		return err
	}
	info, err := root.Stat(".")
	if err != nil {
		return err
	}
	if !current.IsDir() || !os.SameFile(current, info) {
		return errBrowserFolderChanged
	}
	return nil
}

func browserFolderFiles(ctx context.Context, root *os.Root) ([]browserFolderFile, error) {
	var files []browserFolderFile
	var size int64
	err := fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		if entry.IsDir() && path.Base(name) == "__MACOSX" {
			return fs.SkipDir
		}
		if entry.Type().IsRegular() && path.Base(name) == ".DS_Store" {
			return nil
		}
		if clean, err := fsutil.Relative(name); err != nil || clean != name {
			return fmt.Errorf("unsafe path in unpacked download: %q", name)
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unpacked download contains a link or special file: %s", name)
		}
		if info.Size() > fsutil.MaxExtractedSize-size {
			return fmt.Errorf("unpacked download exceeds the extraction limit")
		}
		size += info.Size()
		files = append(files, browserFolderFile{name, info})
		return nil
	})
	return files, err
}

// Keep the extracted hierarchy and let the normal ZIP installer validate the
// package layout and stage the selected files before touching the game.
func copyBrowserFolder(ctx context.Context, source, destination string, files []browserFolderFile) error {
	root, err := os.OpenRoot(source)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := checkBrowserFolderRoot(root); err != nil {
		return err
	}
	return fsutil.Write(ctx, destination, 0600, func(out io.Writer) error {
		archive := zip.NewWriter(&browserZIPWriter{Writer: out, remaining: maxBrowserArchive})
		for _, member := range files {
			if err := zipBrowserFile(ctx, archive, root, member); err != nil {
				return err
			}
		}
		if err := archive.Close(); err != nil {
			return err
		}
		current, err := browserFolderFiles(ctx, root)
		if err != nil {
			return err
		}
		if !sameBrowserFolder(files, current) {
			return errBrowserFolderChanged
		}
		return checkBrowserFolderRoot(root)
	})
}

type browserZIPWriter struct {
	io.Writer
	remaining int64
}

func (w *browserZIPWriter) Write(data []byte) (int, error) {
	if int64(len(data)) > w.remaining {
		return 0, fmt.Errorf("repacked ZIP exceeds 512 MiB")
	}
	n, err := w.Writer.Write(data)
	w.remaining -= int64(n)
	return n, err
}

func zipBrowserFile(ctx context.Context, archive *zip.Writer, root *os.Root, member browserFolderFile) error {
	file, err := root.Open(member.name)
	if err != nil {
		return err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return err
	}
	if !sameBrowserFile(member.info, opened) {
		return errBrowserFolderChanged
	}
	out, err := archive.Create(member.name)
	if err != nil {
		return err
	}
	n, err := fsutil.Copy(ctx, out, io.LimitReader(file, opened.Size()+1))
	if err != nil {
		return err
	}
	final, err := file.Stat()
	if err != nil {
		return err
	}
	if n != opened.Size() || !sameBrowserFile(opened, final) {
		return errBrowserFolderChanged
	}
	return nil
}
