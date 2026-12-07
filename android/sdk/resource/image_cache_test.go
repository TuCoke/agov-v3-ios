package resource

import (
	"bytes"
	"image"
	stdcolor "image/color"
	"image/png"
	"sync"
	"testing"
)

func TestDecodedResourceAliasesAndReplacement(t *testing.T) {
	defer UseArchive(embedded)
	im := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	im.SetNRGBA(0, 0, stdcolor.NRGBA{R: 81, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, im); err != nil {
		t.Fatal(err)
	}
	archive := fixture(t, map[string]string{"images/test.png": encoded.String()})
	if !UseArchive(archive) {
		t.Fatal("archive rejected")
	}
	first := ImageNRGBA("test")
	if first == nil || first.Pix[0] != 81 || ImageNRGBA("images/test.png") != first {
		t.Fatal("resource aliases do not share decode")
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ImageNRGBA("test") != first {
				t.Error("concurrent decode not shared")
			}
		}()
	}
	wg.Wait()
	if active.Load().decodedBytes.Load() != 8 {
		t.Fatal("multiple decoded allocations recorded")
	}
	UseArchive(archive)
	if ImageNRGBA("test") == first {
		t.Fatal("old project decode leaked")
	}
	UseArchive([]byte("invalid"))
	if ImageNRGBA("test") != nil {
		t.Fatal("invalid archive kept old template")
	}
}
