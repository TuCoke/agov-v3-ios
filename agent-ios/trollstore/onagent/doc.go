// Package onagent 是 TrollStore 后端的【设备侧】原语,运行在 iPhone 上(由 TrollStore 永久签名)。
//
// 它提供三个平台无关签名的原语,真实现只在 iOS + cgo 交叉编译时生效(primitives_ios.go),
// 其它平台是桩(primitives_stub.go,返回 ErrNotOnDevice),以保证整个仓库在 Windows/Linux 上也能 go build。
//
// 设备侧 agent 的 HTTP 服务(把 /tap /swipe /screenshot 等接到这些原语上)是另一个 iOS-only 的 main,
// 与 host 侧 trollstore.Driver 的 HTTP 约定对齐。原语实现参考 AutoGo/Ailin 的 iOS 真身
// (cgo→IOKit:IOHIDEventCreateDigitizerFingerEvent 点击、CARenderServer+IOSurface 截图、
// FBSSystemService/SpringBoard 起 App),由我们自研,不依赖第三方。
package onagent

import "errors"

// 触摸阶段。
const (
	PhaseDown = 0 // 手指按下
	PhaseMove = 1 // 移动(保持接触)
	PhaseUp   = 2 // 抬起
)

// ErrNotOnDevice 表示在非 iOS(或未开 cgo)构建里调用了设备侧原语。
var ErrNotOnDevice = errors.New("onagent: iOS primitives only run on a TrollStore-signed ios/cgo build")
