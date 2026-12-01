// Package files 设备侧文件系统(纯 Go 标准库)。路径为设备绝对路径;项目 resources 下用 Path() 取。
//
// 能力总览:
//   - 判断:Exists / IsFile / IsDir。
//   - 读写:Read / ReadBytes、Write / WriteBytes、Append 追加(均自动建父目录)。
//   - 目录:EnsureDir、ListDir 列一级、ClearDir 清空。
//   - 增删移:Copy / Move / Rename / Remove。
//   - 路径与摘要:Path 取 resources 相对路径、GetName / GetNameWithoutExtension / GetExtension、GetMd5。
package files

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Exists 路径是否存在(文件或目录)。
func Exists(path string) bool { _, err := os.Stat(path); return err == nil }

// IsFile 路径存在且是普通文件。
func IsFile(path string) bool { fi, err := os.Stat(path); return err == nil && !fi.IsDir() }

// IsDir 路径存在且是目录。
func IsDir(path string) bool { fi, err := os.Stat(path); return err == nil && fi.IsDir() }

// EnsureDir 确保目录存在(递归)。
func EnsureDirWithError(path string) error { return os.MkdirAll(path, 0o755) }

// Read 读取整个文件为字符串。
func ReadWithError(path string) (string, error) { b, err := os.ReadFile(path); return string(b), err }

// ReadBytes 读取整个文件为字节。
func ReadBytesWithError(path string) ([]byte, error) { return os.ReadFile(path) }

// Write 写入文本(覆盖;父目录不存在则自动创建)。
func WriteWithError(path, text string) error { return WriteBytesWithError(path, []byte(text)) }

// WriteBytes 写入字节(覆盖;父目录不存在则自动创建)。
func WriteBytesWithError(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Append 追加文本(不存在则创建)。
func AppendWithError(path, text string) error {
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

// Copy 复制文件内容 from → to(覆盖;to 的父目录自动创建)。
func CopyWithError(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return WriteBytesWithError(to, b)
}

// Move 移动 from → to(to 的父目录自动创建)。
func MoveWithError(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.Rename(from, to)
}

// Rename 在原目录内把 path 改名为 newName(仅文件名,不含目录)。
func RenameWithError(path, newName string) error {
	return os.Rename(path, filepath.Join(filepath.Dir(path), newName))
}

// Remove 删除文件或目录(递归)。
func RemoveWithError(path string) error { return os.RemoveAll(path) }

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

// GetName 取路径的文件名部分(含扩展名)。
func GetName(path string) string { return filepath.Base(path) }

// GetNameWithoutExtension 取文件名并去掉扩展名。
func GetNameWithoutExtension(path string) string {
	b := filepath.Base(path)
	return strings.TrimSuffix(b, filepath.Ext(b))
}

// GetExtension 取扩展名(不含点,如 "png");无扩展名返回空串。
func GetExtension(path string) string { return strings.TrimPrefix(filepath.Ext(path), ".") }

// GetMd5 文件 MD5(hex)。
func GetMd5WithError(path string) (string, error) {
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
func ListDirEntries(path string) ([]Entry, error) {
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

func Append(path, text string) {
	AppendWithError(path, text)
}

func Copy(from, to string) bool {
	return CopyWithError(from, to) == nil
}

func EnsureDir(path string) bool {
	return EnsureDirWithError(path) == nil
}

func GetMd5(path string) string {
	result, _ := GetMd5WithError(path)
	return result
}

func ListDir(path string) []string {
	entries, err := ListDirEntries(path)
	if err != nil {
		return nil
	}
	paths := make([]string, len(entries))
	for i, entry := range entries {
		paths[i] = filepath.Join(path, entry.Name)
	}
	return paths
}

func Move(from, to string) bool {
	return MoveWithError(from, to) == nil
}

func Read(path string) string {
	result, _ := ReadWithError(path)
	return result
}

func ReadBytes(path string) []byte {
	result, _ := ReadBytesWithError(path)
	return result
}

func Remove(path string) bool {
	return RemoveWithError(path) == nil
}

func Rename(path, newName string) bool {
	return RenameWithError(path, newName) == nil
}

func Write(path, text string) {
	WriteWithError(path, text)
}

func WriteBytes(path string, data []byte) {
	WriteBytesWithError(path, data)
}
