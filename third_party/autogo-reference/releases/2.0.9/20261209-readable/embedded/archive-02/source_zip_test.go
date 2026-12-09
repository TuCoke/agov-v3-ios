package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeSourceZip(t *testing.T, path string) {
	t.Helper()
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	for _, name := range []string{"测试.go", "resources/autogo.rc"} {
		entry, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, "content:"+name); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func assertSourceZipReadable(t *testing.T, r *zip.ReadCloser) {
	t.Helper()
	if len(r.File) != 2 {
		t.Fatal("archive contents changed")
	}
	for _, entry := range r.File {
		f, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "content:"+entry.Name {
			t.Fatal("source or resources changed")
		}
	}
}

func TestSourceZipUnlinkedBeforeReadingEntries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Android/iOS use Unix unlink semantics")
	}
	path := filepath.Join(t.TempDir(), "源码.zip")
	writeSourceZip(t, path)
	r, err := openSourceZip(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("source ZIP still exists", err)
	}
	assertSourceZipReadable(t, r)
}

func TestSourceZipRemoveFailureDoesNotFailLoading(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("requires Unix directory permissions and a non-root user")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "源码.zip")
	writeSourceZip(t, path)
	if err := os.Chmod(dir, 0500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0700)
	if err := os.Remove(path); err == nil {
		t.Fatal("fixture did not deny deletion")
	}
	r, err := openSourceZip(path)
	if err != nil {
		t.Fatal("remove failure must not become a load error:", err)
	}
	defer r.Close()
	assertSourceZipReadable(t, r)
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestSourceZipOpenFailureRetainsInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.zip")
	if err := os.WriteFile(path, []byte("invalid zip"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := openSourceZip(path); err == nil {
		t.Fatal("invalid ZIP unexpectedly opened")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("input was deleted without being opened", err)
	}
}
