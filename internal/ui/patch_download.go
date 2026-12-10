package ui

import (
	"fmt"
	"math"
	"time"

	"github.com/xxanqw/gtasa-open-downgrader/internal/download"
)

func (w *Window) patchDownloadProgress(label string) download.Progress {
	var sampledAt time.Time
	var sampledBytes int64
	var rate float64
	return func(done, total int64) {
		now := time.Now()
		if sampledAt.IsZero() || done < sampledBytes {
			// A partial file provides progress but adds no bytes to this session's rate.
			sampledAt, sampledBytes, rate = now, done, 0
		} else if elapsed := now.Sub(sampledAt); elapsed >= 500*time.Millisecond {
			sample := float64(done-sampledBytes) / elapsed.Seconds()
			if rate == 0 {
				rate = sample
			} else {
				rate = 0.6*rate + 0.4*sample
			}
			sampledAt, sampledBytes = now, done
		}
		if total > 0 && done == total {
			w.report("Verifying patch bundle", done, total)
			return
		}
		w.reportTransfer(label, patchTransferDetail(rate, total-done), done, total)
	}
}

func patchTransferDetail(rate float64, remaining int64) string {
	if rate <= 0 {
		return ""
	}
	detail := fmt.Sprintf("%.1f KiB/s", rate/1024)
	if rate >= 1024*1024 {
		detail = fmt.Sprintf("%.1f MiB/s", rate/(1024*1024))
	}
	if remaining > 0 {
		seconds := math.Ceil(float64(remaining) / rate)
		if seconds < float64(math.MaxInt64/int64(time.Second)) {
			detail += " · ETA " + (time.Duration(seconds) * time.Second).String()
		}
	}
	return detail
}
