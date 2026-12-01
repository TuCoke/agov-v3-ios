// Package https 网络请求(纯 Go 标准库)。timeoutSec<=0 取默认 30 秒。
//
// 能力总览:Get / Post 基本请求、PostMultipart 表单上传文件、Download 下载到设备文件。
// 均返回状态码,便于判成败。
package https

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"time"
)

func client(timeoutSec int) *http.Client {
	if timeoutSec <= 0 {
		timeoutSec = 30
	}
	return &http.Client{Timeout: time.Duration(timeoutSec) * time.Second}
}

// Get 发 GET,返回 (状态码, 响应体, 错误)。
func GetWithError(url string, timeoutSec int) (int, []byte, error) {
	resp, err := client(timeoutSec).Get(url)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, b, err
}

// Post 发 POST(自定义 body 与头),headers 可空。
func PostWithError(url string, data []byte, headers map[string]string, timeoutSec int) (int, []byte, error) {
	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	if err != nil {
		return 0, nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client(timeoutSec).Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, b, err
}

// PostMultipart 以 multipart/form-data 上传一个文件(字段名 file)。
func PostMultipartWithError(url, fileName string, fileData []byte, timeoutSec int) (int, []byte, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", fileName)
	if err != nil {
		return 0, nil, err
	}
	if _, err := fw.Write(fileData); err != nil {
		return 0, nil, err
	}
	w.Close()
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := client(timeoutSec).Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, b, err
}

// Download 下载到设备路径,返回 (状态码, 字节数, 错误)。
func Download(url, path string, timeoutSec int) (int, int64, error) {
	resp, err := client(timeoutSec).Get(url)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()
	f, err := os.Create(path)
	if err != nil {
		return resp.StatusCode, 0, err
	}
	defer f.Close()
	n, err := io.Copy(f, resp.Body)
	return resp.StatusCode, n, err
}

func Get(url string, timeoutSec int) (int, []byte) {
	code, data, _ := GetWithError(url, timeoutSec)
	return code, data
}

func Post(url string, data []byte, headers map[string]string, timeoutSec int) (int, []byte) {
	code, data, _ := PostWithError(url, data, headers, timeoutSec)
	return code, data
}

func PostMultipart(url, fileName string, fileData []byte, timeoutSec int) (int, []byte) {
	code, data, _ := PostMultipartWithError(url, fileName, fileData, timeoutSec)
	return code, data
}
