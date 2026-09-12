//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// hideWindow:每台设备要调好几次 fastboot,不隐藏的话每次闪一个 cmd 黑窗。
func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
