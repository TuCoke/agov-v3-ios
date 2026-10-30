// Package files 文件系统操作(对标 AutoGo files 包)。agent 以 shell/root 跑,有 fs 权限;纯 Go(os/io),无 cgo。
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

// IsFile 是否存在且为普通文件。
func IsFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

// IsDir 是否存在且为目录。
func IsDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

// EnsureDir 确保目录存在(含多级父目录)。
func EnsureDir(path string) error { return os.MkdirAll(path, 0755) }

// Read 读文本。
func Read(path string) (string, error) {
	b, err := os.ReadFile(path)
	return string(b), err
}

// ReadBytes 读原始字节。
func ReadBytes(path string) ([]byte, error) { return os.ReadFile(path) }

// Write 覆盖写文本(自动建父目录)。
func Write(path, text string) error {
	if d := filepath.Dir(path); d != "" {
		_ = os.MkdirAll(d, 0755)
	}
	return os.WriteFile(path, []byte(text), 0644)
}

// WriteBytes 覆盖写字节(自动建父目录)。
func WriteBytes(path string, data []byte) error {
	if d := filepath.Dir(path); d != "" {
		_ = os.MkdirAll(d, 0755)
	}
	return os.WriteFile(path, data, 0644)
}

// Append 追加文本(文件不存在则建)。
func Append(path, text string) error {
	if d := filepath.Dir(path); d != "" {
		_ = os.MkdirAll(d, 0755)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(text)
	return err
}

// Copy 复制文件(覆盖目标;自动建目标父目录)。
func Copy(from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	if d := filepath.Dir(to); d != "" {
		_ = os.MkdirAll(d, 0755)
	}
	dst, err := os.Create(to)
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}

// Move 移动/重命名(跨设备时退化为 复制+删源)。
func Move(from, to string) error {
	if d := filepath.Dir(to); d != "" {
		_ = os.MkdirAll(d, 0755)
	}
	if err := os.Rename(from, to); err == nil {
		return nil
	}
	// 跨挂载点 rename 失败:复制后删源
	if err := Copy(from, to); err != nil {
		return err
	}
	return os.Remove(from)
}

// Rename 同目录改名。
func Rename(path, newName string) error {
	return os.Rename(path, filepath.Join(filepath.Dir(path), newName))
}

// Remove 删文件/空目录;目录非空用 RemoveAll。
func Remove(path string) error { return os.RemoveAll(path) }

// ClearDir 清空目录里的【文件】,保留目录本身、不递归、不碰子目录,返回删除数量。
//
// 为什么不是 RemoveAll 再 MkdirAll:目录被删掉重建后,媒体库里那个相册
// (bucket)会跟着消失,相册下拉里就没有这一项了 —— 后面「切到 flowImage」
// 直接失败。保留目录、只清文件,相册项就还在。
//
// 为什么必须有这个能力:图片是按【位置】勾选的,目录里混着上次剩下的图,
// 位置就全错。真机上因此发出过一张陌生的截图。
func ClearDir(path string) (int, error) {
	if !IsDir(path) {
		// 目录不存在就建一个:调用方的意图是"确保这里干净",
		// 报错反而要让上层再判一次"是不是因为不存在"。
		return 0, EnsureDir(path)
	}
	ents, err := os.ReadDir(path)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		if err := os.Remove(filepath.Join(path, e.Name())); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// GetName 文件名(含扩展名)。
func GetName(path string) string { return filepath.Base(path) }

// GetNameWithoutExtension 文件名(不含扩展名)。
func GetNameWithoutExtension(path string) string {
	b := filepath.Base(path)
	return strings.TrimSuffix(b, filepath.Ext(b))
}

// GetExtension 扩展名(不含点,小写)。
func GetExtension(path string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
}

// GetMd5 文件内容 MD5(十六进制小写)。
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

// Entry 目录项。
type Entry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
}

// ListDir 列目录(仅一级)。
func ListDir(path string) ([]Entry, error) {
	des, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(des))
	for _, de := range des {
		e := Entry{Name: de.Name(), IsDir: de.IsDir()}
		if fi, err := de.Info(); err == nil {
			e.Size = fi.Size()
		}
		out = append(out, e)
	}
	return out, nil
}
