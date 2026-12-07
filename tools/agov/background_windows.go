package main

import (
	"os"
	"os/exec"
	"syscall"
)

func buildShellCommand(line string) *exec.Cmd {
	cmd := backgroundCommand(os.Getenv("ComSpec"))
	cmd.SysProcAttr.CmdLine = `"` + cmd.Path + `" /d /s /c "` + line + `"`
	return cmd
}

const createNoWindow = 0x08000000

func configureBackground(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	return cmd
}
