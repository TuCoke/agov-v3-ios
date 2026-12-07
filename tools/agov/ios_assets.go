package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func validateIOSBuildOptions(options iosBuildOptions) error {
	if options.Target != "ipa" && options.Target != "ios" {
		return fmt.Errorf("own packager currently supports IPA and iOS executable targets")
	}
	if strings.TrimSpace(options.AppName) == "" || !regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`).MatchString(options.AppPackage) {
		return fmt.Errorf("invalid application name or identifier")
	}
	if options.Obfuscate {
		return fmt.Errorf("iOS code obfuscation is not configured")
	}
	return nil
}

func prepareIOSIcons(source, destination string) error {
	f, err := os.Open(source)
	if err != nil {
		return err
	}
	defer f.Close()
	config, err := png.DecodeConfig(f)
	if err != nil {
		return fmt.Errorf("invalid PNG icon: %w", err)
	}
	if config.Width != config.Height || config.Width < 180 || config.Width > 4096 {
		return fmt.Errorf("iOS icon must be a square PNG between 180 and 4096 pixels")
	}
	if _, err = f.Seek(0, 0); err != nil {
		return err
	}
	input, err := png.Decode(f)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(destination, 0755); err != nil {
		return err
	}
	for name, size := range map[string]int{"AppIcon60x60@2x.png": 120, "AppIcon60x60@3x.png": 180, "AppIcon76x76@2x.png": 152, "AppIcon83.5x83.5@2x.png": 167} {
		output := image.NewNRGBA(image.Rect(0, 0, size, size))
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				r, g, b, a := input.At(x*config.Width/size, y*config.Height/size).RGBA()
				output.SetNRGBA(x, y, color.NRGBA{uint8((r + 65535 - a) >> 8), uint8((g + 65535 - a) >> 8), uint8((b + 65535 - a) >> 8), 255})
			}
		}
		file, e := os.Create(filepath.Join(destination, name))
		if e != nil {
			return e
		}
		e = png.Encode(file, output)
		closeErr := file.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
