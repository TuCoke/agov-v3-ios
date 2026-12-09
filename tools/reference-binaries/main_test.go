package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSelectedPaths(t *testing.T) {
	for _, n := range []string{"../classes.dex", "/classes.dex", "C:/classes.dex", "resources/libs/arm64-v8a/../secret.so", "signing.p12", "session.json", "resources/libs/x86/libimgui.so", "platforms/ios/shell/AutoGoRunner.app/ct_bypass"} {
		if selectedPath(n) {
			t.Fatalf("unexpected selection %q", n)
		}
	}
	for _, n := range []string{"classes.dex", "AutoGo/core/ios/libSTKit.a", "platforms/ios/shell/AutoGoRunner.app/agoverlayd", "resources/libs/arm64-v8a/libimgui.so"} {
		if !selectedPath(n) {
			t.Fatal(n)
		}
	}
}

func TestEmbeddedZIPAndNoOverwrite(t *testing.T) {
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	for name, body := range map[string]string{"classes.dex": "binary-fixture", "session.json": "not-a-reference-sample"} {
		w, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(body)); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	input := filepath.Join(t.TempDir(), "test.exe")
	if e := os.WriteFile(input, append([]byte("MZ test prefix"), archive.Bytes()...), 0600); e != nil {
		t.Fatal(e)
	}
	out := filepath.Join(t.TempDir(), "new")
	if e := run(input, out); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(out, "archive-01/classes.dex"))
	if e != nil || string(b) != "binary-fixture" {
		t.Fatalf("%s %v", b, e)
	}
	if _, e = os.Stat(filepath.Join(out, "archive-01/session.json")); !os.IsNotExist(e) {
		t.Fatal("unselected file extracted")
	}
	if e := run(input, out); e == nil {
		t.Fatal("overwrote existing snapshot")
	}
}
