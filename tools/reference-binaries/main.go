// reference-binaries archives selected release binaries as analysis data only.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxFile = 64 << 20
const maxTotal = 256 << 20

type sample struct {
	Path   string
	Bytes  uint64
	SHA256 string `json:",omitempty"`
}
type manifest struct {
	Artifact       string
	ArtifactSHA256 string
	ArtifactBytes  int
	Archives       int
	Files          []sample
	Scope          string
}
type selected struct {
	file *zip.File
	path string
}

func selectedPath(n string) bool {
	if strings.Contains(n, "\\") || strings.Contains(n, ":") || !filepath.IsLocal(filepath.FromSlash(n)) {
		return false
	}
	switch n {
	case "classes.dex", "AutoGo/core/ios/libSTKit.a", "AutoGo/core/rhino.dex", "platforms/android/Release/classes.dex",
		"platforms/ios/shell/AutoGoRunner.app/AutoGoRunner", "platforms/ios/shell/AutoGoRunner.app/agoverlayd", "platforms/ios/shell/AutoGoRunner.app/floatball",
		"app-release/assets/shell.dex", "app-release/classes.dex", "app-release/classes2.dex", "app-release/classes3.dex":
		return true
	}
	return strings.HasPrefix(n, "resources/libs/arm64-v8a/") && strings.HasSuffix(n, ".so") && strings.Count(n, "/") == 3
}
func scan(b []byte) ([]selected, int, error) {
	var files []selected
	count := 0
	var total uint64
	for pos := 0; pos < len(b)-21; {
		index := bytes.Index(b[pos:], []byte{'P', 'K', 5, 6})
		if index < 0 {
			break
		}
		end := pos + index
		pos = end + 4
		if end+22 > len(b) {
			continue
		}
		size := int64(binary.LittleEndian.Uint32(b[end+12:]))
		offset := int64(binary.LittleEndian.Uint32(b[end+16:]))
		comment := int64(binary.LittleEndian.Uint16(b[end+20:]))
		start := int64(end) - size - offset
		finish := int64(end) + 22 + comment
		if start < 0 || finish > int64(len(b)) {
			continue
		}
		z, err := zip.NewReader(bytes.NewReader(b[start:finish]), finish-start)
		if err != nil || len(z.File) == 0 {
			continue
		}
		count++
		for _, f := range z.File {
			if f.FileInfo().IsDir() || !selectedPath(f.Name) {
				continue
			}
			if f.UncompressedSize64 > maxFile || total > maxTotal-f.UncompressedSize64 {
				return nil, count, fmt.Errorf("sample size limit exceeded: %s", f.Name)
			}
			total += f.UncompressedSize64
			files = append(files, selected{f, fmt.Sprintf("archive-%02d/%s", count, f.Name)})
		}
	}
	return files, count, nil
}
func run(input, output string) error {
	b, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(b)
	files, count, err := scan(b)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no selected embedded binary samples found")
	}
	m := manifest{filepath.Base(input), hex.EncodeToString(sum[:]), len(b), count, nil, "Selected iOS host/STKit, Android DEX and ARM64 native samples; not source code or a full release backup. No signing/session data. Never executed by this tool."}
	if output != "" {
		if _, e := os.Lstat(output); e == nil {
			return fmt.Errorf("refusing to overwrite %s", output)
		} else if !os.IsNotExist(e) {
			return e
		}
		if err = os.MkdirAll(output, 0755); err != nil {
			return err
		}
	}
	for _, s := range files {
		item := sample{Path: s.path, Bytes: s.file.UncompressedSize64}
		if output != "" {
			r, e := s.file.Open()
			if e != nil {
				return e
			}
			data, e := io.ReadAll(io.LimitReader(r, maxFile+1))
			closeErr := r.Close()
			if e != nil {
				return e
			}
			if closeErr != nil {
				return closeErr
			}
			if uint64(len(data)) != item.Bytes {
				return fmt.Errorf("sample length mismatch: %s", s.path)
			}
			h := sha256.Sum256(data)
			item.SHA256 = hex.EncodeToString(h[:])
			dest := filepath.Join(output, filepath.FromSlash(s.path))
			if e = os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
				return e
			}
			if e = os.WriteFile(dest, data, 0644); e != nil {
				return e
			}
			// Verify persisted bytes, not only the in-memory extraction.
			written, e := os.ReadFile(dest)
			if e != nil {
				return e
			}
			if sha256.Sum256(written) != h {
				return fmt.Errorf("written sample hash mismatch: %s", s.path)
			}
		}
		m.Files = append(m.Files, item)
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if output != "" {
		return os.WriteFile(filepath.Join(output, "inventory.json"), data, 0644)
	}
	fmt.Println(string(data))
	return nil
}
func main() {
	in := flag.String("input", "", "original autogo.exe")
	out := flag.String("out", "", "new output folder; omit to list only")
	flag.Parse()
	if *in == "" {
		fmt.Fprintln(os.Stderr, "-input is required")
		os.Exit(2)
	}
	if err := run(*in, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
