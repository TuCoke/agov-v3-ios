package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIOSClangDependencyEscapes(t *testing.T) {
	dir := t.TempDir()
	header := filepath.Join(dir, "SDK with space", "UIKit.h")
	escaped := strings.ReplaceAll(filepath.ToSlash(header), " ", "\\ ")
	paths, err := iosObjectDependencies([]byte("agov-object: main.m \\\r\n "+escaped+" money$$.h hash\\#.h\n"), dir)
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{filepath.Join(dir, "main.m"), header, filepath.Join(dir, "money$.h"), filepath.Join(dir, "hash#.h")}
	if len(paths) != len(expected) {
		t.Fatalf("%q", paths)
	}
	for i := range paths {
		if paths[i] != expected[i] {
			t.Fatalf("%q != %q", paths[i], expected[i])
		}
	}
	if _, err = iosObjectDependencies([]byte("wrong: header.h"), dir); err == nil {
		t.Fatal("accepted unknown target")
	}
}

func TestIOSObjectCacheInvalidatesSameSizeHeaderAndDamagedObject(t *testing.T) {
	dir := t.TempDir()
	header, object := filepath.Join(dir, "header.h"), filepath.Join(dir, "object.o")
	for path, text := range map[string]string{header: "old", object: "object"} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	headerHash, _ := iosFileDigest(header)
	objectHash, _ := iosFileDigest(object)
	m := iosObjectManifest{Version: 1, ObjectSHA256: objectHash, Dependencies: []iosObjectDependency{{Path: header, SHA256: headerHash}}}
	raw, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "object.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if !validIOSObject(dir) {
		t.Fatal("fresh cache rejected")
	}
	stat, _ := os.Stat(header)
	if err := os.WriteFile(header, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(header, stat.ModTime(), stat.ModTime()); err != nil {
		t.Fatal(err)
	}
	if validIOSObject(dir) {
		t.Fatal("reused object after same-size/same-mtime header edit")
	}
	if err := os.WriteFile(header, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(object, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if validIOSObject(dir) {
		t.Fatal("reused damaged object")
	}
}

func TestIOSRunBundleReplacesDeletedResources(t *testing.T) {
	dir := t.TempDir()
	next := filepath.Join(dir, "next")
	target := filepath.Join(dir, "Payload", "AGScript.app")
	for path, text := range map[string]string{filepath.Join(next, "Info.plist"): "new", filepath.Join(target, "resources", "deleted.txt"): "old"} {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := publishIOSRunBundle(next, target); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, "resources", "deleted.txt")); !os.IsNotExist(err) {
		t.Fatal("stale resource survived")
	}
	if err := publishIOSRunBundle(filepath.Join(dir, "missing"), target); err == nil {
		t.Fatal("published absent source")
	}
	data, err := os.ReadFile(filepath.Join(target, "Info.plist"))
	if err != nil || string(data) != "new" {
		t.Fatal("lost previous bundle")
	}
}

func TestIOSGeneratedResourceInputsHaveStableNames(t *testing.T) {
	var snapshots []string
	for i := 0; i < 2; i++ {
		dir := t.TempDir()
		if err := embedIOSProjectResources(dir); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "agov_resources_snapshot_ios.go"))
		if err != nil {
			t.Fatal(err)
		}
		snapshots = append(snapshots, string(data))
		if !strings.Contains(string(data), "//go:embed agov_resources_snapshot.rc") {
			t.Fatal("random resource path")
		}
	}
	if snapshots[0] != snapshots[1] {
		t.Fatal("identical resources generated different Go sources")
	}
}
