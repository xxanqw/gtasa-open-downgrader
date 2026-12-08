package platform

import (
	"context"
	"os/exec"
)

func rglGameCommand(_ context.Context, executable, _, _ string) (*exec.Cmd, error) {
	return exec.Command(executable), nil
}
