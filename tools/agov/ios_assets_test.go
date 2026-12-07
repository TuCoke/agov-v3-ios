package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestIOSIconsFlattenTransparency(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "icon.png")
	img := image.NewNRGBA(image.Rect(0, 0, 180, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 180; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 128})
		}
	}
	f, err := os.Create(source)
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	destination := filepath.Join(dir, "icons")
	if err = prepareIOSIcons(source, destination); err != nil {
		t.Fatal(err)
	}
	for name, size := range map[string]int{"AppIcon60x60@2x.png": 120, "AppIcon60x60@3x.png": 180, "AppIcon76x76@2x.png": 152, "AppIcon83.5x83.5@2x.png": 167} {
		f, err = os.Open(filepath.Join(destination, name))
		if err != nil {
			t.Fatal(err)
		}
		output, e := png.Decode(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		if output.Bounds().Dx() != size || output.Bounds().Dy() != size {
			t.Fatalf("incorrect icon dimensions for %s", name)
		}
		r, g, b, a := output.At(0, 0).RGBA()
		if r != 65535 || g < 32000 || g > 33000 || b != g || a != 65535 {
			t.Fatalf("icon must composite transparency on white: %d %d %d %d", r, g, b, a)
		}
	}
}

func TestIOSPackageRejectsUnsupportedOptions(t *testing.T) {
	valid := iosBuildOptions{Target: "ipa", AppName: "测试", AppPackage: "dev.gomaton.example", AutoRun: true}
	if err := validateIOSBuildOptions(valid); err != nil {
		t.Fatal(err)
	}
	for _, options := range []iosBuildOptions{
		{Target: "ipa", AppName: "Test", AppPackage: "invalid"},
		{Target: "ipa", AppName: "Test", AppPackage: "dev.example", Obfuscate: true},
		{Target: "deb", AppName: "Test", AppPackage: "dev.example"},
	} {
		if err := validateIOSBuildOptions(options); err == nil {
			t.Fatalf("unsupported options accepted: %+v", options)
		}
	}
}
