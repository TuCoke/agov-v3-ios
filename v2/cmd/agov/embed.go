package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// unpackEmbeddedSDK 把内嵌的真身 SDK 解到临时目录，返回目录与清理函数。
// 没有内嵌（普通 go build）时返回空串。
func unpackEmbeddedSDK() (string, func(), error) {
	if len(sdkZip) == 0 {
		return "", func() {}, nil
	}
	dir, err := os.MkdirTemp("", "agov-sdk-")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	if err := unzipTo(sdkZip, dir); err != nil {
		cleanup()
		return "", func() {}, err
	}
	return dir, cleanup, nil
}

// unzipTo 把 zip 内容解到 dir（拒绝越界路径）。
func unzipTo(data []byte, dir string) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("内嵌 SDK 损坏: %w", err)
	}
	root := filepath.Clean(dir) + string(os.PathSeparator)
	for _, f := range r.File {
		target := filepath.Join(dir, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(filepath.Clean(target)+string(os.PathSeparator), root) &&
			filepath.Clean(target) != filepath.Clean(dir) {
			return fmt.Errorf("内嵌 SDK 里有非法路径: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(target)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
