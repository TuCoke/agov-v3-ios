//go:build android

//agov:shared
package motion

import "gomaton.dev/sdk/internal/displayid"

// Android KeyEvent 键码(常用子集)。
const (
	KeyHome         = 3
	KeyBack         = 4
	KeyCall         = 5
	KeyEndCall      = 6
	KeyVolumeUp     = 24
	KeyVolumeDown   = 25
	KeyPower        = 26
	KeyCamera       = 27
	KeyTab          = 61
	KeySpace        = 62
	KeyEnter        = 66
	KeyDel          = 67
	KeyMenu         = 82
	KeyNotification = 83
	KeySearch       = 84
	KeyEscape       = 111
	KeyMoveHome     = 122
	KeyMoveEnd      = 123
	KeyAppSwitch    = 187
	KeyPaste        = 279
)

// Back 返回键。
func Back(displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	KeyAction(KeyBack, displayId)
}

// Home 主页键。
func Home(displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	KeyAction(KeyHome, displayId)
}

// Recents 最近任务。
func Recents(displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	KeyAction(KeyAppSwitch, displayId)
}

// Menu 菜单键。
func Menu() { Key(KeyMenu) }

// Enter 回车。
func Enter() { Key(KeyEnter) }

// VolumeUp 音量加。
func VolumeUp(displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	KeyAction(KeyVolumeUp, displayId)
}

// VolumeDown 音量减。
func VolumeDown(displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	KeyAction(KeyVolumeDown, displayId)
}

// Power 电源键(亮/灭屏)。
func Power() { Key(KeyPower) }

// Notifications 下拉通知栏。
func Notifications() { Key(KeyNotification) }
