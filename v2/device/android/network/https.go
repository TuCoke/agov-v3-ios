// Package https 设备端 HTTP 客户端(对标 AutoGo https 包)。纯 Go net/http,无 cgo。
// 用途:脚本/自动化在设备侧直接拉取或上报(与服务端 HTTP 无关)。
package https

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func client(timeoutSec int) *http.Client {
	if timeoutSec <= 0 {
		timeoutSec = 15
	}
	return &http.Client{Timeout: time.Duration(timeoutSec) * time.Second}
}

// Get 发 GET,返回 (状态码, 响应体, 错误)。
func Get(url string, timeoutSec int) (int, []byte, error) {
	resp, err := client(timeoutSec).Get(url)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, body, err
}

// Download GET 并【流式】写入文件,返回 (状态码, 写入字节数, 错误)。
//
// 为什么单独一个函数而不是 Get + 落盘:
//   - 二进制不能走 Get —— 调用方会把 []byte 转成 string 经 JSON 回传,UTF-8 编码会把数据毁掉;
//   - 流式写盘不把整个响应读进内存,图片/视频动辄几十 MB,全读进来顶高 RSS,
//     非 root 的 agent 本来就容易被系统低内存杀手盯上。
func Download(url, path string, timeoutSec int) (int, int64, error) {
	resp, err := client(timeoutSec).Get(url)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if dir := filepath.Dir(path); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
	}
	f, err := os.Create(path)
	if err != nil {
		return resp.StatusCode, 0, err
	}
	defer f.Close()
	n, err := io.Copy(f, resp.Body)
	return resp.StatusCode, n, err
}

// Post 发 POST(自定义 body + 头),返回 (状态码, 响应体, 错误)。headers 可空。
func Post(url string, data []byte, headers map[string]string, timeoutSec int) (int, []byte, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return 0, nil, err
	}
	if _, ok := headers["Content-Type"]; !ok {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client(timeoutSec).Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, body, err
}

// PostMultipart 以 multipart/form-data 上传单个文件(字段名 "file"),返回 (状态码, 响应体, 错误)。
func PostMultipart(url, fileName string, fileData []byte, timeoutSec int) (int, []byte, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", fileName)
	if err != nil {
		return 0, nil, err
	}
	if _, err := fw.Write(fileData); err != nil {
		return 0, nil, err
	}
	_ = w.Close()
	req, err := http.NewRequest(http.MethodPost, url, &buf)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := client(timeoutSec).Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, body, err
}
