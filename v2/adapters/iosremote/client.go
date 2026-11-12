// Package iosremote 将已安装的 iOS SDK 调试接口适配到本地联调；不改变 SDK 或安卓实现。
package iosremote

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	base  *url.URL
	token string
	http  *http.Client
	unary chan struct{}
}
type Info struct {
	OS         string  `json:"os"`
	OSVersion  string  `json:"osVersion"`
	Model      string  `json:"model"`
	Name       string  `json:"name"`
	Identifier string  `json:"identifier"`
	Battery    float64 `json:"battery"`
	Display    struct {
		Width    int `json:"width"`
		Height   int `json:"height"`
		Rotation int `json:"rotation"`
	} `json:"display"`
}
type RemoteError struct {
	Status  int
	Message string
}

func (e *RemoteError) Error() string { return e.Message }
func New(endpoint, token string) (*Client, error) {
	u, e := url.Parse(endpoint)
	if e != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || token == "" {
		return nil, fmt.Errorf("iOS 地址或调试口令无效")
	}
	return &Client{base: u, token: token, unary: make(chan struct{}, 1), http: &http.Client{Timeout: 125 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return fmt.Errorf("拒绝携带调试凭据跳转") }}}, nil
}
func (c *Client) call(ctx context.Context, path string, args any, out any) error {
	// 手机调试宿主只接受一个普通请求；截图/健康检查不能和操作互相撞成 409。
	// 等待可取消，且不重试已发出的写操作，避免一次点击被执行两次。
	// /sdk/health 不经过宿主动作闸门；独立探测，避免长动作排队被误判为离线。
	if path != "/sdk/health" {
		select {
		case c.unary <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		}
		defer func() { <-c.unary }()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var body io.Reader
	if args != nil {
		b, e := json.Marshal(args)
		if e != nil {
			return e
		}
		body = bytes.NewReader(b)
	}
	u := *c.base
	u.Path = path
	method := "GET"
	if args != nil {
		method = "POST"
	}
	req, e := http.NewRequestWithContext(ctx, method, u.String(), body)
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	res, e := c.http.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, (32<<20)+1))
	if e != nil {
		return e
	}
	if len(b) > 32<<20 {
		return fmt.Errorf("iOS 回执超过上限")
	}
	var envelope struct {
		OK    bool            `json:"ok"`
		Error string          `json:"error"`
		Data  json.RawMessage `json:"data"`
	}
	if json.Unmarshal(b, &envelope) != nil {
		return fmt.Errorf("iOS 返回无效 JSON，HTTP %d", res.StatusCode)
	}
	if res.StatusCode != 200 || !envelope.OK {
		return &RemoteError{res.StatusCode, envelope.Error}
	}
	if out != nil {
		return json.Unmarshal(envelope.Data, out)
	}
	return nil
}
func (c *Client) Invoke(ctx context.Context, method string, args any, out any) error {
	return c.call(ctx, "/invoke", map[string]any{"method": method, "args": args}, out)
}
func (c *Client) Info(ctx context.Context) (Info, error) {
	var i Info
	e := c.call(ctx, "/status", nil, &i)
	if e == nil && (i.OS != "ios" || i.Identifier == "" || i.Display.Width < 1 || i.Display.Height < 1) {
		e = fmt.Errorf("远端不是有效 iOS 设备")
	}
	return i, e
}
func (c *Client) Healthy(ctx context.Context) error {
	var h struct {
		Ready bool `json:"ready"`
	}
	e := c.call(ctx, "/sdk/health", nil, &h)
	if e == nil && !h.Ready {
		return fmt.Errorf("iOS SDK 尚未健康")
	}
	return e
}
func (c *Client) Screenshot(ctx context.Context) ([]byte, error) {
	var d struct {
		Base64 string `json:"base64"`
	}
	if e := c.Invoke(ctx, "capture.screenshot", map[string]any{"jpeg": true, "maxSize": 1024, "quality": 0.75}, &d); e != nil {
		return nil, e
	}
	b, e := base64.StdEncoding.DecodeString(d.Base64)
	if e == nil && (len(b) < 3 || b[0] != 255 || b[1] != 216) {
		e = fmt.Errorf("远端截图不是 JPEG")
	}
	return b, e
}
func unknown(err error) bool {
	if e, ok := err.(*RemoteError); ok {
		return strings.Contains(e.Message, "需要核对") || strings.Contains(e.Message, "部分已提交") || strings.Contains(e.Message, "结果未知")
	}
	return true
}
