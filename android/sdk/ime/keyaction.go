//go:build android

// 按键动作（对标 AutoGo ime.KeyAction / motion.KeyActionDown/Up）。
package ime

import (
	"strconv"

	"gomaton.dev/sdk/internal/bridge"
)

// KeyAction 按键码 + 动作（0=按下 1=抬起 2=点按）。
func KeyActionWithStatus(code, action int) bool {
	var cmd string
	switch action {
	case 0:
		cmd = "kd " + strconv.Itoa(code)
	case 1:
		cmd = "ku " + strconv.Itoa(code)
	default:
		cmd = "k " + strconv.Itoa(code)
	}
	r, ok := bridge.Exec(cmd)
	return ok && len(r) >= 2 && r[0] == 'o' && r[1] == 'k'
}

func KeyAction(code int) {
	KeyActionWithStatus(code, 2)
}
