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
	pipe := os.NewFile(uintptr(fd), "dap")
	// Interpreted output and native SDK output both go to stderr, never to DAP.
	if err := syscall.Dup3(2, 1, 0); err != nil {
		_ = pipe.Close()
		return nil, err
	}
	return pipe, nil
}
