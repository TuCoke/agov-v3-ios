// Package files 设备侧文件系统(纯 Go 标准库)。路径为设备绝对路径;项目 resources 下用 Path() 取。
package files

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func Exists(path string) bool { _, err := os.Stat(path); return err == nil }
func IsFile(path string) bool { fi, err := os.Stat(path); return err == nil && !fi.IsDir() }
func IsDir(path string) bool  { fi, err := os.Stat(path); return err == nil && fi.IsDir() }

// EnsureDir 确保目录存在(递归)。
func EnsureDir(path string) error { return os.MkdirAll(path, 0o755) }

func Read(path string) (string, error)      { b, err := os.ReadFile(path); return string(b), err }
func ReadBytes(path string) ([]byte, error) { return os.ReadFile(path) }

func Write(path, text string) error { return WriteBytes(path, []byte(text)) }
func WriteBytes(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Append 追加文本(不存在则创建)。
func Append(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(text)
	return err
}

func Copy(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return WriteBytes(to, b)
}

func Move(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.Rename(from, to)
}

func Rename(path, newName string) error {
	return os.Rename(path, filepath.Join(filepath.Dir(path), newName))
}

// Remove 删除文件或目录(递归)。
func Remove(path string) error { return os.RemoveAll(path) }

// ClearDir 清空目录内容,返回删掉的条目数。
func ClearDir(path string) (int, error) {
	es, err := os.ReadDir(path)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range es {
		if os.RemoveAll(filepath.Join(path, e.Name())) == nil {
			n++
		}
	}
	return n, nil
}

func GetName(path string) string { return filepath.Base(path) }
func GetNameWithoutExtension(path string) string {
	b := filepath.Base(path)
	return strings.TrimSuffix(b, filepath.Ext(b))
}
func GetExtension(path string) string { return strings.TrimPrefix(filepath.Ext(path), ".") }

// GetMd5 文件 MD5(hex)。
func GetMd5(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ListDir 列目录(仅一级)。
func ListDir(path string) ([]Entry, error) {
	es, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(es))
	for _, e := range es {
		var size int64
		if fi, err := e.Info(); err == nil {
			size = fi.Size()
		}
		out = append(out, Entry{Name: e.Name(), IsDir: e.IsDir(), Size: size})
	}
	return out, nil
}
