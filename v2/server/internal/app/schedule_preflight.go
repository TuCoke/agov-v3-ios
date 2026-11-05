package app

// 定时任务的前置动作：把手机唤醒并解锁。
//
// 【为什么必须默认做】
// 定时任务几乎都在"人不在"的时候触发：凌晨、上班时间、设备息屏放着。
// 这时屏幕是灭的、或者停在锁屏 —— 不管是脚本点坐标，还是模型看图决策，
// 看到的都是黑屏。实测就是两种结果：
//   · 脚本：点了个寂寞，还判成功（因为命令本身执行成功了）
//   · 模型：直接判定"敏感屏幕"拒绝操作，报"需要人工接管"
// 两者的共同点是【任务失败，而用户不知道为什么】。
//
// 【为什么用一段 shell 而不是 device.info】
// 设备能力的声明因内核版本而异：实测这台机器没有 `info`（报"设备未声明命令能力: info"），
// 而 `shell` 是稳定的。与其依赖一串可能缺席的查询命令，不如把"判断+点亮+解锁"
// 写成一段脚本一次下发：原子、幂等、失败也只影响这一步。
//
// 【边界】
// 这是 best-effort：设备不在线、命令超时、有密码解不开，都只写日志、不阻断任务。
// 有锁屏密码的设备本来就该在结果里体现"环境不具备"，而不是让调度器替它决定失败。

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"autogov1/v2/core/operation"
	"autogov1/v2/protocol"
)

// preflightScript 点亮 + 解锁。
//
//   - POWER(26) 是开关，会把亮着的屏幕关掉，所以【只在确认熄屏时】才按；
//   - WAKEUP(224) 只会点亮，按在亮屏上无副作用，作为兜底；
//   - 只在 keyguard 仍在时上滑，避免在桌面上凭空滑一下把抽屉拉出来。
const preflightScript = `state=$(dumpsys power 2>/dev/null | grep -m1 'Display Power: state=')
case "$state" in
  *OFF*) input keyevent 26; sleep 1 ;;
esac
input keyevent 224
sleep 1
if dumpsys window 2>/dev/null | grep -qiE 'keyguardShowing=true|mDreamingLockscreen=true|mShowingLockscreen=true'; then
  input swipe 540 2100 540 600 260
  sleep 1
  dumpsys window 2>/dev/null | grep -qiE 'keyguardShowing=true|mDreamingLockscreen=true|mShowingLockscreen=true' && echo "still-locked" || echo "unlocked"
else
  echo "already-unlocked"
fi
`

// schedulePreflight 在真正执行任务之前，把设备唤醒并解锁。
// ctx 必须已经持有该设备的控制权（调用方自己 acquire）。
func schedulePreflight(ctx context.Context, device string) {
	reply, err := h.QueryContext(ctx, device, &protocol.Cmd{Cmd: "shell", Text: preflightScript, Value: 30}, 45*time.Second)
	if err != nil {
		log.Printf("[定时] %s 前置：唤醒/解锁命令失败（%v），任务照常执行", device, err)
		return
	}
	result := string(reply.Data)
	switch {
	case strings.Contains(result, "still-locked"):
		log.Printf("[定时] %s 前置：点亮了，但屏幕仍有锁（可能有密码/图案），任务照常执行", device)
	case strings.Contains(result, "unlocked"), strings.Contains(result, "already-unlocked"):
		log.Printf("[定时] %s 前置：已唤醒并解锁", device)
	default:
		log.Printf("[定时] %s 前置：已下发唤醒/解锁（设备未回报状态）", device)
	}
}

// scheduleTargetDevice 取这条任务要操作的设备。
//
// 设备类能力把 device id 放在 target 里；function 类（ai.task / workflow.dispatch）
// 把设备放在 input 里（device / deviceIds），target 只是能力名。
// 前置动作必须都能识别，否则"AI 任务"会被漏掉 —— 而它恰恰最怕黑屏。
func scheduleTargetDevice(request operation.Request) string {
	if request.Target.Kind == "device" {
		return request.Target.ID
	}
	var payload struct {
		Device    string   `json:"device"`
		DeviceIDs []string `json:"deviceIds"`
	}
	if len(request.Input) > 0 && json.Unmarshal(request.Input, &payload) == nil {
		if payload.Device != "" {
			return payload.Device
		}
		if len(payload.DeviceIDs) == 1 {
			return payload.DeviceIDs[0]
		}
	}
	return ""
}
