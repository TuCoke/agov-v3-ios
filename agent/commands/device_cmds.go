package commands

import (
	"autogov1/agent/core"
	"autogov1/agent/device"
)

func init() {
	core.Register("wake", func(ctx *core.Ctx, c core.Cmd) { device.Wake() })
	core.Register("sleep", func(ctx *core.Ctx, c core.Cmd) { device.Sleep() })
}
