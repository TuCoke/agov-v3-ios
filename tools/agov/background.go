package main

import (
	"context"
	"os/exec"
)

func backgroundCommand(name string, args ...string) *exec.Cmd {
	return configureBackground(exec.Command(name, args...))
}

func backgroundCommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	return configureBackground(exec.CommandContext(ctx, name, args...))
}
