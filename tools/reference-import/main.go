// reference-import archives readable release source as data, never executes it.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type inputs []string

func (v *inputs) String() string     { return strings.Join(*v, ", ") }
func (v *inputs) Set(s string) error { *v = append(*v, s); return nil }

type fileRecord struct {
	Path    string
	SHA256  string
	Bytes   int64
	Origins []string
}
type skippedRecord struct {
	Input, Path, Reason string
	Bytes               int64
}
type inventory struct {
	Version, Snapshot, CreatedUTC string
	Artifact                      *fileRecord
	Files                         []fileRecord
	Excluded                      []skippedRecord
}

var extensions = map[string]bool{}

func init() {
	for _, e := range strings.Fields(".go .mod .sum .m .mm .h .hpp .c .cpp .cc .inc .java .kt .kts .rs .ps1 .py .sh .bat .cmd .md .txt .xml .json .toml .yml .yaml .properties .plist .entitlements .gradle .html .js .ts .css .svg .cmake .mk .proto .s .asm .def .rc .in") {
		extensions[e] = true
	}
}
func digest(path string) (string, int64, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", 0, e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), n, e
}
func readable(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	if strings.Contains(base, "session") && strings.HasSuffix(base, ".json") || base == ".env" || strings.Contains(base, "credential") {
		return false
	}
	if extensions[strings.ToLower(filepath.Ext(path))] {
		return true
	}
	return base == "license" || base == "notice" || base == "copying" || base == "makefile" || base == ".gitignore"
}
func clean(s string) bool {
	return s != "" && !filepath.IsAbs(s) && !strings.ContainsAny(s, ":\\") && !strings.Contains(s, "..") && !strings.HasPrefix(s, "/")
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
func run() error {
	var sources inputs
	repo := flag.String("repo", ".", "v3 repository root")
	version := flag.String("version", "", "upstream release version")
	snapshot := flag.String("snapshot", time.Now().UTC().Format("20060102-150405"), "unique extraction snapshot")
	artifact := flag.String("artifact", "", "optional original release EXE; record hash only")
	flag.Var(&sources, "input", "repeatable category=directory-or-source-file; same-category duplicates are deduplicated")
	flag.Parse()
	if !regexp.MustCompile(`^[0-9]+(\.[0-9]+){1,3}$`).MatchString(*version) || !clean(*snapshot) || len(sources) == 0 {
		return fmt.Errorf("provide -version, safe -snapshot, and at least one -input")
	}
	root, e := filepath.Abs(*repo)
	if e != nil {
		return e
	}
	if _, e = os.Stat(filepath.Join(root, "ios", "sdk", "go.mod")); e != nil {
		return fmt.Errorf("not a v3 repository: %w", e)
	}
	parent := filepath.Join(root, "third_party", "autogo-reference", "releases", *version)
	if e = os.MkdirAll(parent, 0755); e != nil {
		return e
	}
	target := filepath.Join(parent, *snapshot)
	if e = os.Mkdir(target, 0755); e != nil {
		return fmt.Errorf("snapshot must be new, never overwrite an archive: %w", e)
	}
	report := inventory{Version: *version, Snapshot: *snapshot, CreatedUTC: time.Now().UTC().Format(time.RFC3339)}
	if *artifact != "" {
		sum, n, err := digest(*artifact)
		if err != nil {
			return err
		}
		report.Artifact = &fileRecord{Path: filepath.Base(*artifact), SHA256: sum, Bytes: n}
	}
	seen := map[string]int{}
	for inputIndex, spec := range sources {
		category, path, ok := strings.Cut(spec, "=")
		if !ok || !clean(category) {
			return fmt.Errorf("invalid input: %q", spec)
		}
		input, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		info, err := os.Lstat(input)
		if err != nil {
			return err
		}
		base := input
		if !info.IsDir() {
			base = filepath.Dir(input)
		}
		err = filepath.WalkDir(input, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			relative, err := filepath.Rel(base, path)
			if err != nil {
				return err
			}
			if d.Type()&os.ModeSymlink != 0 {
				report.Excluded = append(report.Excluded, skippedRecord{Input: spec, Path: filepath.ToSlash(relative), Reason: "symlink"})
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				if d.Name() == ".git" || d.Name() == "node_modules" || d.Name() == "__pycache__" {
					return filepath.SkipDir
				}
				return nil
			}
			stat, err := d.Info()
			if err != nil {
				return err
			}
			if !readable(path) {
				report.Excluded = append(report.Excluded, skippedRecord{Input: spec, Path: filepath.ToSlash(relative), Reason: "binary, credential, or non-source extension", Bytes: stat.Size()})
				return nil
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if bytes.IndexByte(content, 0) >= 0 {
				report.Excluded = append(report.Excluded, skippedRecord{Input: spec, Path: filepath.ToSlash(relative), Reason: "binary content in text-named file", Bytes: stat.Size()})
				return nil
			}
			sum, n, err := digest(path)
			if err != nil {
				return err
			}
			rel := filepath.ToSlash(filepath.Join(category, relative))
			origin := spec + ":" + filepath.ToSlash(relative)
			if prior, ok := seen[strings.ToLower(rel)]; ok {
				if report.Files[prior].SHA256 == sum {
					report.Files[prior].Origins = append(report.Files[prior].Origins, origin)
					return nil
				}
				rel = fmt.Sprintf("variants/input-%02d/%s", inputIndex+1, rel)
			}
			destination := filepath.Join(target, filepath.FromSlash(rel))
			if !strings.HasPrefix(destination, target+string(os.PathSeparator)) {
				return fmt.Errorf("archive path escapes snapshot")
			}
			if err = os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
				return err
			}
			src, err := os.Open(path)
			if err != nil {
				return err
			}
			dst, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
			if err != nil {
				src.Close()
				return err
			}
			_, err = io.Copy(dst, src)
			src.Close()
			closeErr := dst.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
			actual, _, err := digest(destination)
			if err != nil {
				return err
			}
			if actual != sum {
				return fmt.Errorf("copied file hash mismatch: %s", rel)
			}
			seen[strings.ToLower(rel)] = len(report.Files)
			report.Files = append(report.Files, fileRecord{Path: rel, SHA256: sum, Bytes: n, Origins: []string{origin}})
			return nil
		})
		if err != nil {
			return err
		}
	}
	data, e := json.MarshalIndent(report, "", "  ")
	if e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(target, "inventory.json"), append(data, '\n'), 0644); e != nil {
		return e
	}
	readme := fmt.Sprintf("# AutoGo %s source reference snapshot\n\nExtraction snapshot: %s. Files: %d; exclusions: %d.\n\nReadable source and text resources only. Original directory structure is preserved within each category. Identical copies have multiple Origins in inventory.json; conflicting copies are preserved under variants.\n\nThis is not a claim of complete original source or buildability. DEX, native libraries, executables, models and signing/session material are excluded. Source availability and file hashes are listed in inventory.json. Do not use this reference tree as the production SDK or execute imported scripts automatically.\n", *version, *snapshot, len(report.Files), len(report.Excluded))
	if e = os.WriteFile(filepath.Join(target, "README.md"), []byte(readme), 0644); e != nil {
		return e
	}
	fmt.Printf("Archived %d readable files; excluded %d entries. %s\n", len(report.Files), len(report.Excluded), target)
	return nil
}
