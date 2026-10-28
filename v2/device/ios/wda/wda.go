// Package wda 是【要证书·正式】后端:通过 WebDriverAgent(设备上一个签名的 XCUITest app)
// 的 HTTP 接口(默认 :8100)控制 iPhone。
//
// 我们不引入任何第三方库,自己用标准库 net/http 说 WebDriver 协议(参考 go-ios 的 cmd_ui.go
// 与 WDA 源码的路由,协议自己实现)。本包只负责"对已经跑起来并已转发到本机的 WDA 发请求";
// 如何免 Xcode 拉起 WDA + 端口转发,由 transport 层(usbmux,后续自研)负责,或先用外部手段拉起。
//
// 证书:要(免费 Apple ID 7 天 / 付费 $99 一年)。iOS:全版本。屏幕会显示 "Automation Running"。
package wda

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"autogov1/v2/device/ios/driver"
)

// 编译期断言:*Driver 必须实现 driver.Driver。
var _ driver.Driver = (*Driver)(nil)

// Driver 是 WDA 后端。
type Driver struct {
	base string            // WDA 基址,如 http://127.0.0.1:8100
	hc   *http.Client      //
	mu   sync.Mutex        // 保护 sid
	sid  string            // WebDriver session id(懒创建)
	info driver.DeviceInfo // 设备信息(构造时给)
}

// New 创建 WDA 后端。baseURL 是已转发到本机的 WDA 地址。
func New(baseURL string, info driver.DeviceInfo) *Driver {
	return &Driver{
		base: strings.TrimRight(baseURL, "/"),
		hc:   &http.Client{Timeout: 30 * time.Second},
		info: info,
	}
}

func (d *Driver) Name() string { return "wda" }

// envelope 是 WDA 统一响应外壳:{"sessionId":..,"value":..}。
type envelope struct {
	SessionID string          `json:"sessionId"`
	Value     json.RawMessage `json:"value"`
}

// do 发一个请求;path 以 / 开头;body 为 nil 表示无请求体;out 非 nil 时把 value 解进去。
func (d *Driver) do(ctx context.Context, method, path string, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, d.base+path, rdr)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := d.hc.Do(req)
	if err != nil {
		return fmt.Errorf("wda %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("wda %s %s: http %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out == nil {
		return nil
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		// 有些端点直接返回裸 JSON,尝试直接解。
		return json.Unmarshal(raw, out)
	}
	if len(env.Value) == 0 {
		return nil
	}
	return json.Unmarshal(env.Value, out)
}

// ensureSession 懒创建 WebDriver session。
func (d *Driver) ensureSession(ctx context.Context) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sid != "" {
		return d.sid, nil
	}
	reqBody := map[string]any{
		"capabilities":        map[string]any{"alwaysMatch": map[string]any{}},
		"desiredCapabilities": map[string]any{},
	}
	b, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.base+"/session", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("wda create session: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("wda create session: http %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	// sessionId 可能在顶层,也可能在 value 里,两处都兜。
	var full struct {
		SessionID string `json:"sessionId"`
		Value     struct {
			SessionID string `json:"sessionId"`
		} `json:"value"`
	}
	_ = json.Unmarshal(raw, &full)
	sid := full.SessionID
	if sid == "" {
		sid = full.Value.SessionID
	}
	if sid == "" {
		return "", fmt.Errorf("wda: session created but no sessionId found in %s", strings.TrimSpace(string(raw)))
	}
	d.sid = sid
	return d.sid, nil
}

// sess 拼 /session/{id}/... 路径。
func (d *Driver) sess(sid, suffix string) string {
	return "/session/" + sid + suffix
}

func (d *Driver) Tap(ctx context.Context, x, y int) error {
	sid, err := d.ensureSession(ctx)
	if err != nil {
		return err
	}
	return d.do(ctx, http.MethodPost, d.sess(sid, "/wda/tap/0"), map[string]any{"x": x, "y": y}, nil)
}

func (d *Driver) Swipe(ctx context.Context, x1, y1, x2, y2 int, dur time.Duration) error {
	sid, err := d.ensureSession(ctx)
	if err != nil {
		return err
	}
	body := map[string]any{
		"fromX": x1, "fromY": y1, "toX": x2, "toY": y2,
		"duration": dur.Seconds(),
	}
	return d.do(ctx, http.MethodPost, d.sess(sid, "/wda/dragfromtoforduration"), body, nil)
}

func (d *Driver) LongPress(ctx context.Context, x, y int, dur time.Duration) error {
	sid, err := d.ensureSession(ctx)
	if err != nil {
		return err
	}
	body := map[string]any{"x": x, "y": y, "duration": dur.Seconds()}
	return d.do(ctx, http.MethodPost, d.sess(sid, "/wda/touchAndHold"), body, nil)
}

func (d *Driver) InputText(ctx context.Context, text string) error {
	sid, err := d.ensureSession(ctx)
	if err != nil {
		return err
	}
	// WDA /wda/keys 收 value 数组;整串作为一个元素发。
	return d.do(ctx, http.MethodPost, d.sess(sid, "/wda/keys"), map[string]any{"value": []string{text}}, nil)
}

func (d *Driver) PressButton(ctx context.Context, b driver.Button) error {
	sid, err := d.ensureSession(ctx)
	if err != nil {
		return err
	}
	switch b {
	case driver.ButtonHome:
		return d.do(ctx, http.MethodPost, d.sess(sid, "/wda/homescreen"), nil, nil)
	case driver.ButtonLock, driver.ButtonPower:
		return d.do(ctx, http.MethodPost, d.sess(sid, "/wda/lock"), nil, nil)
	case driver.ButtonVolumeUp, driver.ButtonVolumeDown:
		return d.do(ctx, http.MethodPost, d.sess(sid, "/wda/pressButton"), map[string]any{"name": string(b)}, nil)
	default:
		return fmt.Errorf("wda: unknown button %q", b)
	}
}

func (d *Driver) LaunchApp(ctx context.Context, bundleID string) error {
	sid, err := d.ensureSession(ctx)
	if err != nil {
		return err
	}
	return d.do(ctx, http.MethodPost, d.sess(sid, "/wda/apps/launch"), map[string]any{"bundleId": bundleID}, nil)
}

func (d *Driver) Screenshot(ctx context.Context) (driver.Screenshot, error) {
	// /screenshot 无需 session,返回 {"value":"<base64 png>"}。
	var b64 string
	if err := d.do(ctx, http.MethodGet, "/screenshot", nil, &b64); err != nil {
		return driver.Screenshot{}, err
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return driver.Screenshot{}, fmt.Errorf("wda: decode screenshot: %w", err)
	}
	return driver.Screenshot{Data: data, MIME: "image/png"}, nil
}

// wdaNode 是 WDA /source?format=json 的原始节点形状。
type wdaNode struct {
	Type          string                            `json:"type"`
	RawIdentifier string                            `json:"rawIdentifier"`
	Name          string                            `json:"name"`
	Label         string                            `json:"label"`
	Value         string                            `json:"value"`
	Rect          struct{ X, Y, Width, Height int } `json:"rect"`
	IsEnabled     any                               `json:"isEnabled"` // WDA 有时给 "true"/true,用 any 兜
	IsVisible     any                               `json:"isVisible"`
	Children      []wdaNode                         `json:"children"`
}

func truthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1"
	case float64:
		return t != 0
	}
	return false
}

