//go:build !windows

package media

import (
	"context"
	"os/exec"
)

func newHiddenExec(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}
