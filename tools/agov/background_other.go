//go:build !windows

package main

import "os/exec"

func configureBackground(cmd *exec.Cmd) *exec.Cmd { return cmd }
