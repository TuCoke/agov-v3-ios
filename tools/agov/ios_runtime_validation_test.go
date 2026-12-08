package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIOSRuntimeRejectsPartialPortableUpdate(t *testing.T) {
	root := t.TempDir()
	// A public SDK/module alone must not pass as the private runtime.
	for _, name := range []string{"go.mod", "runtime_ios.go", "internal/idehost/server.go"} {
		err := validateIOSRuntimeSDK(root)
		if err == nil || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), root) {
			t.Fatalf("missing %s: %v", name, err)
		}
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := validateIOSRuntimeSDK(root); err != nil {
		t.Fatal(err)
	}
}

func TestIOSRuntimeSourceContainsEntryServices(t *testing.T) {
	if err := validateIOSRuntimeSDK(filepath.Join("..", "..", "ios", "sdk")); err != nil {
		t.Fatal(err)
	}
}
