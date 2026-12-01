package vdisplay

import (
	"bytes"
	"io"
)

// previewStderr receives writes from os/exec's single stderr copy goroutine.
type previewStderr struct {
	out        io.Writer
	pending    bytes.Buffer
	themeTrace bool
}

func (w *previewStderr) Write(data []byte) (int, error) { var r0 int; var r1 error; return r0, r1 }
