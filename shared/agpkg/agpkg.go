package agpkg

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"autogov.dev/agov-cloud/shared/protocol"
)

type Package struct {
	Manifest     protocol.ScriptManifest
	ParamsSchema map[string]any
	FilePath     string
	SizeBytes    int64
}

// Inspect reads and validates a .agpkg archive on disk without extracting it.
func Inspect(path string) (*Package, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		f.Close()
		return nil, err
	}
	f.Close()
	pkgHash := hex.EncodeToString(h.Sum(nil))

	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("open agpkg zip: %w", err)
	}
	defer zr.Close()

	var manifest protocol.ScriptManifest
	var hasManifest bool
	var schema map[string]any
	platforms := map[string]bool{}

	for _, zf := range zr.File {
		name := filepath.ToSlash(strings.TrimPrefix(zf.Name, "./"))
		switch name {
		case "manifest.json":
			rc, err := zf.Open()
			if err != nil {
				return nil, err
			}
			err = json.NewDecoder(rc).Decode(&manifest)
			rc.Close()
			if err != nil {
				return nil, fmt.Errorf("parse manifest.json: %w", err)
			}
			hasManifest = true
		case "params.schema.json":
			rc, err := zf.Open()
			if err != nil {
				return nil, err
			}
			_ = json.NewDecoder(rc).Decode(&schema)
			rc.Close()
		case "bin/android-arm64":
			platforms["android-arm64"] = true
		case "bin/ios-arm64":
			platforms["ios-arm64"] = true
		}
	}

	if !hasManifest {
		return nil, errors.New("invalid agpkg: missing manifest.json")
	}
	if strings.TrimSpace(manifest.ID) == "" || strings.TrimSpace(manifest.Name) == "" {
		return nil, errors.New("invalid manifest.json: id and name are required")
	}
	if manifest.Version == "" {
		manifest.Version = "1.0.0"
	}
	if len(manifest.Platforms) == 0 {
		for p := range platforms {
			manifest.Platforms = append(manifest.Platforms, p)
		}
	}
	manifest.SHA256 = pkgHash
	return &Package{
		Manifest:     manifest,
		ParamsSchema: schema,
		FilePath:     path,
		SizeBytes:    st.Size(),
	}, nil
}

// ExtractTo safely unpacks a .agpkg archive into destDir, guarding against Zip Slip.
func ExtractTo(pkgPath, destDir string) error {
	zr, err := zip.OpenReader(pkgPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	cleanDest, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cleanDest, 0o755); err != nil {
		return err
	}

	for _, zf := range zr.File {
		rel := filepath.Clean(filepath.FromSlash(zf.Name))
		if strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			return fmt.Errorf("unsafe zip entry path: %s", zf.Name)
		}
		target := filepath.Join(cleanDest, rel)
		if !strings.HasPrefix(target, cleanDest+string(os.PathSeparator)) && target != cleanDest {
			return fmt.Errorf("zip slip blocked: %s", zf.Name)
		}
		if zf.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		closeErr := out.Close()
		rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

// Build creates a valid .agpkg file from a directory containing bin/ and optional resources/.
func Build(outPath string, manifest protocol.ScriptManifest, schema map[string]any, files map[string][]byte) error {
	if manifest.CreatedAt == "" {
		manifest.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if manifest.Files == nil {
		manifest.Files = make(map[string]string, len(files))
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()

	zw := zip.NewWriter(out)
	for rel, data := range files {
		sum := sha256.Sum256(data)
		norm := filepath.ToSlash(strings.TrimPrefix(rel, "/"))
		manifest.Files[norm] = hex.EncodeToString(sum[:])
		w, err := zw.Create(norm)
		if err != nil {
			zw.Close()
			return err
		}
		if _, err := w.Write(data); err != nil {
			zw.Close()
			return err
		}
	}

	if schema != nil {
		raw, err := json.MarshalIndent(schema, "", "  ")
		if err != nil {
			zw.Close()
			return err
		}
		w, err := zw.Create("params.schema.json")
		if err != nil {
			zw.Close()
			return err
		}
		if _, err := w.Write(raw); err != nil {
			zw.Close()
			return err
		}
	}

	mRaw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		zw.Close()
		return err
	}
	mw, err := zw.Create("manifest.json")
	if err != nil {
		zw.Close()
		return err
	}
	if _, err := mw.Write(mRaw); err != nil {
		zw.Close()
		return err
	}
	return zw.Close()
}
