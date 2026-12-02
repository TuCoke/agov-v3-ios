//go:build android

package dotocr

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestPackedDictionaryInputParity(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 24, 18))
	for y := 8; y < 10; y++ {
		for x := 7; x < 11; x++ {
			im.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "glyph.png")
	if err := os.WriteFile(path, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	enc := base64.StdEncoding.EncodeToString(b.Bytes())
	id := SetDict("A$ff$1$0.0.8$4")
	if id <= 0 {
		t.Fatal(id)
	}
	x, y := FindStrFromPath(path, "A", "ffffff-000000", 1, id)
	if x != 7 || y != 8 {
		t.Fatal(x, y)
	}
	x, y = FindStrFromBase64(enc, "A", "ffffff-000000", 1, id)
	if x != 7 || y != 8 {
		t.Fatal(x, y)
	}
	if text := OcrFromPath(path, "ffffff-000000", 1, false, id); text != "A" {
		t.Fatal(text)
	}
	if text := OcrFromBase64(enc, "ffffff-000000", 1, false, id); text != "A" {
		t.Fatal(text)
	}
	for _, bad := range []string{"", "%%%", "YQ=="} {
		x, y = FindStrFromBase64(bad, "A", "ffffff", 1, id)
		if x != -1 || y != -1 {
			t.Fatal(x, y)
		}
	}
}
