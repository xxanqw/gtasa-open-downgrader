//go:build !launcher

package assets

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Xdelta(ctx context.Context) (string, func(), error) {
	cleanup := func() {}
	if err := ctx.Err(); err != nil {
		return "", cleanup, err
	}
	executable, err := os.Executable()
	if err != nil {
		return "", cleanup, err
	}
	macOS := filepath.Dir(executable)
	contents := filepath.Dir(macOS)
	if filepath.Base(macOS) == "MacOS" && filepath.Base(contents) == "Contents" &&
		strings.EqualFold(filepath.Ext(filepath.Dir(contents)), ".app") {
		helper := filepath.Join(contents, "Helpers", "xdelta3")
		path, err := exec.LookPath(helper)
		if err != nil {
			return "", cleanup, fmt.Errorf("bundled xdelta3 is unavailable: %w", err)
		}
		return path, cleanup, nil
	}
	// A bare developer build or go test can use a locally installed helper.
	helper, err := exec.LookPath("xdelta3")
	if err != nil {
		return "", cleanup, fmt.Errorf("xdelta3 is unavailable; build the macOS app with scripts/build.sh or add xdelta3 to PATH: %w", err)
	}
	return helper, cleanup, nil
}
