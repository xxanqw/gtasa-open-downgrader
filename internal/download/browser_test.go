package download

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xxanqw/gtasa-open-downgrader/internal/fsutil"
	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func browserFixture(t *testing.T) ([]byte, string) {
	t.Helper()
	file := testutil.Zip(t, map[string]string{"official/readme.txt": "reviewed package"})
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return data, fmt.Sprintf("%x", sha256.Sum256(data))
}
func TestBrowserArchiveVerifiedPrivateCopy(t *testing.T) {
	data, checksum := browserFixture(t)
	root := t.TempDir()
	source := testutil.Write(t, root, "package.zip", string(data))
	destination := testutil.Write(t, root, "staged.zip", "original destination")
	if err := CopyBrowserArchive(context.Background(), source, destination, checksum); err != nil {
		t.Fatal(err)
	}
	if got := testutil.Read(t, root, "staged.zip"); got != string(data) {
		t.Fatal("wrong private copy")
	}
	if got := testutil.Read(t, root, "package.zip"); got != string(data) {
		t.Fatal("user download was changed")
	}
	if err := CopyBrowserArchive(context.Background(), source, destination, fmt.Sprintf("%064d", 0)); err == nil {
		t.Fatal("wrong checksum accepted")
	}
	if testutil.Read(t, root, "staged.zip") != string(data) {
		t.Fatal("failed checksum replaced staged file")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := CopyBrowserArchive(ctx, source, destination, checksum); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	for _, contents := range []string{"<html>anti-bot page</html>", "PK\x03\x04truncated zip"} {
		if err := os.WriteFile(source, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
		if err := CopyBrowserArchive(context.Background(), source, destination, ""); err == nil {
			t.Fatal("non-archive or incomplete ZIP accepted")
		}
	}
}
func TestWatchDownloadsIgnoresOldPartialAndUnrelatedFiles(t *testing.T) {
	data, checksum := browserFixture(t)
	root := t.TempDir()
	testutil.Write(t, root, "package.zip", string(data)) // old matching download
	watch, err := WatchDownloads(root, "package.zip")
	if err != nil {
		t.Fatal(err)
	}
	testutil.Write(t, root, "unrelated.zip", string(data))
	testutil.Write(t, root, "package.zip.exe", string(data))
	testutil.Write(t, root, "package (1).zip", string(data))
	partial := testutil.Write(t, root, "package (1).zip.crdownload", "still downloading")
	destination := filepath.Join(t.TempDir(), "staged.zip")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- watch.Wait(ctx, destination, checksum, nil) }()
	select {
	case err := <-result:
		t.Fatalf("accepted partial/old/unrelated download: %v", err)
	case <-time.After(2500 * time.Millisecond):
	}
	if err := os.Remove(partial); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(destination); err != nil || string(got) != string(data) {
		t.Fatalf("staged=%q,%v", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, "package (1).zip")); err != nil {
		t.Fatal("user download removed", err)
	}
}
func TestWatchDownloadsCancellationAndFilenameBounds(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"../package.zip", "payload.exe", "", "."} {
		if _, err := WatchDownloads(root, name); err == nil {
			t.Fatalf("accepted unsafe filename %q", name)
		}
	}
	watch, err := WatchDownloads(root, "package.7z")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := watch.Wait(ctx, filepath.Join(t.TempDir(), "staged"), "", nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
func TestBrowserArchiveRejectsSymlink(t *testing.T) {
	data, checksum := browserFixture(t)
	root := t.TempDir()
	source := testutil.Write(t, root, "real.zip", string(data))
	link := filepath.Join(root, "package.zip")
	if err := os.Symlink(source, link); err != nil {
		t.Skip("symlinks unavailable", err)
	}
	if err := CopyBrowserArchive(context.Background(), link, filepath.Join(t.TempDir(), "staged"), checksum); err == nil {
		t.Fatal("symlink accepted")
	}
	watch, err := WatchDownloads(root, "package.zip")
	if err != nil {
		t.Fatal(err)
	}
	files, err := watch.files()
	if err != nil || len(files) != 0 {
		t.Fatalf("watched symlink: %v,%v", files, err)
	}
}

func TestWatchSafariUnpackedZIP(t *testing.T) {
	directory := t.TempDir()
	const name = "Framerate_Vigilante"
	const settings = "GTA SA/FramerateVigilante/FramerateVigilante.ini"
	testutil.Write(t, directory, name+"/"+settings, "old download")
	folder := name + " 2"
	testutil.Write(t, directory, folder+"/"+settings, "old duplicate")
	watch, err := watchDownloads(directory, name+".zip", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(directory, folder), filepath.Join(directory, "previous copy")); err != nil {
		t.Fatal(err)
	}
	testutil.Write(t, directory, folder+"/"+settings, "new settings")
	testutil.Write(t, directory, folder+"/.DS_Store", "Finder metadata")
	partial := testutil.Write(t, directory, folder+".zip.download", "downloading")
	destination := filepath.Join(t.TempDir(), "staged.zip")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- watch.Wait(ctx, destination, "", nil) }()
	select {
	case err := <-result:
		t.Fatalf("accepted an old or partial download: %v", err)
	case <-time.After(2500 * time.Millisecond):
	}
	if err := os.Remove(partial); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	extracted := t.TempDir()
	if err := fsutil.Extract(ctx, destination, extracted, "zip", nil); err != nil {
		t.Fatal(err)
	}
	if got := testutil.Read(t, extracted, settings); got != "new settings" {
		t.Fatalf("unexpected staged settings %q", got)
	}
	if _, err := os.Stat(filepath.Join(extracted, ".DS_Store")); !os.IsNotExist(err) {
		t.Fatalf("staged Finder metadata: %v", err)
	}
	if got := testutil.Read(t, directory, folder+"/"+settings); got != "new settings" {
		t.Fatal("unpacked download was changed")
	}
}

func TestWatchSafariFolderStillRequiresOriginalZIPForChecksum(t *testing.T) {
	archive, checksum := browserFixture(t)
	directory := t.TempDir()
	watch, err := watchDownloads(directory, "package.zip", true)
	if err != nil {
		t.Fatal(err)
	}
	testutil.Write(t, directory, "package/official/readme.txt", "reviewed package")
	destination := filepath.Join(t.TempDir(), "staged.zip")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	results := make(chan error, 1)
	messages := make(chan string, 8)
	go func() {
		results <- watch.Wait(ctx, destination, checksum, func(message string) { messages <- message })
	}()
	select {
	case message := <-messages:
		if !strings.Contains(message, "original ZIP") {
			t.Fatalf("unexpected message: %s", message)
		}
	case err := <-results:
		t.Fatalf("watch finished without original archive: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	testutil.Write(t, directory, "package.zip", string(archive))
	if err := <-results; err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(destination); err != nil || string(got) != string(archive) {
		t.Fatalf("staged archive differs from verified original: %v", err)
	}
}

func TestUnpackedBrowserFolderRejectsChangesAndLinks(t *testing.T) {
	root := t.TempDir()
	testutil.Write(t, root, "subdir/mod.ini", "original")
	ctx := context.Background()
	files, err := readBrowserFolder(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	testutil.Write(t, root, "subdir/mod.ini", "changed")
	destination := filepath.Join(t.TempDir(), "staged.zip")
	if err := copyBrowserFolder(ctx, root, destination, files); !errors.Is(err, errBrowserFolderChanged) {
		t.Fatalf("changed folder accepted: %v", err)
	}
	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatalf("committed incomplete destination: %v", err)
	}
	external := testutil.Write(t, t.TempDir(), "outside.ini", "not part of the mod")
	if err := os.Symlink(external, filepath.Join(root, "symlink.ini")); err != nil {
		t.Skip("symlinks unavailable", err)
	}
	if _, err := readBrowserFolder(ctx, root); err == nil {
		t.Fatal("unpacked folder with symlink was accepted")
	}
}
