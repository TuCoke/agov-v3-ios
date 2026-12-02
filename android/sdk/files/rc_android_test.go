//go:build android

package files

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestResourceArchiveBoundsAndNamedPatterns(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AGOV_RES", dir)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, data := range map[string][]byte{"limit": make([]byte, 1<<20), "oversize": make([]byte, (1<<20)+1), "find-colors.txt": []byte(`{"杭州":"112233-101010"}`), "compare-colors.txt": []byte(`{"状态":"10,20,ffffff"}`)} {
		f, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "agov.rc"), buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if b, err := ReadRC("agov.rc", "limit"); err != nil || len(b) != 1<<20 {
		t.Fatal(len(b), err)
	}
	for _, v := range [][2]string{{"agov.rc", "oversize"}, {"agov.rc", "missing"}, {"../agov.rc", "limit"}, {"/agov.rc", "limit"}} {
		if _, err := ReadRC(v[0], v[1]); err == nil {
			t.Fatal(v)
		}
	}
	for _, v := range [][3]string{{"find", "杭州", "112233-101010"}, {"compare", "状态", "10,20,ffffff"}} {
		got, e := LoadColorPattern(v[0], v[1])
		if e != nil || got != v[2] {
			t.Fatal(got, e)
		}
	}
	for _, v := range [][2]string{{"other", "杭州"}, {"compare", "missing"}} {
		if _, err := LoadColorPattern(v[0], v[1]); err == nil {
			t.Fatal(v)
		}
	}
}
