package commands

import (
	"autogov1/agent/core"
	"autogov1/agent/keepalive"
)

// keepalive 命令:控制台可开关息屏保活。action=1 开,其它关。
func init() {
	core.Register("keepalive", func(ctx *core.Ctx, c core.Cmd) {
		if c.Action == 1 {
			keepalive.On()
		} else {
			keepalive.Off()
		}
	})
}
