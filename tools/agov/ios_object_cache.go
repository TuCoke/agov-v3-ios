package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type iosObjectDependency struct {
	Path   string
	SHA256 string
}

type iosObjectManifest struct {
	Version      int
	ObjectSHA256 string
	Dependencies []iosObjectDependency
}

func iosFileDigest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Clang's -MD includes system headers, not just our own headers. Therefore an
// SDK header change invalidates the object even when SDKSettings is unchanged.
func iosObjectDependencies(raw []byte, cwd string) ([]string, error) {
	s := strings.ReplaceAll(string(raw), "\\\r\n", "")
	s = strings.ReplaceAll(s, "\\\n", "")
	_, s, ok := strings.Cut(s, "agov-object:")
	if !ok {
		return nil, fmt.Errorf("invalid Clang dependency target")
	}
	var names []string
	var token strings.Builder
	flush := func() {
		if token.Len() == 0 {
			return
		}
		path := token.String()
		token.Reset()
		if !filepath.IsAbs(path) {
			path = filepath.Join(cwd, path)
		}
		names = append(names, filepath.Clean(path))
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && i+1 < len(s) && strings.ContainsRune(" \t#\\", rune(s[i+1])) {
			i++
			token.WriteByte(s[i])
			continue
		}
		if c == '$' && i+1 < len(s) && s[i+1] == '$' {
			i++
			token.WriteByte('$')
			continue
		}
		if strings.ContainsRune(" \t\r\n", rune(c)) {
			flush()
			continue
		}
		token.WriteByte(c)
	}
	flush()
	if len(names) == 0 {
		return nil, fmt.Errorf("empty Clang dependency list")
	}
	return names, nil
}

func validIOSObject(cache string) bool {
	raw, err := os.ReadFile(filepath.Join(cache, "object.json"))
	if err != nil {
		return false
	}
	var m iosObjectManifest
	if json.Unmarshal(raw, &m) != nil || m.Version != 1 || len(m.Dependencies) == 0 {
		return false
	}
	for _, dep := range m.Dependencies {
		digest, err := iosFileDigest(dep.Path)
		if err != nil || digest != dep.SHA256 {
			return false
		}
	}
	digest, err := iosFileDigest(filepath.Join(cache, "object.o"))
	return err == nil && digest == m.ObjectSHA256
}

func compileIOSObject(root string, t iosToolchain, flags []string, object string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	compiler, err := os.Stat(t.clang)
	if err != nil {
		return err
	}
	normalized := append([]string(nil), flags...)
	for i := 0; i+1 < len(normalized); i++ {
		if normalized[i] == "-o" {
			normalized[i+1] = "<object>"
			i++
		}
	}
	searchEnvironment := []string{os.Getenv("CPATH"), os.Getenv("C_INCLUDE_PATH"), os.Getenv("OBJC_INCLUDE_PATH"), os.Getenv("SDKROOT")}
	identity, _ := json.Marshal([]any{1, t.clang, compiler.Size(), compiler.ModTime().UnixNano(), cwd, normalized, searchEnvironment})
	key := sha256.Sum256(identity)
	cache := filepath.Join(root, "out", "ios", "object-cache", hex.EncodeToString(key[:]))
	unlock, err := buildLock(cache + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	if os.Getenv("AGOV_IOS_REBUILD_NATIVE") != "1" && validIOSObject(cache) {
		return copyBuildFile(filepath.Join(cache, "object.o"), object)
	}
	if err = os.MkdirAll(cache, 0755); err != nil {
		return err
	}
	depfile := object + ".d"
	defer os.Remove(depfile)
	args := append(append([]string(nil), flags...), "-MD", "-MF", depfile, "-MT", "agov-object")
	if _, err = buildOutput("", nil, t.clang, args...); err != nil {
		return err
	}
	raw, err := os.ReadFile(depfile)
	if err != nil {
		return err
	}
	dependencies, err := iosObjectDependencies(raw, cwd)
	if err != nil {
		return err
	}
	m := iosObjectManifest{Version: 1}
	for _, path := range dependencies {
		digest, e := iosFileDigest(path)
		if e != nil {
			return e
		}
		m.Dependencies = append(m.Dependencies, iosObjectDependency{Path: path, SHA256: digest})
	}
	if m.ObjectSHA256, err = iosFileDigest(object); err != nil {
		return err
	}
	if err = copyBuildFile(object, filepath.Join(cache, "object.o")); err != nil {
		return err
	}
	raw, err = json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(cache, "object.json"), raw, 0600)
}
