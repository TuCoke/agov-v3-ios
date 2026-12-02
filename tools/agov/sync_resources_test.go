package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestResourceSyncStagesFilesBeforeReplacement(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "nested")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "字库.rc")
	if err := os.WriteFile(file, []byte("sample"), 0644); err != nil {
		t.Fatal(err)
	}
	files, err := resourceFiles(root)
	if err != nil || !reflect.DeepEqual(files, []resourceFile{{file, "nested/字库.rc"}}) {
		t.Fatalf("%+v, %v", files, err)
	}
	var ops [][]string
	run := func(args ...string) error { ops = append(ops, args); return nil }
	if err := syncResources(files, "/dev/resources", run); err != nil {
		t.Fatal(err)
	}
	if len(ops) != 3 || ops[1][0] != "push" || ops[1][1] != file ||
		!strings.HasPrefix(ops[1][2], "/dev/resources/nested/字库.rc.agov-sync-") ||
		!strings.Contains(ops[2][1], "mv -f "+shellQuote(ops[1][2])+" '/dev/resources/nested/字库.rc'") {
		t.Fatalf("unexpected adb operations: %v", ops)
	}
	ops = nil
	err = syncResources(files, "/dev/resources", func(args ...string) error {
		ops = append(ops, args)
		if args[0] == "push" {
			return errors.New("disconnected")
		}
		return nil
	})
	if err == nil || len(ops) != 3 || !strings.Contains(ops[2][1], "rm -f") {
		t.Fatalf("failed push was not cleaned up: %v, %v", ops, err)
	}
}

func TestResourceFilesSkipGitMetadata(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "nested", ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, relative := range []string{"nested/.git/config", ".gitmodules", "nested/keep.png"} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(relative)), []byte("fixture"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := resourceFiles(root)
	if err != nil || len(files) != 1 || files[0].relative != "nested/keep.png" {
		t.Fatalf("%+v, %v", files, err)
	}
}

func TestParseFreshDeploy(t *testing.T) {
	options := parseOpts([]string{"-fresh", "-s", "fixture"})
	if !options.fresh || options.serial != "fixture" {
		t.Fatalf("unexpected options: %+v", options)
	}
}
