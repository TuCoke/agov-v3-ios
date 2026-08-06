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

	s.AddTool(mcp.NewTool("screenshot_region",
		mcp.WithDescription("截取屏幕指定区域(归一化 0..1:x1/y1 左上,x2/y2 右下),返回 JPEG。用于聚焦局部识别/展示。对标 AutoGo images.CaptureScreen。"),
		deviceID,
		mcp.WithNumber("x1", mcp.Required(), mcp.Description("左上 x,0..1")),
		mcp.WithNumber("y1", mcp.Required(), mcp.Description("左上 y,0..1")),
		mcp.WithNumber("x2", mcp.Required(), mcp.Description("右下 x,0..1")),
		mcp.WithNumber("y2", mcp.Required(), mcp.Description("右下 y,0..1")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		x1, _ := r.RequireFloat("x1")
		y1, _ := r.RequireFloat("y1")
		x2, _ := r.RequireFloat("x2")
		y2, _ := r.RequireFloat("y2")
		img, err := h.CaptureScreenshotRegion(id, x1, y1, x2, y2, 8*time.Second)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("区域截图失败", err), nil
		}
		return mcp.NewToolResultImage(fmt.Sprintf("屏幕区域[%.2f,%.2f,%.2f,%.2f]", x1, y1, x2, y2),
			base64.StdEncoding.EncodeToString(img), "image/jpeg"), nil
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
		// 等真实回执:没有输入焦点 / 输入法被 ROM 拦 / 中文走 shell 丢字符,都会真失败。
		// 原来发完就报"已输入",模型以为填好了继续往下走,错到后面才发现。
		return query(h, id, &proto.Cmd{Cmd: "text", Text: text})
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

	s.AddTool(mcp.NewTool("find_text",
		mcp.WithDescription("OCR 找屏上文字并(可选)点击 —— 跨版本定位:认屏幕上【写着的字】,不依赖控件 id。"+
			"val=目标文字(先精确后包含匹配);tap=命中是否点击(默认 true)。返回 {found, cx, cy, text}。"),
		deviceID,
		mcp.WithString("val", mcp.Required(), mcp.Description("要找的文字")),
		mcp.WithBoolean("tap", mcp.Description("命中是否点击,默认 true")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		val, _ := r.RequireString("val")
		return queryT(h, id, &proto.Cmd{Cmd: "find_text", Val: val, Tap: r.GetBool("tap", true)}, 15*time.Second)
	}))

	// ---- 识别(CV)工具:找图/找色/OCR/YOLO —— 端上 native,含截屏+匹配,超时给足 15s ----

	s.AddTool(mcp.NewTool("find_image",
		mcp.WithDescription("端上模板找图(OpenCV,跨分辨率多尺度)。template=模板图片 base64(PNG);thresh 置信阈值默认 0.7;tap 命中是否点击默认 false。返回 {found,cx,cy,score}(cx/cy 归一化)。"),
		deviceID,
		mcp.WithString("template", mcp.Required(), mcp.Description("模板图片 base64(PNG)")),
		mcp.WithNumber("thresh", mcp.Description("置信阈值 0..1,默认 0.7")),
		mcp.WithBoolean("tap", mcp.Description("命中是否点击,默认 false")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tpl, _ := r.RequireString("template")
		return queryT(h, id, &proto.Cmd{Cmd: "findtap", Tpl: tpl, Thresh: r.GetFloat("thresh", 0.7), Tap: r.GetBool("tap", false)}, 15*time.Second)
	}))

	regionArgs := func() []mcp.ToolOption {
		return []mcp.ToolOption{
			mcp.WithNumber("x1", mcp.Description("区域左上 x 归一化 0..1(默认 0=全屏)")),
			mcp.WithNumber("y1", mcp.Description("区域左上 y 0..1")),
			mcp.WithNumber("x2", mcp.Description("区域右下 x 0..1(0=到边)")),
			mcp.WithNumber("y2", mcp.Description("区域右下 y 0..1(0=到边)")),
		}
	}
	colorFindOpts := append([]mcp.ToolOption{
		mcp.WithDescription("端上找色。color=颜色串(\"RRGGBB\" 或 \"RRGGBB-偏色\",'|' 分隔多候选);sim 相似度默认 0.9;dir 方向 0-3;区域 x1/y1/x2/y2 归一化(全 0=全屏);tap 命中是否点击。返回 {found,cx,cy}。"),
		deviceID,
		mcp.WithString("color", mcp.Required(), mcp.Description("颜色串,如 FF0000 或 FF0000-101010")),
		mcp.WithNumber("sim", mcp.Description("相似度 0.1..1,默认 0.9")),
		mcp.WithNumber("dir", mcp.Description("查找方向 0-3")),
		mcp.WithBoolean("tap", mcp.Description("命中是否点击,默认 false")),
	}, regionArgs()...)
	colorFind := func(cmd string) mcpserver.ToolHandlerFunc {
		return withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			color, _ := r.RequireString("color")
			return queryT(h, id, &proto.Cmd{Cmd: cmd, Color: color, Sim: r.GetFloat("sim", 0.9),
				Dir: r.GetInt("dir", 0), X: r.GetFloat("x1", 0), Y: r.GetFloat("y1", 0),
				X2: r.GetFloat("x2", 0), Y2: r.GetFloat("y2", 0), Tap: r.GetBool("tap", false)}, 15*time.Second)
		})
	}
	s.AddTool(mcp.NewTool("find_color", colorFindOpts...), colorFind("find_color"))
	s.AddTool(mcp.NewTool("find_multi_colors", append([]mcp.ToolOption{
		mcp.WithDescription("端上相对多点找色。color=\"锚色,dx,dy,色,dx,dy,色…\";其余同 find_color。返回 {found,cx,cy}。"),
		deviceID,
		mcp.WithString("color", mcp.Required(), mcp.Description("锚色,dx,dy,色,…")),
		mcp.WithNumber("sim"), mcp.WithNumber("dir"), mcp.WithBoolean("tap"),
	}, regionArgs()...)...), colorFind("find_multi_colors"))

	s.AddTool(mcp.NewTool("cmp_color",
		mcp.WithDescription("比对某点颜色是否匹配。x/y 归一化 0..1;color 颜色串;sim 默认 0.9。返回 {match}。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("纵向 0..1")),
		mcp.WithString("color", mcp.Required(), mcp.Description("颜色串")),
		mcp.WithNumber("sim", mcp.Description("相似度,默认 0.9")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		color, _ := r.RequireString("color")
		return queryT(h, id, &proto.Cmd{Cmd: "cmp_color", X: r.GetFloat("x", 0), Y: r.GetFloat("y", 0), Color: color, Sim: r.GetFloat("sim", 0.9)}, 12*time.Second)
	}))

	s.AddTool(mcp.NewTool("pixel",
		mcp.WithDescription("取某点像素颜色。x/y 归一化 0..1。返回 {color:\"RRGGBB\", x, y}。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("纵向 0..1")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return queryT(h, id, &proto.Cmd{Cmd: "pixel", X: r.GetFloat("x", 0), Y: r.GetFloat("y", 0)}, 12*time.Second)
	}))

	s.AddTool(mcp.NewTool("color_count", append([]mcp.ToolOption{
		mcp.WithDescription("统计区域内命中某颜色的像素数(判断进度条/状态等)。color 颜色串;sim 默认 0.9;区域 x1/y1/x2/y2 归一化。返回 {count}。"),
		deviceID,
		mcp.WithString("color", mcp.Required(), mcp.Description("颜色串")),
		mcp.WithNumber("sim", mcp.Description("相似度,默认 0.9")),
	}, regionArgs()...)...), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		color, _ := r.RequireString("color")
		return queryT(h, id, &proto.Cmd{Cmd: "color_count", Color: color, Sim: r.GetFloat("sim", 0.9),
			X: r.GetFloat("x1", 0), Y: r.GetFloat("y1", 0), X2: r.GetFloat("x2", 0), Y2: r.GetFloat("y2", 0)}, 12*time.Second)
	}))

	s.AddTool(mcp.NewTool("ocr",
		mcp.WithDescription("整屏 OCR(PP-OCRv5),返回所有文字块 [{text,score,cx,cy,x,y,w,h}](cx/cy 归一化中心,用于点击)。要找特定文字并点用 find_text 更直接。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return queryT(h, id, &proto.Cmd{Cmd: "ocr"}, 15*time.Second)
	}))

	s.AddTool(mcp.NewTool("yolo",
		mcp.WithDescription("端上 YOLO 目标检测(COCO 80 类),返回 [{label,score,x,y,w,h,cx,cy}](归一化)。thresh 置信阈值默认 0.25。"),
		deviceID,
		mcp.WithNumber("thresh", mcp.Description("置信阈值,默认 0.25")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return queryT(h, id, &proto.Cmd{Cmd: "yolo", Thresh: r.GetFloat("thresh", 0.25)}, 15*time.Second)
	}))

	uiBy := "选择器类型(单条件):文本 text|textContains|textStartsWith|textEndsWith|textMatches;" +
		"描述 desc|descContains|descEndsWith|descMatches;id id|idContains|idEndsWith|idMatches;" +
		"类 class|classEndsWith|classMatches;包 pkg;" +
		"状态位(val 传 true/false)clickable|longClickable|checkable|checked|scrollable|editable|enabled|selected|focusable|focused|password;" +
		"层级 index(val 传整数)"
	s.AddTool(mcp.NewTool("ui_tap",
		mcp.WithDescription("按无障碍选择器点击控件。"+uiBy+";val 为对应值。确定性点击,比坐标更稳。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		by, _ := r.RequireString("by")
		val, _ := r.RequireString("val")
		// 等 agent 的真实回执:控件找不到 / 桥不可用时它会明确回失败。
		// 原来发完就返回"已按控件点击",没点着也报成功 —— 而这是编排最常用的点击方式,
		// 假成功会让模型以为点过了,接着走下去,整轮都错。
		return query(h, id, &proto.Cmd{Cmd: "ui_click", By: by, Val: val})
	}))

	s.AddTool(mcp.NewTool("ui_scroll",
		mcp.WithDescription("滚动列表/页面。direction=down 下翻(看下面内容)/up 上翻。可选 by+val 指定要滚动的容器(留空则滚动屏幕上首个可滚动区域)。走 UiAutomation 滚动,比盲滑更稳。"),
		deviceID,
		mcp.WithString("direction", mcp.Description("down=下翻(默认)/up=上翻")),
		mcp.WithString("by", mcp.Description("可选:限定滚动容器的选择器类型,同 ui_tap")),
		mcp.WithString("val", mcp.Description("可选:选择器的值")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		action := 0 // 0=向前/下翻
		dir := r.GetString("direction", "down")
		if dir == "up" || dir == "backward" {
			action = 1
		}
		return query(h, id, &proto.Cmd{Cmd: "ui_scroll", By: r.GetString("by", ""), Val: r.GetString("val", ""), Action: action})
	}))

	s.AddTool(mcp.NewTool("long_press",
		mcp.WithDescription("在归一化坐标长按。x/y 为 0..1;ms 为时长毫秒(默认 600)。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("纵向 0..1")),
		mcp.WithNumber("ms", mcp.Description("时长毫秒,默认 600")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		x, _ := r.RequireFloat("x")
		y, _ := r.RequireFloat("y")
		h.SendCmd(id, &proto.Cmd{Cmd: "long_press", X: x, Y: y, Dur: r.GetInt("ms", 600)})
		return mcp.NewToolResultText(fmt.Sprintf("已长按 (%.3f,%.3f)", x, y)), nil
	}))

	s.AddTool(mcp.NewTool("ui_long_click",
		mcp.WithDescription("按无障碍选择器长按控件(ACTION_LONG_CLICK)。"+uiBy+"。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		by, _ := r.RequireString("by")
		val, _ := r.RequireString("val")
		return query(h, id, &proto.Cmd{Cmd: "ui_long_click", By: by, Val: val})
	}))

	s.AddTool(mcp.NewTool("pinch",
		mcp.WithDescription("双指缩放。x/y=中心(0..1);from/to=起止半径(0..1,按屏宽);to>from 放大,to<from 缩小。ms 默认 300。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("中心横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("中心纵向 0..1")),
		mcp.WithNumber("from", mcp.Required(), mcp.Description("起始半径 0..1")),
		mcp.WithNumber("to", mcp.Required(), mcp.Description("结束半径 0..1")),
		mcp.WithNumber("ms", mcp.Description("时长毫秒,默认 300")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		x, _ := r.RequireFloat("x")
		y, _ := r.RequireFloat("y")
		from, _ := r.RequireFloat("from")
		to, _ := r.RequireFloat("to")
		h.SendCmd(id, &proto.Cmd{Cmd: "pinch", X: x, Y: y, X2: from, Y2: to, Dur: r.GetInt("ms", 300)})
		return mcp.NewToolResultText("已缩放"), nil
	}))

	s.AddTool(mcp.NewTool("notifications",
		mcp.WithDescription("读取当前通知栏消息(包名/标题/内容),best-effort。适合读验证码、推送内容等。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "notifications"})
	}))

	s.AddTool(mcp.NewTool("proc_info",
		mcp.WithDescription("查询某进程/应用的 PID 与内存占用(按包名/进程名)。"),
		deviceID,
		mcp.WithString("name", mcp.Required(), mcp.Description("包名或进程名")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name, _ := r.RequireString("name")
		return query(h, id, &proto.Cmd{Cmd: "proc_info", Val: name})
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
		// 等 agent 校验前台后再回:agent 侧 openApp 会等 ~1.2s 看前台是不是真变成了该包,
		// 把真实结果放进 op_result。原来 SendCmd 发完就返回"已拉起",App 没装或闪退时
		// 同样报成功 —— 模型据此以为拉起成功,后面全乱(实测抖音闪退时就是这样)。
		// 15s:agent 侧要 am start + 等 1.2s + dumpsys 查前台,重 App(微信/抖音)冷启动更慢,
		// 默认 8s 在真机上会边缘超时 —— 超时会被模型当成失败而重试,白跑一轮。
		return queryT(h, id, &proto.Cmd{Cmd: "open_app", Pkg: pkg}, 15*time.Second)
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

	// ---- 应用管理(对标 AutoGo app 包;pm/am,设备端 shell uid 执行)----

	s.AddTool(mcp.NewTool("list_apps",
		mcp.WithDescription("列出设备上【能打开的】应用,每项含中文显示名 label 与包名 pkg。要决定打开哪个 App 时先调它,再把 pkg 交给 launch_app。include_system=true 改列全部已安装包(含无启动入口的系统组件,不带 label);filter 按包名子串过滤。"),
		deviceID,
		mcp.WithBoolean("include_system", mcp.Description("true=列全部已安装包(不带 label);默认 false=只列能打开的应用")),
		mcp.WithString("filter", mcp.Description("包名子串过滤,可空")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "app_list", Sys: r.GetBool("include_system", false), Val: r.GetString("filter", "")})
	}))

	s.AddTool(mcp.NewTool("current_app",
		mcp.WithDescription("取当前前台应用包名。用于判断「现在在哪个 App」,也是「打开 X」这类目标的客观验收依据(实时查询,不是缓存)。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "current_app"})
	}))

	s.AddTool(mcp.NewTool("app_info",
		mcp.WithDescription("查询单个应用的版本号/安装时间等信息。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("应用包名")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, _ := r.RequireString("package")
		return query(h, id, &proto.Cmd{Cmd: "app_info", Pkg: pkg})
	}))

	s.AddTool(mcp.NewTool("uninstall_app",
		mcp.WithDescription("卸载应用(按包名)。不可逆,确认包名无误再调。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("要卸载的应用包名")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, _ := r.RequireString("package")
		h.SendCmd(id, &proto.Cmd{Cmd: "app_uninstall", Pkg: pkg})
		return mcp.NewToolResultText("已下发卸载 " + pkg), nil
	}))

	s.AddTool(mcp.NewTool("clear_app",
		mcp.WithDescription("清除应用数据(相当于恢复到刚安装状态,登录态/缓存全清)。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("应用包名")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, _ := r.RequireString("package")
		h.SendCmd(id, &proto.Cmd{Cmd: "app_clear", Pkg: pkg})
		return mcp.NewToolResultText("已下发清数据 " + pkg), nil
	}))

	s.AddTool(mcp.NewTool("stop_app",
		mcp.WithDescription("强制停止应用(am force-stop)。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("应用包名")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, _ := r.RequireString("package")
		h.SendCmd(id, &proto.Cmd{Cmd: "app_stop", Pkg: pkg})
		return mcp.NewToolResultText("已下发强停 " + pkg), nil
	}))

	s.AddTool(mcp.NewTool("set_app_enabled",
		mcp.WithDescription("启用/禁用应用。enabled=false 会对当前用户禁用该应用(图标消失、无法启动)。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("应用包名")),
		mcp.WithBoolean("enabled", mcp.Required(), mcp.Description("true=启用,false=禁用")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, _ := r.RequireString("package")
		cmd := "app_disable"
		verb := "禁用"
		if r.GetBool("enabled", true) {
			cmd, verb = "app_enable", "启用"
		}
		h.SendCmd(id, &proto.Cmd{Cmd: cmd, Pkg: pkg})
		return mcp.NewToolResultText("已下发" + verb + " " + pkg), nil
	}))

	s.AddTool(mcp.NewTool("install_app",
		mcp.WithDescription("安装 APK。path 为【设备上】的 APK 路径(如 /data/local/tmp/x.apk)。"),
		deviceID,
		mcp.WithString("path", mcp.Required(), mcp.Description("设备上的 APK 路径")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		path, _ := r.RequireString("path")
		h.SendCmd(id, &proto.Cmd{Cmd: "app_install", Path: path})
		return mcp.NewToolResultText("已下发安装 " + path), nil
	}))

	// ---- 设备控制(对标 AutoGo device 包;settings/media/cmd)----

	s.AddTool(mcp.NewTool("device_info",
		mcp.WithDescription("查询设备综合状态:型号/系统版本/分辨率/电量/亮度/媒体音量/屏幕开关/IP/前台应用等。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "device_info"})
	}))

	s.AddTool(mcp.NewTool("set_brightness",
		mcp.WithDescription("设置屏幕亮度(0~255,会先关自动亮度)。"),
		deviceID,
		mcp.WithNumber("value", mcp.Required(), mcp.Description("亮度 0~255")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		v, _ := r.RequireInt("value")
		h.SendCmd(id, &proto.Cmd{Cmd: "set_brightness", Value: v})
		return mcp.NewToolResultText(fmt.Sprintf("已设亮度 %d", v)), nil
	}))

	s.AddTool(mcp.NewTool("set_volume",
		mcp.WithDescription("设置音量。stream:3=媒体(默认)5=通知 4=闹钟 2=铃声;value=目标值(范围随机型,一般 0~15)。"),
		deviceID,
		mcp.WithNumber("value", mcp.Required(), mcp.Description("目标音量值")),
		mcp.WithNumber("stream", mcp.Description("音量流:3=媒体 5=通知 4=闹钟 2=铃声,默认 3")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		v, _ := r.RequireInt("value")
		h.SendCmd(id, &proto.Cmd{Cmd: "set_volume", Value: v, Stream: r.GetInt("stream", 3)})
		return mcp.NewToolResultText(fmt.Sprintf("已设音量 %d", v)), nil
	}))

	s.AddTool(mcp.NewTool("set_screen",
		mcp.WithDescription("点亮或熄灭屏幕。on=true 点亮,false 熄屏。"),
		deviceID,
		mcp.WithBoolean("on", mcp.Required(), mcp.Description("true=点亮,false=熄屏")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		on := r.GetBool("on", true)
		h.SendCmd(id, &proto.Cmd{Cmd: "set_screen", On: on})
		if on {
			return mcp.NewToolResultText("已点亮屏幕"), nil
		}
		return mcp.NewToolResultText("已熄屏"), nil
	}))

	s.AddTool(mcp.NewTool("vibrate",
		mcp.WithDescription("让设备震动一段时间(毫秒,默认 300)。安卓11+ 免 root,老系统需 root。"),
		deviceID,
		mcp.WithNumber("ms", mcp.Description("震动时长毫秒,默认 300")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ms := r.GetInt("ms", 300)
		h.SendCmd(id, &proto.Cmd{Cmd: "vibrate", Value: ms})
		return mcp.NewToolResultText(fmt.Sprintf("已下发震动 %dms", ms)), nil
	}))

	s.AddTool(mcp.NewTool("reboot_device",
		mcp.WithDescription("重启设备。需 root 或 REBOOT 权限,否则会失败。重启后连接会短暂中断。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		h.SendCmd(id, &proto.Cmd{Cmd: "reboot"})
		return mcp.NewToolResultText("已下发重启(需 root/权限;重启后需等待重连)"), nil
	}))

	// ---- 等待 / 剪贴板 / 节点动作(对标 AutoGo uiacc.WaitFor + ime + UiObject)----

	s.AddTool(mcp.NewTool("wait_for",
		mcp.WithDescription("等待某控件出现(轮询,替代盲 sleep,自动化健壮性关键)。"+uiBy+";timeout_ms 默认 5000。返回是否出现及其归一化中心坐标(cx/cy)。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
		mcp.WithNumber("timeout_ms", mcp.Description("超时毫秒,默认 5000")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		by, _ := r.RequireString("by")
		val, _ := r.RequireString("val")
		to := r.GetInt("timeout_ms", 5000)
		// 查询超时给足 = 等待时长 + 3s 缓冲(dump 本身也耗时)
		rep, err := h.Query(id, &proto.Cmd{Cmd: "ui_wait", By: by, Val: val, Value: to}, time.Duration(to+3000)*time.Millisecond)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("等待失败", err), nil
		}
		if len(rep.Data) > 0 {
			return mcp.NewToolResultText(string(rep.Data)), nil // {found:true/false, cx, cy, ...}
		}
		return mcp.NewToolResultText(rep.Msg), nil
	}))

	s.AddTool(mcp.NewTool("get_clipboard",
		mcp.WithDescription("读取设备系统剪贴板文本。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "get_clipboard"})
	}))

	s.AddTool(mcp.NewTool("set_clipboard",
		mcp.WithDescription("设置设备系统剪贴板文本(支持中文)。配合 ui_paste 可实现远程粘贴任意文本。"),
		deviceID,
		mcp.WithString("text", mcp.Required(), mcp.Description("要写入剪贴板的文本")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		text, err := r.RequireString("text")
		if err != nil {
			return mcp.NewToolResultError("缺少 text 参数"), nil
		}
		return query(h, id, &proto.Cmd{Cmd: "set_clipboard", Text: text})
	}))

	s.AddTool(mcp.NewTool("ui_paste",
		mcp.WithDescription("把系统剪贴板内容粘贴到当前焦点输入框(ACTION_PASTE)。常配合 set_clipboard 使用。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "ui_paste"})
	}))

	s.AddTool(mcp.NewTool("ui_copy",
		mcp.WithDescription("复制当前焦点输入框中已选中的文本到剪贴板(ACTION_COPY)。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "ui_copy"})
	}))

	s.AddTool(mcp.NewTool("ui_cut",
		mcp.WithDescription("剪切当前焦点输入框中已选中的文本到剪贴板(ACTION_CUT)。"),
		deviceID,
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "ui_cut"})
	}))

	s.AddTool(mcp.NewTool("ui_collapse",
		mcp.WithDescription("折叠可折叠控件(ACTION_COLLAPSE)。"+uiBy+"。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "ui_collapse", By: r.GetString("by", ""), Val: r.GetString("val", "")})
	}))

	s.AddTool(mcp.NewTool("ui_expand",
		mcp.WithDescription("展开可展开控件(ACTION_EXPAND)。"+uiBy+"。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "ui_expand", By: r.GetString("by", ""), Val: r.GetString("val", "")})
	}))

	s.AddTool(mcp.NewTool("ui_set_selection",
		mcp.WithDescription("设置输入框选区(ACTION_SET_SELECTION)。by/val 留空则作用于当前焦点输入框;start/end 为字符下标。可配合 ui_copy/ui_cut 选中并复制。"),
		deviceID,
		mcp.WithString("by", mcp.Description("可选:选择器类型,同 ui_tap(留空=焦点框)")),
		mcp.WithString("val", mcp.Description("可选:选择器的值")),
		mcp.WithNumber("start", mcp.Required(), mcp.Description("选区起始字符下标")),
		mcp.WithNumber("end", mcp.Required(), mcp.Description("选区结束字符下标")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// start/end 复用 Value/Dur 承载(见 agent ui_setsel)
		h.SendCmd(id, &proto.Cmd{Cmd: "ui_setsel", By: r.GetString("by", ""), Val: r.GetString("val", ""),
			Value: r.GetInt("start", 0), Dur: r.GetInt("end", 0)})
		return mcp.NewToolResultText("已下发设选区"), nil
	}))

	// ---- app 补全(对标 AutoGo app.IgnoreBattOpt/ViewFile)----

	s.AddTool(mcp.NewTool("ignore_batt_opt",
		mcp.WithDescription("把应用加入电池优化白名单(deviceidle whitelist),提升后台保活稳定性。需 shell/root。"),
		deviceID,
		mcp.WithString("pkg", mcp.Required(), mcp.Description("应用包名")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "ignore_batt_opt", Pkg: r.GetString("pkg", "")})
	}))

	s.AddTool(mcp.NewTool("view_file",
		mcp.WithDescription("用默认应用打开设备上的一个文件(am start VIEW file://path)。mime 可空(让系统推断)。"),
		deviceID,
		mcp.WithString("path", mcp.Required(), mcp.Description("设备上的文件绝对路径")),
		mcp.WithString("mime", mcp.Description("可选 MIME 类型,如 image/png、application/pdf")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "view_file", Path: r.GetString("path", ""), Text: r.GetString("mime", "")})
	}))

	// ---- 文件系统(对标 AutoGo files 包)----
	path := mcp.WithString("path", mcp.Required(), mcp.Description("设备上的绝对路径"))

	s.AddTool(mcp.NewTool("read_file", mcp.WithDescription("读取设备上文本文件内容。"), deviceID, path),
		withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(h, id, &proto.Cmd{Cmd: "file_read", Path: r.GetString("path", "")})
		}))

	s.AddTool(mcp.NewTool("write_file", mcp.WithDescription("覆盖写文本到设备文件(自动建父目录)。"), deviceID, path,
		mcp.WithString("content", mcp.Required(), mcp.Description("要写入的文本")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "file_write", Path: r.GetString("path", ""), Text: r.GetString("content", "")})
	}))

	s.AddTool(mcp.NewTool("append_file", mcp.WithDescription("追加文本到设备文件。"), deviceID, path,
		mcp.WithString("content", mcp.Required(), mcp.Description("要追加的文本")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "file_append", Path: r.GetString("path", ""), Text: r.GetString("content", "")})
	}))

	s.AddTool(mcp.NewTool("list_dir", mcp.WithDescription("列目录(一级),返回每项 name/isDir/size。"), deviceID, path),
		withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(h, id, &proto.Cmd{Cmd: "file_list", Path: r.GetString("path", "")})
		}))

	s.AddTool(mcp.NewTool("delete_file", mcp.WithDescription("删除文件或目录(目录递归删)。"), deviceID, path),
		withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(h, id, &proto.Cmd{Cmd: "file_delete", Path: r.GetString("path", "")})
		}))

	s.AddTool(mcp.NewTool("file_info", mcp.WithDescription("文件信息:是否存在/名字/扩展名/目录?/md5。"), deviceID, path),
		withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(h, id, &proto.Cmd{Cmd: "file_info", Path: r.GetString("path", "")})
		}))

	s.AddTool(mcp.NewTool("copy_file", mcp.WithDescription("复制文件。"), deviceID,
		mcp.WithString("from", mcp.Required(), mcp.Description("源路径")),
		mcp.WithString("to", mcp.Required(), mcp.Description("目标路径")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "file_copy", Path: r.GetString("from", ""), Val: r.GetString("to", "")})
	}))

	s.AddTool(mcp.NewTool("move_file", mcp.WithDescription("移动/重命名文件。"), deviceID,
		mcp.WithString("from", mcp.Required(), mcp.Description("源路径")),
		mcp.WithString("to", mcp.Required(), mcp.Description("目标路径")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "file_move", Path: r.GetString("from", ""), Val: r.GetString("to", "")})
	}))

	// ---- KV 存储(对标 AutoGo storages 包)----
	kvTable := mcp.WithString("table", mcp.Required(), mcp.Description("表名(命名空间)"))

	s.AddTool(mcp.NewTool("kv_get", mcp.WithDescription("读 KV 值(不存在返回空)。"), deviceID, kvTable,
		mcp.WithString("key", mcp.Required(), mcp.Description("键")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "kv_get", By: r.GetString("table", ""), Val: r.GetString("key", "")})
	}))

	s.AddTool(mcp.NewTool("kv_put", mcp.WithDescription("写 KV 值(持久化到设备)。"), deviceID, kvTable,
		mcp.WithString("key", mcp.Required(), mcp.Description("键")),
		mcp.WithString("value", mcp.Required(), mcp.Description("值")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "kv_put", By: r.GetString("table", ""), Val: r.GetString("key", ""), Text: r.GetString("value", "")})
	}))

	s.AddTool(mcp.NewTool("kv_delete", mcp.WithDescription("删 KV 键。"), deviceID, kvTable,
		mcp.WithString("key", mcp.Required(), mcp.Description("键")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "kv_delete", By: r.GetString("table", ""), Val: r.GetString("key", "")})
	}))

	s.AddTool(mcp.NewTool("kv_list", mcp.WithDescription("列出整表所有键值。"), deviceID, kvTable),
		withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(h, id, &proto.Cmd{Cmd: "kv_list", By: r.GetString("table", "")})
		}))

	s.AddTool(mcp.NewTool("kv_clear", mcp.WithDescription("清空整表。"), deviceID, kvTable),
		withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(h, id, &proto.Cmd{Cmd: "kv_clear", By: r.GetString("table", "")})
		}))

	// ---- HTTP 客户端(对标 AutoGo https 包;设备侧发起)----
	s.AddTool(mcp.NewTool("http_get", mcp.WithDescription("设备侧发 HTTP GET,返回状态码+响应体。"), deviceID,
		mcp.WithString("url", mcp.Required(), mcp.Description("URL")),
		mcp.WithNumber("timeout_sec", mcp.Description("超时秒,默认 15")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "http_get", Val: r.GetString("url", ""), Value: r.GetInt("timeout_sec", 15)})
	}))

	s.AddTool(mcp.NewTool("download_file",
		mcp.WithDescription("让设备自己把 URL 下载到本机文件(图片/视频等二进制必须用这个,不要用 http_get —— 那个按文本回传会毁掉二进制)。"+
			"scan=true 下载后加入媒体库,相册/文件管理器立刻可见。"),
		deviceID,
		mcp.WithString("url", mcp.Required(), mcp.Description("要下载的 URL")),
		mcp.WithString("path", mcp.Required(), mcp.Description("设备上的保存路径,如 /sdcard/Pictures/a.jpg")),
		mcp.WithBoolean("scan", mcp.Description("下载后是否加入媒体库(图片/视频建议 true)")),
		mcp.WithNumber("timeout_sec", mcp.Description("超时秒,默认 30")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// 60s:下载耗时取决于文件大小和网络,比一般查询宽松
		return queryT(h, id, &proto.Cmd{Cmd: "download",
			Val: r.GetString("url", ""), Path: r.GetString("path", ""),
			On: r.GetBool("scan", false), Value: r.GetInt("timeout_sec", 30),
		}, 60*time.Second)
	}))

	s.AddTool(mcp.NewTool("http_post", mcp.WithDescription("设备侧发 HTTP POST(body 文本),返回状态码+响应体。"), deviceID,
		mcp.WithString("url", mcp.Required(), mcp.Description("URL")),
		mcp.WithString("body", mcp.Description("请求体(默认表单类型)")),
		mcp.WithNumber("timeout_sec", mcp.Description("超时秒,默认 15")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "http_post", Val: r.GetString("url", ""), Text: r.GetString("body", ""), Value: r.GetInt("timeout_sec", 15)})
	}))

	// ---- P2 补齐(对标 AutoGo media/ime/system/device)。batteryStatus/currentActivity/browserPackage 已并入 device_info ----

	s.AddTool(mcp.NewTool("scan_media", mcp.WithDescription("把文件加入媒体库(相册立刻可见)。对标 AutoGo media.ScanFile。"), deviceID,
		mcp.WithString("path", mcp.Required(), mcp.Description("媒体文件绝对路径")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "scan_media", Path: r.GetString("path", "")})
	}))

	s.AddTool(mcp.NewTool("get_ime_list", mcp.WithDescription("列出已安装输入法 id。"), deviceID),
		withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(h, id, &proto.Cmd{Cmd: "get_ime_list"})
		}))

	s.AddTool(mcp.NewTool("set_ime", mcp.WithDescription("切换当前输入法(id 用 get_ime_list 获取)。"), deviceID,
		mcp.WithString("ime_id", mcp.Required(), mcp.Description("输入法 id,如 com.x/.InputService")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "set_ime", Val: r.GetString("ime_id", "")})
	}))

	s.AddTool(mcp.NewTool("cancel_vibration", mcp.WithDescription("取消正在进行的震动。"), deviceID),
		withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(h, id, &proto.Cmd{Cmd: "cancel_vibration"})
		}))

	s.AddTool(mcp.NewTool("cpu_usage", mcp.WithDescription("查进程 CPU 占用(%)与内存(KB)。对标 AutoGo system.GetCpuUsage。"), deviceID,
		mcp.WithNumber("pid", mcp.Required(), mcp.Description("进程 PID")),
	), withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(h, id, &proto.Cmd{Cmd: "cpu_usage", Value: r.GetInt("pid", 0)})
	}))

	s.AddTool(mcp.NewTool("restart_agent", mcp.WithDescription("重启设备端 agent(退出由看护重拉)。连接会短暂中断。"), deviceID),
		withDevice(h, func(id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			h.SendCmd(id, &proto.Cmd{Cmd: "restart_agent"}) // fire-and-forget:agent 会退出,不等回执
			return mcp.NewToolResultText("已下发 agent 重启(短暂断连后自动重连)"), nil
		}))
}

// query 下发一条查询命令并等待 agent 回执(默认 8s),把结构化 data 作为文本返回给模型。
func query(h *hub.Hub, id string, cmd *proto.Cmd) (*mcp.CallToolResult, error) {
	return queryT(h, id, cmd, 8*time.Second)
}

// queryT 同 query,但自定义超时。识别类(找图/OCR/YOLO/找色,含截屏+匹配,慢)用 ~15s。
func queryT(h *hub.Hub, id string, cmd *proto.Cmd, timeout time.Duration) (*mcp.CallToolResult, error) {
	rep, err := h.Query(id, cmd, timeout)
	if err != nil {
		return mcp.NewToolResultErrorFromErr("查询失败", err), nil
	}
	if !rep.OK {
		return mcp.NewToolResultError(rep.Msg), nil
	}
	if len(rep.Data) > 0 {
		return mcp.NewToolResultText(string(rep.Data)), nil
	}
	return mcp.NewToolResultText(rep.Msg), nil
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
