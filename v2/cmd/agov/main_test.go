package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRunAcceptsIDEDeviceFlags(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "not-built")
	for _, serialFlag := range []string{"-s", "-serial"} {
		err := cmdRun([]string{serialFlag, "fixture", "-t", "arm64-v8a", "-bin", missing})
		if err == nil || !strings.Contains(err.Error(), missing) {
			t.Fatalf("%s should reach artifact validation, got %v", serialFlag, err)
		}
	}
}
