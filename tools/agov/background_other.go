//go:build !windows

package main

import "os/exec"

func buildShellCommand(line string) *exec.Cmd { return backgroundCommand("sh", "-c", line) }

func configureBackground(cmd *exec.Cmd) *exec.Cmd { return cmd }
