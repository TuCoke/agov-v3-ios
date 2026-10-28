// Package trollstore 是【不用证书】后端(旧机 iOS 14–16.6.1):把我们自研的 cgo→IOKit agent
// 用 TrollStore 永久签名装进 iPhone,agent 在设备上开一个 HTTP 服务(默认 :6100),
// 本包(跑在主机/服务器)通过 HTTP 指挥它。无横幅、系统级、永久有效。
//
// 分两层:
//   - 本文件 driver.go:host 侧,平台无关,标准库 HTTP 客户端,实现 driver.Driver。
//   - onagent/:设备侧原语(cgo→IOKit:IOHIDEvent 点击 / CARenderServer 截图 / SpringBoard 起 App),
//     仅在 iOS 交叉编译时参与构建。
//
// 设备端 agent 的 HTTP 约定(我们自研,不依赖任何第三方):
//
//	POST /tap        {x,y}
//	POST /swipe      {x1,y1,x2,y2,ms}
//	POST /longpress  {x,y,ms}
//	POST /text       {text}
//	POST /button     {name}
//	POST /launch     {bundleId}
//	GET  /screenshot → image/png 原始字节
//	GET  /info       → DeviceInfo JSON
package trollstore

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"autogov1/v2/device/ios/driver"
)

var _ driver.Driver = (*Driver)(nil)

// Driver 是 TrollStore 后端的 host 侧客户端。
type Driver struct {
	base string       // 设备上 agent 的地址,如 http://<设备IP或转发>:6100
	hc   *http.Client //
}

// New 创建后端。baseURL 指向设备上 agent(经 Wi-Fi 直连或 usbmux 转发)。
func New(baseURL string) *Driver {
	return &Driver{
		base: strings.TrimRight(baseURL, "/"),
		hc:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (d *Driver) Name() string { return "trollstore" }

// post 发一个 JSON POST;out 非 nil 时解析响应体。
func (d *Driver) post(ctx context.Context, path string, body any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.base+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.hc.Do(req)
	if err != nil {
		return fmt.Errorf("trollstore POST %s: %w", path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("trollstore POST %s: http %d: %s", path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}

func (d *Driver) Tap(ctx context.Context, x, y int) error {
	return d.post(ctx, "/tap", map[string]any{"x": x, "y": y})
}

func (d *Driver) Swipe(ctx context.Context, x1, y1, x2, y2 int, dur time.Duration) error {
	return d.post(ctx, "/swipe", map[string]any{"x1": x1, "y1": y1, "x2": x2, "y2": y2, "ms": dur.Milliseconds()})
}

func (d *Driver) LongPress(ctx context.Context, x, y int, dur time.Duration) error {
	return d.post(ctx, "/longpress", map[string]any{"x": x, "y": y, "ms": dur.Milliseconds()})
}

func (d *Driver) InputText(ctx context.Context, text string) error {
	return d.post(ctx, "/text", map[string]any{"text": text})
}

func (d *Driver) PressButton(ctx context.Context, b driver.Button) error {
	return d.post(ctx, "/button", map[string]any{"name": string(b)})
}

func (d *Driver) LaunchApp(ctx context.Context, bundleID string) error {
	return d.post(ctx, "/launch", map[string]any{"bundleId": bundleID})
}

func (d *Driver) Screenshot(ctx context.Context) (driver.Screenshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.base+"/screenshot", nil)
	if err != nil {
		return driver.Screenshot{}, err
	}
	resp, err := d.hc.Do(req)
	if err != nil {
		return driver.Screenshot{}, fmt.Errorf("trollstore screenshot: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return driver.Screenshot{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return driver.Screenshot{}, fmt.Errorf("trollstore screenshot: http %d", resp.StatusCode)
	}
	mime := resp.Header.Get("Content-Type")
	if mime == "" {
		mime = "image/png"
	}
	return driver.Screenshot{Data: data, MIME: mime}, nil
}

// DumpTree:TrollStore 后端不做控件树(走视觉)。
func (d *Driver) DumpTree(ctx context.Context) (*driver.Node, error) {
	return nil, driver.ErrNotSupported
}

func (d *Driver) Info(ctx context.Context) (driver.DeviceInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.base+"/info", nil)
	if err != nil {
		return driver.DeviceInfo{}, err
	}
	resp, err := d.hc.Do(req)
	if err != nil {
		return driver.DeviceInfo{}, fmt.Errorf("trollstore info: %w", err)
	}
	defer resp.Body.Close()
	var info driver.DeviceInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return driver.DeviceInfo{}, err
	}
	return info, nil
}

func (d *Driver) Close() error { return nil }
