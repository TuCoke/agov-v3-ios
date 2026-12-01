// Command sdkpack 把真身 SDK 打包成加密载荷，供 agov.exe 内嵌。
//
// 用法：
//
//	go run ./cmd/sdkpack -src sdk/script -out cmd/agov/assets/sdk.bin -key cmd/agov/sdkkey_gen.go
//
// 输出：
//   - sdk.bin：nonce(12) || AES-256-GCM(zip(src))
//   - sdkkey_gen.go：//go:build embedded 的 32 字节密钥变量
package main

import (
	"archive/zip"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	src := flag.String("src", "", "真身 SDK 目录")
	out := flag.String("out", "", "输出载荷文件")
	keyFile := flag.String("key", "", "输出密钥 Go 文件")
	stub := flag.String("stub", "", "生成的 SDK 补全桩目录")
	stubOut := flag.String("stub-out", "", "补全桩加密载荷")
	flag.Parse()
	if (*stub == "") != (*stubOut == "") {
		fail("-stub 与 -stub-out 必须一起指定")
	}
	if *src == "" || *out == "" || *keyFile == "" {
		fmt.Fprintln(os.Stderr, "需要 -src -out -key")
		os.Exit(2)
	}

	packed := zipDirectory(*src)
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		fail("生成密钥失败: %v", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		fail("AES 初始化失败: %v", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		fail("GCM 初始化失败: %v", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		fail("生成 nonce 失败: %v", err)
	}
	payload := gcm.Seal(nonce, nonce, packed, nil)
	if *stub != "" {
		if err := os.MkdirAll(filepath.Dir(*stubOut), 0o755); err != nil {
			fail("建目录失败: %v", err)
		}
		if _, err := rand.Read(nonce); err != nil {
			fail("生成补全桩 nonce 失败: %v", err)
		}
		if err := os.WriteFile(*stubOut, gcm.Seal(nonce, nonce, zipDirectory(*stub), nil), 0o644); err != nil {
			fail("写补全桩载荷失败: %v", err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fail("建目录失败: %v", err)
	}
	if err := os.WriteFile(*out, payload, 0o644); err != nil {
		fail("写载荷失败: %v", err)
	}

	var kb strings.Builder
	kb.WriteString("//go:build embedded\n\n")
	kb.WriteString("// 由 cmd/sdkpack 生成，勿手改。\n\npackage main\n\n")
	kb.WriteString("var sdkKey = []byte{")
	for i, b := range key {
		if i > 0 {
			kb.WriteString(", ")
		}
		fmt.Fprintf(&kb, "0x%02x", b)
	}
	kb.WriteString("}\n")
	if err := os.WriteFile(*keyFile, []byte(kb.String()), 0o644); err != nil {
		fail("写密钥失败: %v", err)
	}

	fmt.Printf("载荷: %s（%d KB，zip %d KB，AES-256-GCM）\n", *out, len(payload)/1024, len(packed)/1024)
}

func zipDirectory(src string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	root := filepath.Clean(src)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if info.IsDir() {
			if rel == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		name := filepath.ToSlash(rel)
		if strings.HasPrefix(name, ".git/") {
			return nil
		}
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, f)
		f.Close()
		return err
	})
	if err != nil {
		fail("打包失败: %v", err)
	}
	if err := zw.Close(); err != nil {
		fail("压缩失败: %v", err)
	}

	return buf.Bytes()
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
