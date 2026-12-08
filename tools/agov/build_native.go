package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/gofrs/flock"
)

func buildEnvironment(base []string, values map[string]string) []string {
	var result []string
	for _, item := range base {
		key, _, _ := strings.Cut(item, "=")
		found := false
		for name := range values {
			if strings.EqualFold(name, key) {
				found = true
				break
			}
		}
		if !found {
			result = append(result, item)
		}
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		result = append(result, key+"="+values[key])
	}
	return result
}

var buildCommandContext = context.Background()

func buildOutput(dir string, environment []string, program string, args ...string) ([]byte, error) {
	cmd := backgroundCommandContext(buildCommandContext, program, args...)
	cmd.Dir = dir
	cmd.Env = environment
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%s: %w\n%s", filepath.Base(program), err, output)
	}
	return output, nil
}

func nativeHostTag() string {
	switch runtime.GOOS {
	case "windows":
		return "windows-x86_64"
	case "darwin":
		return "darwin-x86_64"
	default:
		return "linux-x86_64"
	}
}

func buildLock(path string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	lock := flock.New(path)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	ok, err := lock.TryLockContext(ctx, 200*time.Millisecond)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("timed out waiting for build lock: %s", path)
	}
	return func() { _ = lock.Unlock(); _ = lock.Close() }, nil
}

func copyBuildFile(source, target string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	if old, e := os.Open(target); e == nil {
		a := sha256.New()
		b := sha256.New()
		_, e1 := io.Copy(a, input)
		_, e2 := io.Copy(b, old)
		old.Close()
		if e1 != nil {
			return e1
		}
		if e2 == nil && bytes.Equal(a.Sum(nil), b.Sum(nil)) {
			return nil
		}
		if _, err = input.Seek(0, 0); err != nil {
			return err
		}
	}
	if err = os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	output, err := os.CreateTemp(filepath.Dir(target), "agov-copy-*")
	if err != nil {
		return err
	}
	name := output.Name()
	defer os.Remove(name)
	_, err = io.Copy(output, input)
	closeErr := output.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if info, e := input.Stat(); e == nil {
		_ = os.Chmod(name, info.Mode().Perm())
	}
	return os.Rename(name, target)
}

func sourceFiles(root, suffix string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("source symlink unsupported: %s", path)
		}
		if !entry.IsDir() && strings.HasSuffix(path, suffix) {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func fingerprintFiles(files []string) (string, error) {
	h := sha256.New()
	for _, path := range files {
		_, _ = h.Write([]byte(path + "\x00"))
		f, err := os.Open(path)
		if err != nil {
			return "", err
		}
		_, err = io.Copy(h, f)
		f.Close()
		if err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
