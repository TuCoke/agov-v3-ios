package resource

import (
	"archive/zip"
	"bytes"
	"image"
	"image/png"
	"sync"
	"testing"
)

func fixture(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, value := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte(value))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestEmptyPlaceholderAndMissingEntries(t *testing.T) {
	if !UseArchive(embedded) {
		t.Fatal("embedded placeholder is not a valid ZIP")
	}
	if Image("none") != nil {
		t.Fatal("missing image")
	}
	if _, ok := FindColors("none"); ok {
		t.Fatal("missing colors")
	}
	if _, ok := CompareColors("none"); ok {
		t.Fatal("missing compare")
	}
}
func TestPreloadAndTypedPointRecords(t *testing.T) {
	png := "\x89PNG\r\n\x1a\nencoded image"
	data := fixture(t, map[string]string{"images/按钮.png": png, "fonts.txt": "\uFEFF原$a55a$1$0.0.8$8\r\n", "find-colors.txt": "#comment\r\n取消自动=10,20,100,200, \"ffffff-101010,7,0,000000\", 0.9, 0, 0\r\n", "compare-colors.txt": "状态=\"10,20,ffffff,30,40,000000\", 0.9, 0\n"})
	if !UseArchive(data) {
		t.Fatal("valid archive rejected")
	}
	first := Image("按钮")
	if first == nil || string(*first) != png || Image("images/按钮.png") != first {
		t.Fatal("image pointer is not cached")
	}
	font, ok := Text("fonts")
	if !ok || font != "原$a55a$1$0.0.8$8\r\n" {
		t.Fatal(font)
	}
	find, ok := FindColors("取消自动")
	if !ok || find.X1 != 10 || find.Y1 != 20 || find.X2 != 100 || find.Y2 != 200 || find.Sim != float32(.9) || find.Colors != "ffffff-101010,7,0,000000" {
		t.Fatal(find)
	}
	cmp, ok := CompareColors("状态")
	if !ok || cmp.Colors != "10,20,ffffff,30,40,000000" {
		t.Fatal(cmp)
	}
	if !UseArchive(fixture(t, map[string]string{})) || Image("按钮") != nil {
		t.Fatal("old project cache leaked")
	}
	if UseArchive([]byte("bad zip")) || Image("按钮") != nil {
		t.Fatal("invalid replacement retained stale cache")
	}
}
func TestInvalidRecordsReturnMissingWithoutPanics(t *testing.T) {
	for _, line := range []string{
		`0,0,100,100,"ff,1,2,000000",0.9,0,0`,
		`0,0,100,100,"ffffff,1,2,000000",NaN,0,0`,
		`0,0,100,100,"ffffff,1,2,000000",0.9,9,0`,
		`0,0,100,100,"ffffff,1,2,000000",0.9,0,-1`,
		`0,0,100,100,"ffffff,1,2,000000",0.9,0,0,extra`,
	} {
		if _, ok := parseFind(line); ok {
			t.Fatal("invalid record accepted:", line)
		}
	}
	UseArchive(fixture(t, map[string]string{"find-colors.txt": "button=0,0,0,0,\"ffffff,1,1,000000\",0.9,0,0\nBUTTON=0,0,0,0,\"ffffff,1,1,000000\",0.9,0,0\n"}))
	if _, ok := FindColors("button"); ok {
		t.Fatal("ambiguous duplicate accepted")
	}
}
func TestArchiveResetIsSafeWithConcurrentReaders(t *testing.T) {
	data := fixture(t, map[string]string{"images/a.png": "\x89PNG\r\n\x1a\npayload"})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				UseArchive(data)
				if img := Image("a"); img != nil && len(*img) == 0 {
					t.Error("invalid published pointer")
				}
			}
		}()
	}
	wg.Wait()
}

func TestPNGAndBMPKeepTheirOriginalBytesAndUnambiguousAliases(t *testing.T) {
	png := "\x89PNG\r\n\x1a\npayload"
	bmp := "BM000000000000bitmap payload"
	if !UseArchive(fixture(t, map[string]string{"images/only.bmp": bmp, "images/button.png": png, "images/button.bmp": bmp})) {
		t.Fatal("mixed formats rejected")
	}
	if Image("only") == nil || Image("only") != Image("images/ONLY.BMP") || string(*Image("only")) != bmp {
		t.Fatal("BMP alias lost original bytes or pointer")
	}
	if Image("button") != nil {
		t.Fatal("ambiguous basename selected an arbitrary image")
	}
	if Image("button.png") == nil || Image("button.bmp") == nil || string(*Image("button.png")) != png || string(*Image("button.bmp")) != bmp {
		t.Fatal("explicit format lookup failed")
	}
	UseArchive(fixture(t, map[string]string{"images/wrong.bmp": png, "images/wrong.png": bmp}))
	if Image("wrong.bmp") != nil || Image("wrong.png") != nil {
		t.Fatal("mismatched file extension accepted")
	}
}

func TestDecodedResourceAliasesAndReplacement(t *testing.T) {
	defer UseArchive(embedded)
	var b bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.Pix[0], img.Pix[3] = 89, 255
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	if !UseArchive(fixture(t, map[string]string{"images/Test.png": b.String()})) {
		t.Fatal("archive rejected")
	}
	first := ImageNRGBA("test")
	if first == nil || first != ImageNRGBA("images/TEST.PNG") || first.NRGBAAt(0, 0).R != 89 {
		t.Fatal("decoded alias mismatch")
	}
	UseArchive(embedded)
	if ImageNRGBA("test") != nil {
		t.Fatal("stale decoded image")
	}
}
