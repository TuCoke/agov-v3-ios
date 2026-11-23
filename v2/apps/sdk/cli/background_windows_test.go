package main

import (
	"context"
	"strings"
	"testing"
)

func TestBackgroundCommandKeepsToolOutput(t *testing.T) {
	cmd := backgroundCommandContext(context.Background(), "cmd.exe", "/d", "/c", "echo stdout & echo stderr 1>&2")
	if cmd.SysProcAttr == nil || cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatal("Windows background command is missing CREATE_NO_WINDOW")
	}
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "stdout") || !strings.Contains(string(out), "stderr") {
		t.Fatalf("background command failed to capture output: %q, %v", out, err)
	}
}
