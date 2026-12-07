package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildShellCommandQuotesBatchPath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "toolchain with spaces")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	batch := filepath.Join(dir, "check.cmd")
	if err := os.WriteFile(batch, []byte("@echo off\r\necho native-argument=%~1\r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	output, err := buildShellCommand(`call "` + batch + `" "value with spaces"`).CombinedOutput()
	if err != nil || !strings.Contains(string(output), "native-argument=value with spaces") {
		t.Fatalf("%s: %v", output, err)
	}
}
