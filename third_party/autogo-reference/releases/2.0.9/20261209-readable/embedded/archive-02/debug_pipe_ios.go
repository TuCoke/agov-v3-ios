//go:build ios

package main

import (
	"os"
	"syscall"
)

func debugPipe() (*os.File, error) {
	fd, err := syscall.Dup(1)
	if err != nil {
		return nil, err
	}
	syscall.CloseOnExec(fd)
	out := os.NewFile(uintptr(fd), "dap")
	if err := syscall.Dup2(2, 1); err != nil {
		out.Close()
		return nil, err
	}
	return out, nil
}
