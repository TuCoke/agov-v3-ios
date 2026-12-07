//go:build ios

package core

import (
	"math/rand"
	"time"
)

// iOS 不使用 Android 的手势暂停状态，直接沿用原有触控链路。
func MotionTouchDownWithPause(x, y, fingerID, displayID int) {
	MotionTouchDown(x, y, fingerID, displayID)
}

func MotionTouchUpWithPause(x, y, fingerID, displayID int) {
	MotionTouchUp(x, y, fingerID, displayID)
}

// MotionRecents 保留 iOS 原来的双 Home 操作及 10～20ms 随机间隔。
func MotionRecents() {
	MotionKeyAction(3, 0)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	time.Sleep(time.Duration(r.Intn(20-10+1)+10) * time.Millisecond)
	MotionKeyAction(3, 0)
}

// 下列 Android 专属操作在 iOS 保留接口，但不执行任何输入或系统命令。
func MotionBack(displayId int)                {}
func MotionPowerDialog()                      {}
func MotionNotifications()                    {}
func MotionQuickSettings()                    {}
func MotionCamera()                           {}
func MotionKeyActionDown(code, displayId int) {}
func MotionKeyActionUp(code, displayId int)   {}
