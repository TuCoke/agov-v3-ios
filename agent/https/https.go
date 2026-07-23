// Package https 设备端 HTTP 客户端(对标 AutoGo https 包)。纯 Go net/http,无 cgo。
// 用途:脚本/自动化在设备侧直接拉取或上报(与服务端 HTTP 无关)。
package https

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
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
