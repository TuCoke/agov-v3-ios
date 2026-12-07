//go:build ios

package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWritePlistEncodingFailurePreservesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.plist")
	if !SetPlistValue(path, "version", "old") {
		t.Fatal("could not create nested plist")
	}
	before := Read(path)
	if WritePlist(path, map[string]interface{}{"invalid": make(chan int)}) {
		t.Fatal("unsupported value accepted")
	}
	if Read(path) != before || GetPlistValue(path, "version") != "old" {
		t.Fatal("encoding failure changed existing plist")
	}
}

func TestWriteAndCopyPreserveExistingData(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "payload")
	WriteBytes(path, []byte("hello"))
	WriteBytes(dir, []byte("invalid destination"))
	if !Copy(path, path) || Read(path) != "hello" {
		t.Fatal("directory write or self-copy damaged the file")
	}
	if Path(path) != path {
		t.Fatalf("absolute path changed to %q", Path(path))
	}
	out := filepath.Join(dir, "copy")
	if !Copy(path, out) || Read(out) != "hello" {
		t.Fatal("copy did not preserve content")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(err)
	}
}
