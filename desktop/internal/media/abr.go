// Package media implements an AIMD (Additive Increase / Multiplicative Decrease) adaptive bitrate
// controller inspired by WebRTC GCC for H.264 big-screen control streams.
// 本文件实现借鉴 WebRTC GCC 的 AIMD 动态码率控制器（ABR），用于大屏 H.264 控屏流在弱网下自动降码率保流畅、稳定后平滑回升画质。
package media

import (
	"sync"
	"time"
)

// Upstream binary control message opcodes sent by the browser over /ws/video/{id}.
// 浏览器通过 /ws/video/{id} 上行回传的二进制控制指令码：
const (
	// CtrlReqKeyframe (1+ bytes): [0]=0x01 -> request immediate IDR keyframe (PLI).
	// CtrlReqKeyframe：请求手机端立即补发 IDR 关键帧（PLI），用于抗抖动秒恢复。
	CtrlReqKeyframe byte = 0x01
	// CtrlABRTelemetry (8 bytes): [0]=0x02 [1..2]=droppedU16 [3]=queueDepth [4]=fps [5..6]=rttMsU16 [7]=reserved
	// CtrlABRTelemetry：每秒上报一次解码端拥塞遥测，驱动 AIMD 动态码率调节。
	CtrlABRTelemetry byte = 0x02
)

const (
	abrMinBitrate   = 350_000
	abrDownFactor   = 0.65
	abrUpFactor     = 1.15
	abrCooldown     = 15 * time.Second
	abrStableNeeded = 10 // 10 consecutive clean seconds before probing upward / 连续 10 秒无拥塞才缓慢回升
)

// ABRController tracks per-stream congestion telemetry and computes target H.264 bitrates.
// ABRController 跟踪单条大屏视频流的拥塞遥测，按 AIMD 策略计算目标 H.264 码率。
type ABRController struct {
	mu           sync.Mutex
	maxBitrate   int
	curBitrate   int
	stableTicks  int
	lastAdjustAt time.Time
}

// NewABRController creates an ABR controller bounded by maxBitrate.
// NewABRController 创建以 maxBitrate 为上限的动态码率控制器。
func NewABRController(maxBitrate int) *ABRController {
	if maxBitrate < abrMinBitrate {
		maxBitrate = 1_500_000
	}
	return &ABRController{
		maxBitrate: maxBitrate,
		curBitrate: maxBitrate,
	}
}

// OnTelemetry processes a 1-second client telemetry tick and returns (newBitrate, shouldApply).
// OnTelemetry 处理 1 秒周期的客户端遥测，返回 (建议新码率, 是否需要下发调整)。
func (a *ABRController) OnTelemetry(now time.Time, dropped uint16, queueDepth uint8, fps uint8, rttMs uint16) (int, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Only trigger encoder bitrate step-down on sustained severe congestion (avoids MediaCodec restart thrashing).
	// 仅在持续明显拥塞时才触发码率下调，避免轻微抖动反复重启手机 MediaCodec 编码器引起卡顿。
	congested := dropped >= 8 || queueDepth >= 3 || rttMs >= 400
	if congested {
		a.stableTicks = 0
		if !a.lastAdjustAt.IsZero() && now.Sub(a.lastAdjustAt) < abrCooldown {
			return a.curBitrate, false
		}
		next := int(float64(a.curBitrate) * abrDownFactor)
		if next < abrMinBitrate {
			next = abrMinBitrate
		}
		if next == a.curBitrate {
			return a.curBitrate, false
		}
		a.curBitrate = next
		a.lastAdjustAt = now
		return next, true
	}

	// Healthy link: accumulate clean ticks and probe upward slowly toward maxBitrate.
	// 链路健康：累计稳定周期后缓慢爬升恢复画质，避免码率剧烈震荡。
	if fps > 0 && a.curBitrate < a.maxBitrate {
		a.stableTicks++
		if a.stableTicks >= abrStableNeeded && (a.lastAdjustAt.IsZero() || now.Sub(a.lastAdjustAt) >= abrCooldown) {
			next := int(float64(a.curBitrate) * abrUpFactor)
			if next > a.maxBitrate {
				next = a.maxBitrate
			}
			if next != a.curBitrate {
				a.curBitrate = next
				a.lastAdjustAt = now
				a.stableTicks = 0
				return next, true
			}
		}
	}
	return a.curBitrate, false
}

// CurrentBitrate returns the currently active target bitrate.
// CurrentBitrate 返回当前生效的目标码率。
func (a *ABRController) CurrentBitrate() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.curBitrate
}
