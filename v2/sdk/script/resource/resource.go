// Package resource 读取项目资源目录（对标 AutoGo 2.x 的 resource 包：把模板/配置/
// 模型这类"随包资源"统一入口；我们这边资源由 agov run 推到设备并设 AGOV_RES）。
package resource

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
)

// Dir 资源根目录：优先 AGOV_RES，否则当前目录下的 resources/。
func Dir() string {
	if d := os.Getenv("AGOV_RES"); d != "" {
		return d
	}
	return "resources"
}

// Path 资源相对路径转绝对路径。
func Path(name string) string { return filepath.Join(Dir(), name) }

// Exists 资源是否存在。
func Exists(name string) bool {
	st, err := os.Stat(Path(name))
	return err == nil && !st.IsDir()
}

// Image 读一个图片资源（PNG/JPEG 原始字节，可直接喂 images.FindImage）。
func Image(name string) ([]byte, error) { return os.ReadFile(Path(name)) }

// MustImage 同 Image，读不到返回 nil（便于脚本里链式调用）。
func MustImage(name string) []byte {
	b, err := Image(name)
	if err != nil {
		return nil
	}
	return b
}

// Text 读一个文本资源。
func Text(name string) (string, error) {
	b, err := os.ReadFile(Path(name))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Base64 读资源并编码成 base64（脚本里内联小图标时用）。
func Base64(name string) (string, error) {
	b, err := os.ReadFile(Path(name))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// Write 写一个资源（调试/自更新用；目录不存在则创建）。
func Write(name string, data []byte) error {
	p := Path(name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

// ErrNotFound 资源不存在。
var ErrNotFound = errors.New("resource: not found")
