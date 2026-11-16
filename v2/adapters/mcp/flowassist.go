package mcp

import (
	"context"
	"fmt"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/protocol/compat"
)

// FlowAssist 是给回放引擎(flows)的【AI 兜底实现】:确定性控件步卡住时,
// 看当前屏幕 —— 先关掉与任务无关的弹窗/插屏,否则按语义找到目标点它。
//
// 它满足 flows.AIAssist(方法签名一致,结构化匹配),由 main 注入 flows.Assist,
// 从而 flows 与 mcp 互不 import(flows 只认接口,不认实现)。复用本包已有的
// visionBlocker/visionLocate(同一套模型配置 ResolveVision + 环境变量兜底)。
type FlowAssist struct{ h *hub.Hub }

// NewFlowAssist 建一个 AI 兜底器,接到 hub(截图 + 下发点击)。
func NewFlowAssist(h *hub.Hub) *FlowAssist { return &FlowAssist{h: h} }

// Recover 见 flows.AIAssist:关掉挡路弹窗返回 "dismiss";按语义点了目标返回 "tap";
// 都没戏返回 ""(纯粹没找到)或 error(模型/网络出问题,让上层记一笔"兜底不可用")。
func (f *FlowAssist) Recover(deviceID, goal string) (string, error) {
	return f.RecoverContext(context.Background(), deviceID, goal, nil)
}

func (f *FlowAssist) RecoverContext(parent context.Context, deviceID, goal string, guard func() error) (string, error) {
	ctx, cancel := context.WithTimeout(parent, 50*time.Second)
	defer cancel()
	check := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if guard != nil {
			return guard()
		}
		return nil
	}
	if err := check(); err != nil {
		return "", err
	}
	jpeg, err := visionScreenshot(ctx, f.h, deviceID)
	if err != nil {
		return "", err
	}
	// ① 有无关弹窗挡路?点它的关闭按钮(关掉后让上层重试老办法,目标可能就在底下)
	found, x, y, berr := visionBlocker(ctx, jpeg, goal, deviceID)
	if berr == nil && found {
		if err := check(); err != nil {
			return "", err
		}
		reply, err := f.h.CommandContext(ctx, deviceID, &proto.Cmd{Cmd: "tap", X: x, Y: y}, 15*time.Second)
		if err != nil {
			return "", err
		}
		if !reply.OK {
			return "", fmt.Errorf("点击未完成")
		}
		return "dismiss", nil
	}
	// ② 没弹窗 → 按语义找目标控件并点(应对改版挪位/改名)
	found, x, y, lerr := visionLocate(ctx, jpeg, goal, deviceID)
	if lerr == nil && found {
		if err := check(); err != nil {
			return "", err
		}
		reply, err := f.h.CommandContext(ctx, deviceID, &proto.Cmd{Cmd: "tap", X: x, Y: y}, 15*time.Second)
		if err != nil {
			return "", err
		}
		if !reply.OK {
			return "", fmt.Errorf("点击未完成")
		}
		return "tap", nil
	}
	// 两步都没定位到:模型/网络错误就上报(上层记"兜底不可用"),
	// 纯粹"没弹窗也没这个目标"则返回 "" 让上层保留原始失败。
	if lerr != nil {
		return "", lerr
	}
	if berr != nil {
		return "", berr
	}
	return "", nil
}
