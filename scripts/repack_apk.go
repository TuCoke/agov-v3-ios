// Repackages an APK with Deflate compression for .so (valid when extractNativeLibs=true)
// while strictly storing resources.arsc uncompressed (zip.Store) for Android 11+ (R+) compliance.
// 重新打包 APK：对 .so 启用 Deflate 压缩（在 extractNativeLibs=true 下合法且大幅瘦身），
// 同时严格保持 resources.arsc 为未压缩 Store 存储，满足 Android 11+ 安装校验要求。
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "usage: repack_apk <in.apk> <out.apk>\n")
		os.Exit(2)
	}
	inPath, outPath := os.Args[1], os.Args[2]
	zr, err := zip.OpenReader(inPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open input: %v\n", err)
		os.Exit(1)
	}
	defer zr.Close()

	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create output: %v\n", err)
		os.Exit(1)
	}
	zw := zip.NewWriter(outFile)

	for _, f := range zr.File {
		upper := strings.ToUpper(f.Name)
		if strings.HasPrefix(upper, "META-INF/") && (strings.HasSuffix(upper, ".SF") ||
			strings.HasSuffix(upper, ".RSA") || strings.HasSuffix(upper, ".DSA") ||
			strings.HasSuffix(upper, ".EC") || upper == "META-INF/MANIFEST.MF") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			fmt.Fprintf(os.Stderr, "open entry %s: %v\n", f.Name, err)
			os.Exit(1)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "read entry %s: %v\n", f.Name, err)
			os.Exit(1)
		}
		hdr := &zip.FileHeader{Name: f.Name}
		if f.Name == "resources.arsc" {
			hdr.Method = zip.Store
		} else {
			hdr.Method = zip.Deflate
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "create entry %s: %v\n", f.Name, err)
			os.Exit(1)
		}
		if _, err := w.Write(data); err != nil {
			fmt.Fprintf(os.Stderr, "write entry %s: %v\n", f.Name, err)
			os.Exit(1)
		}
	}
	if err := zw.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close zip: %v\n", err)
		os.Exit(1)
	}
	if err := outFile.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close file: %v\n", err)
		os.Exit(1)
	}
}
