package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"autogov1/server/automation"
	"autogov1/server/hub"
	"autogov1/server/proto"
)

// registerTools 注册全部工具(先上 10 个)。每个 handler 只调用 hub 已公开的方法,
// 不触碰结果回流(conn/forward)与状态逻辑——因此与现有 task/agent/agentv2 零冲突。
func registerTools(s *mcpserver.MCPServer, h *hub.Hub) {
	// device_id 是绝大多数工具的必填项,抽出复用。
	deviceID := mcp.WithString("device_id",
		mcp.Required(), mcp.Description("目标设备 id(用 list_devices 获取)"))

	// ---- 感知 ----

	s.AddTool(mcp.NewTool("list_devices",
		mcp.WithDescription("列出当前在线设备(id/机型/分辨率/电量)。其它工具的 device_id 用这里返回的 id。"),
	), func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		b, _ := json.MarshalIndent(h.Devices(), "", "  ")
		return mcp.NewToolResultText(string(b)), nil
	})

	s.AddTool(mcp.NewTool("screenshot",
		mcp.WithDescription("截取设备当前屏幕,返回 JPEG 图像,供视觉模型据此决策。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		img, err := h.CaptureScreenshot(id, 8*time.Second)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("截图失败", err), nil
		}
		return mcp.NewToolResultImage("当前屏幕", base64.StdEncoding.EncodeToString(img), "image/jpeg"), nil
	}))

	s.AddTool(mcp.NewTool("ui_dump",
		mcp.WithDescription("读取无障碍控件树(结构化元素:文本/描述/id/坐标)。确定性感知,无需视觉,适合精准定位。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		nodes, err := h.CaptureUITree(id, 6*time.Second)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("读控件树失败", err), nil
		}
		return mcp.NewToolResultText(string(nodes)), nil
	}))

	// ---- 动作(经已有 SendCmd 下发,fire-and-forget)----

	s.AddTool(mcp.NewTool("tap",
		mcp.WithDescription("在归一化坐标点击。x=距左边比例(0..1),y=距顶端比例(0..1)。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("纵向 0..1")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		x, _ := r.RequireFloat("x")
		y, _ := r.RequireFloat("y")
		h.SendCmd(id, &proto.Cmd{Cmd: "tap", X: x, Y: y})
		return mcp.NewToolResultText(fmt.Sprintf("已点击 (%.3f, %.3f)", x, y)), nil
	}))

	s.AddTool(mcp.NewTool("swipe",
		mcp.WithDescription("从 (x,y) 滑到 (x2,y2),坐标均归一化 0..1;dur 为时长毫秒(默认 300)。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("起点横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("起点纵向 0..1")),
		mcp.WithNumber("x2", mcp.Required(), mcp.Description("终点横向 0..1")),
		mcp.WithNumber("y2", mcp.Required(), mcp.Description("终点纵向 0..1")),
		mcp.WithNumber("dur", mcp.Description("时长毫秒,默认 300")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		x, _ := r.RequireFloat("x")
		y, _ := r.RequireFloat("y")
		x2, _ := r.RequireFloat("x2")
		y2, _ := r.RequireFloat("y2")
		dur := r.GetInt("dur", 300)
		if dur <= 0 {
			dur = 300
		}
		h.SendCmd(id, &proto.Cmd{Cmd: "swipe", X: x, Y: y, X2: x2, Y2: y2, Dur: dur})
		return mcp.NewToolResultText(fmt.Sprintf("已滑动 (%.2f,%.2f)→(%.2f,%.2f)", x, y, x2, y2)), nil
	}))

	s.AddTool(mcp.NewTool("input_text",
		mcp.WithDescription("向当前聚焦的输入框输入文本(支持中文,走 agent 侧输入通道)。"),
		deviceID,
		mcp.WithString("text", mcp.Required(), mcp.Description("要输入的文本")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		text, _ := r.RequireString("text")
		h.SendCmd(id, &proto.Cmd{Cmd: "text", Text: text})
		return mcp.NewToolResultText(fmt.Sprintf("已输入 %q", text)), nil
	}))

	s.AddTool(mcp.NewTool("press_key",
		mcp.WithDescription("发送 Android 按键。常用 keycode:3=HOME,4=返回,187=多任务,66=回车,26=电源,24/25=音量+/-。"),
		deviceID,
		mcp.WithNumber("key", mcp.Required(), mcp.Description("Android keycode")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		k, _ := r.RequireInt("key")
		h.SendCmd(id, &proto.Cmd{Cmd: "key", Key: k})
		return mcp.NewToolResultText("已按键 " + proto.KeyName(k)), nil
	}))

	s.AddTool(mcp.NewTool("ui_tap",
		mcp.WithDescription("按无障碍选择器点击控件。by ∈ text|textContains|desc|id|class;val 为对应值。确定性点击,比坐标更稳。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description("选择器类型:text|textContains|desc|id|class")),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		by, _ := r.RequireString("by")
		val, _ := r.RequireString("val")
		h.SendCmd(id, &proto.Cmd{Cmd: "ui_click", By: by, Val: val})
		return mcp.NewToolResultText(fmt.Sprintf("已按控件点击 [%s=%q]", by, val)), nil
	}))

	s.AddTool(mcp.NewTool("tap_by_vision",
		mcp.WithDescription("视觉定位点击:当 ui_tap/文字控件点不到时用。给一句目标描述,让视觉模型在当前截图里找到该目标并点击(除了打开 App——那个用 launch_app)。返回是否找到及归一化坐标。"),
		deviceID,
		mcp.WithString("target", mcp.Required(), mcp.Description("要点击的目标描述,如:右上角的搜索图标 / 底部的“我的”标签")),
		mcp.WithBoolean("tap", mcp.Description("命中后是否点击,默认 true;false 则只返回坐标不点")),
	), func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := r.RequireString("device_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if e := ensureOnline(h, id); e != nil {
			return mcp.NewToolResultError(e.Error()), nil
		}
		target, _ := r.RequireString("target")
		img, err := h.CaptureScreenshot(id, 8*time.Second)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("截图失败", err), nil
		}
		found, x, y, err := visionLocate(ctx, img, target)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("视觉定位失败", err), nil
		}
		if !found {
			return mcp.NewToolResultText("未在当前屏幕找到:" + target), nil
		}
		if r.GetBool("tap", true) {
			h.SendCmd(id, &proto.Cmd{Cmd: "tap", X: x, Y: y})
			return mcp.NewToolResultText(fmt.Sprintf("已视觉定位并点击「%s」@(%.3f,%.3f)", target, x, y)), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("已视觉定位「%s」@(%.3f,%.3f)(未点击)", target, x, y)), nil
	})

	s.AddTool(mcp.NewTool("launch_app",
		mcp.WithDescription("按名称或包名拉起 App。中文名(如「微信」)走内置别名表;含「.」视作包名直传。"),
		deviceID,
		mcp.WithString("name", mcp.Required(), mcp.Description("App 显示名或包名,如 微信 / com.tencent.mm")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name, _ := r.RequireString("name")
		pkg, ok := automation.ResolvePackage(name)
		if !ok {
			return mcp.NewToolResultError(fmt.Sprintf("无法识别应用 %q(别名表里没有,请直接填包名)", name)), nil
		}
		h.SendCmd(id, &proto.Cmd{Cmd: "open_app", Pkg: pkg})
		return mcp.NewToolResultText(fmt.Sprintf("已拉起 %s (%s)", name, pkg)), nil
	}))

	s.AddTool(mcp.NewTool("open_url",
		mcp.WithDescription("用默认浏览器/应用打开一个 URL 或深链(走 am start VIEW)。"),
		deviceID,
		mcp.WithString("url", mcp.Required(), mcp.Description("要打开的 URL 或深链")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url, _ := r.RequireString("url")
		h.SendCmd(id, &proto.Cmd{Cmd: "start_activity",
			Intent: &proto.Intent{Action: "android.intent.action.VIEW", Data: url}})
		return mcp.NewToolResultText("已打开 " + url), nil
	}))
}

// withDevice 包装:取 device_id + 校验在线,再执行 fn。省掉每个 handler 的样板。
func withDevice(h *hub.Hub, fn func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error)) mcpserver.ToolHandlerFunc {
	return func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := r.RequireString("device_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if err := ensureOnline(h, id); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return fn(id, r)
	}
}

// ensureOnline 下发前确认设备在线,给出比「静默无操作」更清晰的反馈。
func ensureOnline(h *hub.Hub, id string) error {
	for _, d := range h.Devices() {
		if d.ID == id {
			return nil
		}
	}
	return fmt.Errorf("设备不在线: %s", id)
}
