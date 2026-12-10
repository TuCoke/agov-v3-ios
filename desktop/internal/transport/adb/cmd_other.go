//go:build !windows

package adb

import (
	"context"
	"os/exec"
)

func silentCmd(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}
