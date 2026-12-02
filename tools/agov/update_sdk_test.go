package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestUpdateSDKReplacesOldFilesAndKeepsProjectFiles(t *testing.T) {
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	project := filepath.Join(root, "project")
	stub := filepath.Join(root, "stub")
	runtime := filepath.Join(root, "script")
	files := map[string]string{
		"project/go.mod":            "module example.test/project\n\nrequire gomaton.dev/sdk v0.0.0\nreplace gomaton.dev/sdk => ./sdk\n",
		"project/main.go":           "package main\n",
		"project/resources/agov.rc": "project content",
		"project/sdk/go.mod":        "module gomaton.dev/sdk\n",
		"project/sdk/removed.go":    "package sdk\n",
		"stub/go.mod":               "module gomaton.dev/sdk\n",
		"stub/newpkg/new.go":        "package newpkg\n",
		"script/go.mod":             "module gomaton.dev/sdk\n",
	}
	for path, content := range files {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := cmdUpdateSDK(env{goBin: goPath, stub: stub, sdkReal: runtime}, []string{project}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, "sdk", "removed.go")); !os.IsNotExist(err) {
		t.Fatalf("old API remained: %v", err)
	}
	for path, content := range map[string]string{"project/sdk/newpkg/new.go": "package newpkg\n", "project/resources/agov.rc": "project content", "project/main.go": "package main\n"} {
		got, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || string(got) != content {
			t.Fatalf("%s: %q %v", path, got, err)
		}
	}
}
