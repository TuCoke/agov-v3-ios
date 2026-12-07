package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestAcceptanceArtifactsRejectTraversal(t *testing.T) {
	var raw bytes.Buffer
	z := zip.NewWriter(&raw)
	f, _ := z.Create("../outside.txt")
	f.Write([]byte("do not extract"))
	z.Close()
	root := t.TempDir()
	dir := filepath.Join(root, "case")
	os.Mkdir(dir, 0755)
	if err := extractAcceptanceArtifacts(raw.Bytes(), dir); err == nil {
		t.Fatal("accepted traversal")
	}
	if _, err := os.Stat(filepath.Join(root, "outside.txt")); !os.IsNotExist(err) {
		t.Fatal("wrote outside evidence directory")
	}
}

func TestAcceptanceArtifactsKeepCoverageAndReports(t *testing.T) {
	var raw bytes.Buffer
	z := zip.NewWriter(&raw)
	for name, data := range map[string]string{"sdk-core.json": `{"status":"PASS"}`, "sdk-coverage/covmeta.example": "coverage"} {
		f, _ := z.Create(name)
		f.Write([]byte(data))
	}
	z.Close()
	dir := t.TempDir()
	if err := extractAcceptanceArtifacts(raw.Bytes(), dir); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "sdk-coverage/covmeta.example")); err != nil || string(b) != "coverage" {
		t.Fatalf("%s %v", b, err)
	}
}
