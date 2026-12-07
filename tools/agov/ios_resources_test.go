package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestIOSMetadataPreservesProjectConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("resources/META-INF", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("resources/META-INF/ios.toml", []byte("appName = \"用户项目\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ensureIOSProjectMetadata(); err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile("resources/META-INF/ios.toml")
	if err != nil || string(config) != "appName = \"用户项目\"\n" {
		t.Fatal("existing package options changed")
	}
	if _, err = os.Stat("ios.toml"); err != nil {
		t.Fatal("iOS project marker not created", err)
	}
}

func TestIOSResourcesMergeArchiveAndLooseFiles(t *testing.T) {
	dir := t.TempDir()
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	for name, value := range map[string]string{"welcome.txt": "old", "saved.txt": "preserved"} {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(value)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string][]byte{"agov.rc": data.Bytes(), "welcome.txt": []byte("new"), "unrelated.model": []byte("do not embed")} {
		if err := os.WriteFile(filepath.Join(dir, name), value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	archive, err := iosResourceArchive(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]string{}
	for _, file := range r.File {
		f, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		values[file.Name] = string(content)
	}
	if len(values) != 2 || values["welcome.txt"] != "new" || values["saved.txt"] != "preserved" {
		t.Fatalf("resource snapshot lost names or included non-SDK files: %#v", values)
	}
}
