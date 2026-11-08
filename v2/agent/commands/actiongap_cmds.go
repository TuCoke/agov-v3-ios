package commands

import (
	"context"
	"log"
	"time"

	"autogov1/v2/agent/core"
	"autogov1/v2/core/actiongap"
)

// 动作间隔(动作层)。
//
// 【和手势层的分工】手势层管一次触摸像不像人(落指停顿、按压时长、落点抖动);
// 这一层管动作与动作之间隔多久 —— 两次动作几乎零间隔是自动化最稳定的特征:
// 真人点完要看结果、要移动手,机器是算完立刻发下一条。
//
// 不做语义判定:所有会改变界面的动作一视同仁。参数由环境变量给(见 actiongap 包)。
var actionPacer = actiongap.NewPacer()

// actionGap 在动作之前等够间隔;返回实际等待时长(0 = 没等)。
// deadlineAt 是命令的最晚开始时间(Unix 毫秒,0=不限)。
func actionGap(ctx *core.Ctx, deadlineAt int64) time.Duration {
	var deadline time.Time
	if deadlineAt > 0 {
		deadline = time.UnixMilli(deadlineAt)
	}
	return actionPacer.Wait(actionContext(ctx), deadline)
}

// actionGapDone 记一次动作完成,下一次动作据此等间隔。
func actionGapDone() { actionPacer.NoteDone() }

// actionGapLog 只在真的等了的时候打一行,便于真机上核对节奏是否生效。
func actionGapLog(name string, waited time.Duration) {
	if waited > 0 {
		log.Printf("[actiongap] %s 前等 %.0fms", name, float64(waited.Milliseconds()))
	}
}

func actionContext(ctx *core.Ctx) context.Context {
	if ctx != nil && ctx.Context != nil {
		return ctx.Context
	}
	return context.Background()
}
