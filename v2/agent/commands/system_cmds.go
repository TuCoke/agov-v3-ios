package commands

import (
	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/system"
)

func init() {
	// 进程信息:val=包名/进程名 → 回 {name,pid,memKB,running}(查询类)
	core.Register("proc_info", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { procInfo(ctx, c) }) })
}

func procInfo(ctx *core.Ctx, c core.Cmd) {
	name := c.Val
	if name == "" {
		name = c.Pkg
	}
	if name == "" {
		opResult(ctx, c.ID, false, "proc_info 缺少进程名(val/pkg)", nil)
		return
	}
	info := system.ProcInfo(name)
	opResult(ctx, c.ID, true, name, info)
}
