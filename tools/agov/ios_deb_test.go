package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestIOSDebContainsMetadataAndExecutable(t *testing.T) {
	dir := t.TempDir()
	bundle := filepath.Join(dir, "Demo.app")
	os.MkdirAll(bundle, 0755)
	os.WriteFile(filepath.Join(bundle, "AGScript"), []byte("executable"), 0755)
	os.WriteFile(filepath.Join(bundle, "Info.plist"), []byte(`<?xml version="1.0"?><plist version="1.0"><dict><key>CFBundleShortVersionString</key><string>1.2</string></dict></plist>`), 0644)
	target := filepath.Join(dir, "app.deb")
	e := packageIOSDeb(bundle, target, iosBuildOptions{AppName: "Demo", AppPackage: "dev.example.demo", Target: "deb"})
	if e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(target)
	if e != nil {
		t.Fatal(e)
	}
	if string(raw[:8]) != "!<arch>\n" {
		t.Fatal("invalid ar")
	}
	members := map[string][]byte{}
	for pos := 8; pos < len(raw); {
		if pos+60 > len(raw) {
			t.Fatal("short ar header")
		}
		header := raw[pos : pos+60]
		name := strings.TrimSuffix(strings.TrimSpace(string(header[:16])), "/")
		size, e := strconv.Atoi(strings.TrimSpace(string(header[48:58])))
		if e != nil || size < 0 || pos+60+size > len(raw) {
			t.Fatal("bad ar member")
		}
		members[name] = raw[pos+60 : pos+60+size]
		pos += 60 + size + (size % 2)
	}
	if string(members["debian-binary"]) != "2.0\n" {
		t.Fatal("invalid Debian version")
	}
	for _, name := range []string{"control.tar.gz", "data.tar.gz"} {
		zip, e := gzip.NewReader(bytes.NewReader(members[name]))
		if e != nil {
			t.Fatal(e)
		}
		reader := tar.NewReader(zip)
		found := false
		for {
			header, e := reader.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if name == "control.tar.gz" && header.Name == "control" {
				data, _ := io.ReadAll(reader)
				found = strings.Contains(string(data), "Package: dev.example.demo\n") && strings.Contains(string(data), "Version: 1.2\n")
			}
			if name == "data.tar.gz" && header.Name == "Applications/dev.example.demo.app/AGScript" {
				data, _ := io.ReadAll(reader)
				found = string(data) == "executable" && header.Mode == 0755
			}
		}
		zip.Close()
		if !found {
			t.Fatalf("missing contents in %s", name)
		}
	}
}
