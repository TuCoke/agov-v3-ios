package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func ensureIOSProjectMetadata() error {
	if err := os.MkdirAll("resources/META-INF", 0755); err != nil {
		return err
	}
	for name, content := range map[string]string{
		"ios.toml":                    "# AutoAgent iOS device project\n",
		"resources/META-INF/ios.toml": "appName = \"AutoAgent Script\"\nappPackage = \"dev.gomaton.ideproject\"\nautoRun = false\n\n[build]\ntarget = \"ipa\"\nobfuscate = false\n",
	} {
		file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		_, err = file.WriteString(content)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

// Only the SDK archive's text and image namespaces are embedded. Models and
// general files remain in the ordinary resources folder, not in the Go binary.
func iosResourceArchive(directory string) ([]byte, error) {
	entries := map[string][]byte{}
	var total int64
	limitFor := func(name string) int64 {
		if !strings.Contains(name, "/") && strings.HasSuffix(name, ".txt") {
			return 4_000_000
		}
		if strings.HasPrefix(name, "images/") && !strings.Contains(strings.TrimPrefix(name, "images/"), "/") && (strings.HasSuffix(name, ".png") || strings.HasSuffix(name, ".bmp")) {
			return 32 << 20
		}
		return 0
	}
	add := func(name string, input io.Reader, limit int64) error {
		if strings.ContainsAny(name, "\\\x00") {
			return fmt.Errorf("invalid SDK resource name: %q", name)
		}
		data, err := io.ReadAll(io.LimitReader(input, limit+1))
		if err != nil {
			return err
		}
		if int64(len(data)) > limit {
			return fmt.Errorf("SDK resource exceeds limit: %s", name)
		}
		total -= int64(len(entries[name]))
		total += int64(len(data))
		if total > 256<<20 || len(entries) >= 10000 {
			return fmt.Errorf("SDK resource archive exceeds limit")
		}
		entries[name] = data
		return nil
	}
	for _, name := range []string{"autogo.rc", "agov.rc"} {
		path := filepath.Join(directory, name)
		info, err := os.Stat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() > 256<<20 {
			return nil, fmt.Errorf("invalid SDK resource archive: %s", path)
		}
		archive, err := zip.OpenReader(path)
		if err != nil {
			return nil, err
		}
		if len(archive.File) > 10000 {
			archive.Close()
			return nil, fmt.Errorf("too many SDK resources")
		}
		for _, entry := range archive.File {
			key := strings.ToLower(entry.Name)
			limit := limitFor(key)
			if limit == 0 {
				continue
			}
			if entry.UncompressedSize64 > uint64(limit) {
				archive.Close()
				return nil, fmt.Errorf("SDK resource too large: %s", key)
			}
			input, err := entry.Open()
			if err != nil {
				archive.Close()
				return nil, err
			}
			err = add(key, input, limit)
			input.Close()
			if err != nil {
				archive.Close()
				return nil, err
			}
		}
		archive.Close()
	}
	err := filepath.WalkDir(directory, func(path string, d fs.DirEntry, err error) error {
		if os.IsNotExist(err) && path == directory {
			return nil
		}
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("resource symlink is unsupported: %s", path)
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(directory, path)
		if err != nil {
			return err
		}
		name := strings.ToLower(filepath.ToSlash(rel))
		limit := limitFor(name)
		if limit == 0 {
			return nil
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		defer input.Close()
		return add(name, input, limit)
	})
	if err != nil {
		return nil, err
	}
	var output bytes.Buffer
	w := zip.NewWriter(&output)
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		f, err := w.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(entries[name]); err != nil {
			return nil, err
		}
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func embedIOSProjectResources(project string) error {
	archive, err := iosResourceArchive(filepath.Join(project, "resources"))
	if err != nil {
		return err
	}
	// Stable embed paths keep identical resource archives cacheable by Go.
	file, err := os.OpenFile(filepath.Join(project, "agov_resources_snapshot.rc"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(archive)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	code, err := os.OpenFile(filepath.Join(project, "agov_resources_snapshot_ios.go"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(code, "//go:build ios && cgo\n\npackage main\n\nimport (_ \"embed\"; agovresource \"gomaton.dev/sdk/resource\")\n\n//go:embed %s\nvar agovProjectResourceSnapshot []byte\nfunc init(){if !agovresource.UseArchive(agovProjectResourceSnapshot){panic(\"invalid project resource archive\")}}\n", filepath.Base(file.Name()))
	closeErr = code.Close()
	if err != nil {
		return err
	}
	return closeErr
}
