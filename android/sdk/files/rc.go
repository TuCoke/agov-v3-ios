//go:build android

package files

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
)

// ReadRC reads an entry of up to 1 MiB from a project resource archive.
func ReadRC(relativePath, entry string) ([]byte, error) {
	if !filepath.IsLocal(relativePath) || relativePath == "." {
		return nil, fmt.Errorf("files: expected a relative resource path")
	}
	archive, err := zip.OpenReader(Path(relativePath))
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	file, err := archive.Open(entry)
	if err != nil {
		return nil, fmt.Errorf("files: open %s: %w", entry, err)
	}
	defer file.Close()
	const maxBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxBytes {
		return nil, fmt.Errorf("files: resource %s exceeds 1 MiB", entry)
	}
	return data, nil
}

// LoadColorPattern loads a named find or compare pattern from resources/agov.rc.
// Pass "find" to use it with images.FindMultiColors, or "compare" with images.DetectsMultiColors.
func LoadColorPattern(kind, name string) (string, error) {
	var entry string
	switch kind {
	case "find":
		entry = "find-colors.txt"
	case "compare":
		entry = "compare-colors.txt"
	default:
		return "", fmt.Errorf("files: invalid color pattern kind %q", kind)
	}
	data, err := ReadRC("agov.rc", entry)
	if err != nil {
		return "", err
	}
	var patterns map[string]string
	if err := json.Unmarshal(data, &patterns); err != nil {
		return "", err
	}
	pattern, ok := patterns[name]
	if !ok || pattern == "" {
		return "", fmt.Errorf("files: color pattern %q not found", name)
	}
	return pattern, nil
}