// normalize 把 WDA 节点归一化成 driver.Node(对齐安卓 uiacc 形状:name↔id、label↔text、rect↔bounds)。
func normalize(n wdaNode) *driver.Node {
	name := n.Name
	if name == "" {
		name = n.RawIdentifier
	}
	out := &driver.Node{
		Type:    n.Type,
		Name:    name,
		Label:   n.Label,
		Value:   n.Value,
		Rect:    driver.Rect{X: n.Rect.X, Y: n.Rect.Y, W: n.Rect.Width, H: n.Rect.Height},
		Enabled: truthy(n.IsEnabled),
		Visible: truthy(n.IsVisible),
	}
	for i := range n.Children {
		out.Children = append(out.Children, normalize(n.Children[i]))
	}
	return out
}

func (d *Driver) DumpTree(ctx context.Context) (*driver.Node, error) {
	sid, err := d.ensureSession(ctx)
	if err != nil {
		return nil, err
	}
	var root wdaNode
	if err := d.do(ctx, http.MethodGet, d.sess(sid, "/source?format=json"), nil, &root); err != nil {
		return nil, err
	}
	return normalize(root), nil
}

func (d *Driver) Info(ctx context.Context) (driver.DeviceInfo, error) {
	// 屏幕尺寸从 window/size 补(若拿得到)。
	sid, err := d.ensureSession(ctx)
	if err != nil {
		return d.info, nil // 拿不到 session 也返回已知信息,不阻断
	}
	var sz struct{ Width, Height int }
	if err := d.do(ctx, http.MethodGet, d.sess(sid, "/window/size"), nil, &sz); err == nil && sz.Width > 0 {
		d.info.Width, d.info.Height = sz.Width, sz.Height
	}
	return d.info, nil
}

func (d *Driver) Close() error {
	d.mu.Lock()
	sid := d.sid
	d.sid = ""
	d.mu.Unlock()
	if sid == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return d.do(ctx, http.MethodDelete, "/session/"+sid, nil, nil)
}
