package download

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/xxanqw/gtasa-open-downgrader/internal/applog"
	"github.com/xxanqw/gtasa-open-downgrader/internal/fsutil"
)

const patchReadTimeout = 30 * time.Second

var errPatchReadTimeout = errors.New("patch download timeout waiting for data")

// ResumeFile continues a partial download of a known-size immutable object.
// The caller owns the partial file exclusively and verifies the final digest.
func (c *Client) ResumeFile(ctx context.Context, raw, path string, size int64, progress Progress) (resultErr error) {
	ctx, finish := applog.Begin(ctx, "download.resume", "url", applog.URL(raw), "size", size)
	defer func() { finish(resultErr) }()
	if err := ctx.Err(); err != nil {
		return err
	}
	if size <= 0 {
		return fmt.Errorf("expected a positive download size")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("invalid partial download file")
	}
	offset := info.Size()
	if offset > size {
		if err := file.Truncate(0); err != nil {
			return err
		}
		offset = 0
	}
	if progress != nil {
		progress(offset, size)
	}
	const attempts = 4
	for attempt := 0; attempt < attempts && offset < size; attempt++ {
		var retry bool
		offset, retry, err = c.resumeAttempt(ctx, raw, file, offset, size, progress)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			break
		}
		if !retry || attempt+1 == attempts {
			return err
		}
		applog.Event(ctx, "WARN", "download.retry", "bytes", offset, "attempt", attempt+2, "error", err)
		timer := time.NewTimer(time.Duration(1<<attempt) * 250 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return file.Sync()
}

func (c *Client) resumeAttempt(ctx context.Context, raw string, file *os.File, offset, size int64, progress Progress) (int64, bool, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	headers := http.Header{"Accept-Encoding": {"identity"}}
	if offset > 0 {
		headers.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := c.request(ctx, http.MethodGet, raw, nil, "", headers)
	if err != nil {
		var status httpStatusError
		if errors.As(err, &status) {
			if status.code == http.StatusRequestedRangeNotSatisfiable && offset > 0 {
				truncateErr := file.Truncate(0)
				if truncateErr != nil {
					return offset, false, truncateErr
				}
				if progress != nil {
					progress(0, size)
				}
				return 0, true, err
			}
			return offset, status.code == http.StatusRequestTimeout || status.code == http.StatusTooManyRequests || status.code >= 500, err
		}
		return offset, true, err
	}
	defer resp.Body.Close()
	start := offset
	switch resp.StatusCode {
	case http.StatusOK:
		start = 0
	case http.StatusPartialContent:
		expected := fmt.Sprintf("bytes %d-%d/%d", offset, size-1, size)
		if offset == 0 || resp.Header.Get("Content-Range") != expected {
			return offset, false, fmt.Errorf("invalid Content-Range for partial download")
		}
	default:
		return offset, false, fmt.Errorf("unexpected download status %d", resp.StatusCode)
	}
	encoding := resp.Header.Get("Content-Encoding")
	if encoding != "" && encoding != "identity" || resp.ContentLength >= 0 && resp.ContentLength != size-start {
		return offset, false, fmt.Errorf("download response does not match the expected size or encoding")
	}
	if start < offset {
		if err := file.Truncate(start); err != nil {
			return offset, false, err
		}
		if progress != nil {
			progress(start, size)
		}
	}
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return start, false, err
	}
	idle := time.AfterFunc(patchReadTimeout, func() { cancel(errPatchReadTimeout) })
	defer idle.Stop()
	count := &counter{Writer: file, done: start, total: size, progress: func(done, total int64) {
		idle.Reset(patchReadTimeout)
		if progress != nil {
			progress(done, total)
		}
	}}
	_, err = fsutil.Copy(ctx, count, io.LimitReader(resp.Body, size-start))
	if errors.Is(context.Cause(ctx), errPatchReadTimeout) {
		err = errPatchReadTimeout
	} else if err == nil && count.done != size {
		err = io.ErrUnexpectedEOF
	}
	if progress != nil {
		progress(count.done, size)
	}
	var local *os.PathError
	return count.done, err != nil && !errors.As(err, &local), err
}
