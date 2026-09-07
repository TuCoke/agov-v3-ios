// Package driver 定义 iOS 被控端三种后端(wda / coredevice / trollstore)共用的统一接口。
//
// 设计目标:上层(hub / MCP / flow / brain)只认这个 Driver 接口,
// 底下用哪条腿(要证书的 WDA / 免证书的 CoreDevice / 免证书的 TrollStore)无感。
// 三个后端都在各自子包里实现同一个 Driver。
package driver

import (
	"context"
	"errors"
	"time"
)

// ErrNotSupported 表示某后端不支持该能力(例如 CoreDevice / TrollStore 没有控件树)。
var ErrNotSupported = errors.New("agentios: capability not supported by this backend")

// ErrNotImplemented 表示该能力已在协议上规划、但当前后端尚未落地(需真机联调)。
var ErrNotImplemented = errors.New("agentios: capability not implemented yet")

// Button 是设备硬件/系统按键名。
type Button string

const (
	ButtonHome       Button = "home"
	ButtonVolumeUp   Button = "volumeup"
	ButtonVolumeDown Button = "volumedown"
	ButtonLock       Button = "lock"
	ButtonPower      Button = "power"
)

// Rect 是控件在屏幕上的矩形(单位:像素)。
type Rect struct {
	X, Y, W, H int
}

// Node 是归一化后的控件树节点。三种后端里只有 WDA 天然给控件树;
// CoreDevice / TrollStore 走视觉,DumpTree 返回 ErrNotSupported。
type Node struct {
	Type     string  `json:"type"`               // 控件类型(如 Button / TextField)
	Name     string  `json:"name,omitempty"`     // 标识符(accessibilityIdentifier),对应安卓 resource-id
	Label    string  `json:"label,omitempty"`    // 可读标签,对应安卓 text
	Value    string  `json:"value,omitempty"`    // 值(输入框内容等)
	Rect     Rect    `json:"rect"`               // 屏幕矩形,对应安卓 bounds
	Enabled  bool    `json:"enabled"`            //
	Visible  bool    `json:"visible"`            //
	Children []*Node `json:"children,omitempty"` //
}

// DeviceInfo 是选后端要用的最少设备信息。
type DeviceInfo struct {
	UDID     string // 设备唯一标识
	IOSMajor int    // iOS 主版本号(决定走哪个后端)
	IOSFull  string // 完整版本号,如 "16.6.1"
	Name     string // 设备名
	Width    int    // 逻辑屏宽(点)
	Height   int    // 逻辑屏高(点)
}

// Screenshot 是一帧截图。
type Screenshot struct {
	Data []byte // 图片字节
	MIME string // "image/png" 或 "image/jpeg"
}

// Driver 是三种 iOS 后端的统一控制面。所有坐标单位为设备逻辑点(与截图像素的缩放由各后端内部处理)。
type Driver interface {
	// Name 返回后端名:"wda" / "coredevice" / "trollstore"。
	Name() string

	// Tap 在 (x,y) 点一下。
	Tap(ctx context.Context, x, y int) error
	// Swipe 从 (x1,y1) 滑到 (x2,y2),dur 为总时长。
	Swipe(ctx context.Context, x1, y1, x2, y2 int, dur time.Duration) error
	// LongPress 在 (x,y) 长按 dur。
	LongPress(ctx context.Context, x, y int, dur time.Duration) error
	// InputText 向当前焦点输入文字。
	InputText(ctx context.Context, text string) error
	// PressButton 按下系统/硬件键。
	PressButton(ctx context.Context, b Button) error
	// LaunchApp 按 bundleId 启动 App。
	LaunchApp(ctx context.Context, bundleID string) error

	// Screenshot 抓一帧当前画面(喂视觉/模型用,永远是干净单帧)。
	Screenshot(ctx context.Context) (Screenshot, error)
	// DumpTree 取控件树;不支持的后端返回 ErrNotSupported。
	DumpTree(ctx context.Context) (*Node, error)

	// Info 返回设备信息。
	Info(ctx context.Context) (DeviceInfo, error)
	// Close 释放会话/连接。
	Close() error
}
