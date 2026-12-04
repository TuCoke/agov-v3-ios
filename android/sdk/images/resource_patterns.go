//go:build android

package images

import "gomaton.dev/sdk/files"

// FindMultiColorsFromResource looks up a named pattern in agov.rc.
func FindMultiColorsFromResource(name string, displayIDs ...int) (int, int) {
	p, err := files.LoadColorPattern("find", name)
	if err != nil {
		return -1, -1
	}
	return FindMultiColors(0, 0, 0, 0, p, 0.9, 0, displayIDs...)
}

// DetectsMultiColorsFromResource checks a named absolute-coordinate pattern in agov.rc.
func DetectsMultiColorsFromResource(name string, displayIDs ...int) bool {
	p, err := files.LoadColorPattern("compare", name)
	return err == nil && DetectsMultiColors(p, 0.9, displayIDs...)
}
