//go:build !android

package images

func Screencap(targetW, quality int) []byte { return nil }
