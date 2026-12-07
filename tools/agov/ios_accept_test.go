package main

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestAcceptanceRejectsBlankDecodedVideo(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 320, 480))
	encode := func() []byte {
		var b bytes.Buffer
		if err := png.Encode(&b, im); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	if visibleAcceptanceFrame(encode()) {
		t.Fatal("black video counted as visible")
	}
	for y := 0; y < 480; y++ {
		im.SetNRGBA(0, y, color.NRGBA{G: 255, A: 255})
	}
	if visibleAcceptanceFrame(encode()) {
		t.Fatal("single codec edge counted as screen content")
	}
	for y := 40; y < 140; y++ {
		for x := 40; x < 140; x++ {
			im.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	if !visibleAcceptanceFrame(encode()) {
		t.Fatal("visible test panel rejected")
	}
}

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
