package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func syncResourceSnapshot(address, destination string) error {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil {
		return err
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "http" || u.User != nil || ip == nil || !(ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()) {
		return fmt.Errorf("请输入构建脚本显示的局域网资源地址")
	}
	digest, err := hex.DecodeString(u.Fragment)
	if err != nil || len(digest) != sha256.Size {
		return fmt.Errorf("链接缺少完整的 SHA-256 校验值")
	}
	client := http.Client{Timeout: 45 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Get(u.String())
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", response.StatusCode)
	}
	const limit = 64 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if len(data) > limit || !bytes.Equal(sum[:], digest) {
		return fmt.Errorf("资源大小或校验值不匹配")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	if len(z.File) > 10000 {
		return fmt.Errorf("资源项超过上限")
	}
	var size uint64
	for _, f := range z.File {
		if f.UncompressedSize64 > limit-size {
			return fmt.Errorf("资源展开后超过 64 MiB")
		}
		size += f.UncompressedSize64
	}
	dir := filepath.Dir(destination)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "resources-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), destination)
}
