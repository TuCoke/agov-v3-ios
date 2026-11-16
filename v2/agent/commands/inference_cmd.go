package commands

import (
	"autogov1/v2/agent/core"
	"autogov1/v2/protocol"
	"autogov1/v2/sdk/capture"
	"context"
	"fmt"
)

func init() {
	core.Register(protocol.DeviceInferenceCommand, func(ctx *core.Ctx, c core.Cmd) {
		reply, err := ctx.Inference.Run(ctx.Context, c.ID, c.Inference, func(task context.Context) ([]byte, error) {
			if task.Err() != nil {
				return nil, task.Err()
			}
			jpg := capture.Screenshot(720, 75)
			if len(jpg) == 0 {
				return nil, fmt.Errorf("截图失败")
			}
			return jpg, nil
		})
		if err != nil {
			ctx.Reply(c.ID, false, err.Error(), nil)
			return
		}
		ctx.Reply(c.ID, true, "手机模型请求完成", reply)
	})
}
