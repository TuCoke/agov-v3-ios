package main

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

func configureBackground(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	return cmd
}
