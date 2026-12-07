package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildEnvironmentReplacesWindowsCase(t *testing.T) {
	env := buildEnvironment([]string{"Path=old", "GOOS=windows", "KEEP=value"}, map[string]string{"PATH": "new", "GOOS": "ios"})
	joined := strings.Join(env, "\n")
	if strings.Contains(joined, "old") || !strings.Contains(joined, "PATH=new") || !strings.Contains(joined, "KEEP=value") {
		t.Fatal(env)
	}
}

func TestPortableArchiveKeepsContents(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "portable")
	if err := os.MkdirAll(filepath.Join(source, "folder with spaces"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "folder with spaces", "entry.txt"), []byte("native Go packaging"), 0644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "portable.zip")
	if err := zipNativeKit(source, target); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(target)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 1 || z.File[0].Name != "folder with spaces/entry.txt" {
		t.Fatal(z.File)
	}
	r, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	content, err := io.ReadAll(r)
	if err != nil || string(content) != "native Go packaging" {
		t.Fatalf("%s: %v", content, err)
	}
}
