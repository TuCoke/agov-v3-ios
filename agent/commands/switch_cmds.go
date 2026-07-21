package commands

import (
	"strings"

	"autogov1/agent/core"
)

// switch_conn 命令:切换连接方式(控制台"切到 ADB/WiFi/公网")。
// c.Text = adb|lan|wan|auto,或直接一个 ws(s):// 地址(切到公网:把该地址下发过来)。
// 处理器只记下意向并断开当前连接,真正的端点重排/新增由 main 重连循环完成
// (见 main.go reorderPrefer / prependEndpoint)。URL 不转小写以免破坏大小写敏感的路径。
func init() {
	core.Register("switch_conn", func(ctx *core.Ctx, c core.Cmd) {
		via := strings.TrimSpace(c.Text)
		if via == "" {
			via = "auto"
		}
		core.RequestSwitch(ctx, via)
	})
}
