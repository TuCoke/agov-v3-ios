package main

import (
	"archive/zip"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// unpackEmbeddedSDK 解密并展开内嵌的真身 SDK 到临时目录，返回目录与清理函数。
// 没有内嵌（普通 go build）时返回空串。
func unpackEmbeddedSDK() (string, func(), error) {
	cleanStaleSDKTemps()
	if len(sdkPayload) == 0 {
		return "", func() {}, nil
	}
	plain, err := decryptPayload(sdkPayload, sdkKey)
	if err != nil {
		return "", func() {}, err
	}
	dir, err := os.MkdirTemp("", "agov-sdk-")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	if err := unzipTo(plain, dir); err != nil {
		cleanup()
		return "", func() {}, err
	}
	return dir, cleanup, nil
}

// decryptPayload 解开 nonce || AES-256-GCM 密文。
func decryptPayload(payload, key []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("内嵌密钥无效")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(payload) < gcm.NonceSize() {
		return nil, fmt.Errorf("内嵌 SDK 载荷损坏")
	}
	nonce, ciphertext := payload[:gcm.NonceSize()], payload[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("内嵌 SDK 解密失败: %w", err)
	}
	return plain, nil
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

// cleanStaleSDKTemps 清掉上次异常退出留下的解包目录（超过 1 小时的 agov-sdk-*）。
// 正常流程编完就删；这里只兜底崩溃/断电的残留，避免源码留在 %TEMP%。
func cleanStaleSDKTemps() {
	dir := os.TempDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "agov-sdk-") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if time.Since(info.ModTime()) > time.Hour {
			_ = os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}
