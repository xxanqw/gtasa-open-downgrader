package download

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestResumeFileRetriesTruncatedResponse(t *testing.T) {
	const payload = "first part and the rest of the archive"
	const partial = 10
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
			_, _ = w.Write([]byte(payload[:partial]))
			return
		}
		if got := r.Header.Get("Range"); got != "bytes=10-" {
			t.Errorf("resume Range = %q", got)
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", partial, len(payload)-1, len(payload)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte(payload[partial:]))
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "archive.part")
	var done, total int64
	err := New().ResumeFile(t.Context(), server.URL, path, int64(len(payload)), func(d, n int64) { done, total = d, n })
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != payload || requests.Load() != 2 || done != total || total != int64(len(payload)) {
		t.Fatalf("resume result %q, err=%v, requests=%d, progress=%d/%d", got, err, requests.Load(), done, total)
	}
}

func TestResumeFileKeepsPartialAndRestartsWhenRangesAreIgnored(t *testing.T) {
	const payload = "full patch payload"
	const partial = 5
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
		if requests.Add(1) == 1 {
			_, _ = w.Write([]byte(payload[:partial]))
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			return
		}
		if got := r.Header.Get("Range"); got != "bytes=5-" {
			t.Errorf("saved Range = %q", got)
		}
		_, _ = w.Write([]byte(payload))
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "archive.part")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err := New().ResumeFile(ctx, server.URL, path, int64(len(payload)), func(done, _ int64) {
		if done > 0 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation result = %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil || string(before) != payload[:partial] {
		t.Fatalf("saved partial = %q, %v", before, err)
	}
	if err := New().ResumeFile(t.Context(), server.URL, path, int64(len(payload)), nil); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != payload || requests.Load() != 2 {
		t.Fatalf("full response was not restarted safely: %q, %v", got, err)
	}
}

func TestResumeFileRejectsMismatchedRange(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Range", "bytes 0-5/6")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte("abcdef"))
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "archive.part")
	if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := New().ResumeFile(t.Context(), server.URL, path, 6, nil); err == nil {
		t.Fatal("accepted a mismatched response range")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "abc" {
		t.Fatalf("mismatched range changed the partial file: %q, %v", got, err)
	}
}
