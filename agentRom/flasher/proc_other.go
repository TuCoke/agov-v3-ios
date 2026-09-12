//go:build !windows

package main

import "os/exec"

func hideWindow(c *exec.Cmd) {} // 非 Windows 无黑窗问题
