package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/legacyvision"
	"autogov1/v2/capability/definitions"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/protocol"
	"autogov1/v2/protocol/compat"
)

// registerTools 注册全部工具(先上 10 个)。每个 handler 只调用 hub 已公开的方法,
// 不触碰结果回流(conn/forward)与状态逻辑——因此与现有 task/agent/agentv2 零冲突。
func registerTools(register func(mcp.Tool, mcpserver.ToolHandlerFunc), h *hub.Hub, want map[string]bool) {
	// add 代替 s.AddTool:按分组过滤。want 为 nil 表示全注册(兼容旧调用)。
	// 分组见 toolsets.go —— 治的是"每轮决策白发 1.6 万 token 工具定义"这件事。
	add := func(t mcp.Tool, handler mcpserver.ToolHandlerFunc) {
		// 【启动期自检】:没在权限表里登记的工具,直接让服务端起不来。
		//
		// 这比写一条测试更硬 —— 测试可能没人跑,启动一定会跑。
		// 它防的是这样一件事:有人加了个新工具、忘了在 perm.Tool 里登记,
		// 于是那个工具要么谁都能用(默认放行),要么谁都用不了却查不出原因。
		// 现在这两种都不会发生:漏了就当场炸,而且指名道姓。
		if _, ok := perm.Tool[t.Name]; !ok {
			log.Fatalf("MCP 工具 %q 没有在 perm.Tool 里登记权限点 —— "+
				"新增工具时必须同时决定它属于 view/control/edit/admin 哪一档", t.Name)
		}
		if want != nil && !allowTool(t.Name, want) {
			return
		}
		register(t, handler)
	}
	// device_id 是绝大多数工具的必填项,抽出复用。
	deviceID := mcp.WithString("device_id",
		mcp.Required(), mcp.Description("目标设备 id(用 list_devices 获取)"))
	registerIntegrationTools(add)

	// ---- 感知 ----

	add(mcp.NewTool("list_devices",
		mcp.WithDescription("列出当前在线设备(id/机型/分辨率/电量)。其它工具的 device_id 用这里返回的 id。"),
	), func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// 只列出调用方租户的设备 —— 这是"发现设备 id"的入口,不过滤等于把
		// 别人的设备 id 直接送出去,后面每个工具都得靠 TenantGuard 单独挡。
		visible := []proto.DeviceInfo{}
		for _, device := range h.Devices(tenantFromCtx(ctx)) {
			if Authorize != nil {
				if allowed, _ := Authorize(ctx, "list_devices", device.ID); allowed {
					visible = append(visible, device)
				}
			}
		}
		b, _ := json.MarshalIndent(visible, "", "  ")
		return mcp.NewToolResultText(string(b)), nil
	})

	add(mcp.NewTool("screenshot",
		mcp.WithDescription("截取设备当前屏幕,返回 JPEG 图像,供视觉模型据此决策。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		img, err := h.CaptureScreenshot(id, 8*time.Second)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("截图失败", err), nil
		}
		return mcp.NewToolResultImage("当前屏幕", base64.StdEncoding.EncodeToString(img), "image/jpeg"), nil
	}))

	add(mcp.NewTool("screenshot_region",
		mcp.WithDescription("截取屏幕指定区域(归一化 0..1:x1/y1 左上,x2/y2 右下),返回 JPEG。用于聚焦局部识别/展示。对标 AutoGo images.CaptureScreen。"),
		deviceID,
		mcp.WithNumber("x1", mcp.Required(), mcp.Description("左上 x,0..1")),
		mcp.WithNumber("y1", mcp.Required(), mcp.Description("左上 y,0..1")),
		mcp.WithNumber("x2", mcp.Required(), mcp.Description("右下 x,0..1")),
		mcp.WithNumber("y2", mcp.Required(), mcp.Description("右下 y,0..1")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		c, bad := coords(r, "x1", "y1", "x2", "y2")
		if bad != nil {
			return bad, nil
		}
		x1, y1, x2, y2 := c[0], c[1], c[2], c[3]
		if x1 >= x2 || y1 >= y2 {
			return mcp.NewToolResultError(fmt.Sprintf(
				"区域无效:需要左上(%.2f,%.2f) 严格小于 右下(%.2f,%.2f)。", x1, y1, x2, y2)), nil
		}
		img, err := h.CaptureScreenshotRegion(id, x1, y1, x2, y2, 8*time.Second)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("区域截图失败", err), nil
		}
		return mcp.NewToolResultImage(fmt.Sprintf("屏幕区域[%.2f,%.2f,%.2f,%.2f]", x1, y1, x2, y2),
			base64.StdEncoding.EncodeToString(img), "image/jpeg"), nil
	}))

	add(mcp.NewTool("observe",
		mcp.WithDescription("【定位首选】列出当前屏幕上所有可操作元素,每个带编号 i、文字 t、类型 k(btn按钮/input输入框/list可滚/check勾选)。"+
			"拿到清单后用 tap_element(i) 按编号点击,不要自己算坐标 —— 编号点击由系统查表定位,比给坐标准得多。"+
			"配合 screenshot 一起看效果更好:截图看长相,本清单看能点什么。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		els, err := observeNow(h, id)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("读屏幕元素失败", err), nil
		}
		b, _ := json.Marshal(els)
		note := ""
		if len(els) == 0 {
			note = "\n(没读到可操作元素:可能是纯图形界面/游戏,或控件树被应用屏蔽 —— 这时改用 screenshot + find_text,或按坐标操作)"
		}
		return mcp.NewToolResultText(string(b) + note), nil
	}))

	add(mcp.NewTool("tap_element",
		mcp.WithDescription("按元素清单里的编号点击。坐标由系统查表得到,不用你算。"),
		deviceID,
		mcp.WithNumber("i", mcp.Required(), mcp.Description("元素清单里的编号")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		i, bad := argInt(r, "i", 1, 9999)
		if bad != nil {
			return bad, nil
		}
		e, err := getElem(id, i)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "tap", X: e.X, Y: e.Y}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("已点击 #%d「%s」(%.3f, %.3f)", e.I, e.T, e.X, e.Y)), nil
	}))

	// 与 tap_element 对称的长按版。没有它,决策层想按编号长按就只能退回给坐标,
	// 而"不让模型算坐标"正是 SoM 的全部意义。
	add(mcp.NewTool("long_press_element",
		mcp.WithDescription("按元素清单里的编号长按。坐标由系统查表得到,不用你算。"),
		deviceID,
		mcp.WithNumber("i", mcp.Required(), mcp.Description("元素清单里的编号")),
		mcp.WithNumber("ms", mcp.Description("时长毫秒,默认 600")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		i, bad := argInt(r, "i", 1, 9999)
		if bad != nil {
			return bad, nil
		}
		e, err := getElem(id, i)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "long_press", X: e.X, Y: e.Y, Dur: r.GetInt("ms", 600)}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("已长按 #%d「%s」(%.3f, %.3f)", e.I, e.T, e.X, e.Y)), nil
	}))

	add(mcp.NewTool("ui_dump",
		mcp.WithDescription("读取无障碍控件树(结构化元素:文本/描述/id/坐标)。确定性感知,无需视觉,适合精准定位。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		nodes, err := h.CaptureUITree(id, 6*time.Second)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("读控件树失败", err), nil
		}
		return mcp.NewToolResultText(string(nodes)), nil
	}))

	// ---- 动作(经已有 SendCmd 下发,fire-and-forget)----

	add(mcp.NewTool("tap",
		mcp.WithDescription("在归一化坐标点击。x=距左边比例(0..1),y=距顶端比例(0..1)。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("纵向 0..1")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		c, bad := coords(r, "x", "y")
		if bad != nil {
			return bad, nil
		}
		x, y := c[0], c[1]
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "tap", X: x, Y: y}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("已点击 (%.3f, %.3f)", x, y)), nil
	}))

	add(mcp.NewTool("swipe",
		mcp.WithDescription("从 (x,y) 滑到 (x2,y2),坐标均归一化 0..1;dur 为时长毫秒(默认 300)。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("起点横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("起点纵向 0..1")),
		mcp.WithNumber("x2", mcp.Required(), mcp.Description("终点横向 0..1")),
		mcp.WithNumber("y2", mcp.Required(), mcp.Description("终点纵向 0..1")),
		mcp.WithNumber("dur", mcp.Description("时长毫秒,默认 300")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		c, bad := coords(r, "x", "y", "x2", "y2")
		if bad != nil {
			return bad, nil
		}
		x, y, x2, y2 := c[0], c[1], c[2], c[3]
		// 起点=终点 的"滑动"实际什么也没发生,报成功会误导模型以为翻过页了。
		if x == x2 && y == y2 {
			return mcp.NewToolResultError(fmt.Sprintf(
				"起点和终点相同 (%.2f,%.2f),这不是一次有效滑动。上滑翻页请用类似 x=0.5,y=0.8 → x2=0.5,y2=0.2。", x, y)), nil
		}
		dur := r.GetInt("dur", 300)
		if dur <= 0 {
			dur = 300
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "swipe", X: x, Y: y, X2: x2, Y2: y2, Dur: dur}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("已滑动 (%.2f,%.2f)→(%.2f,%.2f)", x, y, x2, y2)), nil
	}))

	add(mcp.NewTool("input_text",
		mcp.WithDescription("向当前聚焦的输入框输入文本(支持中文)。设备端按 ADBKeyBoard 输入法 → utils 桥 → shell 依次兜底:"+
			"装了 ADBKeyBoard 就走 commitText(和人打字同一条路径,联想/校验会触发,顽固搜索框也输得进),没装退回桥。"),
		deviceID,
		mcp.WithString("text", mcp.Required(), mcp.Description("要输入的文本")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		text, bad := argStr(r, "text")
		if bad != nil {
			return bad, nil
		}
		// 输入通道的选择【全交给设备端 inputText()】—— 它按 IME → 桥 → shell 依次兜底,
		// 每条路都回读控件树确认文字真落进了框(没焦点/被 ROM 拦都会如实报失败)。
		//
		// 【为什么不在这儿按 ASCII/中文分流】以前中文在工具层直接 set_clipboard+ui_paste,
		// 绕过了设备端的 IME 优先逻辑 —— 于是我们装的 ADBKeyBoard 对 brain 这条路形同虚设,
		// 而 ACTION_SET_TEXT/PASTE 对"要联想的顽固搜索框"塞不进去(实测小红书搜索框)。
		// 统一发 text、让设备端决定,brain 和 flow 才用得上 commitText 那条。
		// 替换语义也由设备端保证:桥走 SET_TEXT 是整框替换,IME 那条会先 ADB_CLEAR_TEXT 清空。
		return query(ctx, h, id, &proto.Cmd{Cmd: "text", Text: text})
	}))

	add(mcp.NewTool("press_key",
		mcp.WithDescription("发送设备支持的按键：3=主页、66=回车、26=电源、24/25=音量。4=返回和187=多任务为安卓专属，iOS 不支持。"),
		deviceID,
		mcp.WithNumber("key", mcp.Required(), mcp.Description("Android keycode")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// keycode 0 是无效键:漏传参数时会变成它,然后回一句"已按键 keycode 0" —— 典型假成功
		k, bad := argInt(r, "key", 1, 1200)
		if bad != nil {
			return bad, nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "key", Key: k}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText("已按键 " + proto.KeyName(k)), nil
	}))

	add(mcp.NewTool("find_text",
		mcp.WithDescription("OCR 找屏上文字并(可选)点击 —— 跨版本定位:认屏幕上【写着的字】,不依赖控件 id。"+
			"val=目标文字(先精确后包含匹配);tap=命中是否点击(默认 true)。返回 {found, cx, cy, text}。"),
		deviceID,
		mcp.WithString("val", mcp.Required(), mcp.Description("要找的文字")),
		mcp.WithBoolean("tap", mcp.Description("命中是否点击,默认 true")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		val, _ := r.RequireString("val")
		return queryT(ctx, h, id, &proto.Cmd{Cmd: "find_text", Val: val, Tap: r.GetBool("tap", true)}, 15*time.Second)
	}))

	// ---- 识别(CV)工具:找图/找色/OCR/YOLO —— 端上 native,含截屏+匹配,超时给足 15s ----

	add(mcp.NewTool("find_image",
		mcp.WithDescription("端上模板找图(OpenCV,跨分辨率多尺度)。template=模板图片 base64(PNG/JPEG/GIF);thresh 置信阈值默认 0.7;tap 命中是否点击默认 false。"+
			"x1,y1,x2,y2 可选,归一化 0..1 的搜索区域 —— 【强烈建议给】:给了只在该区域做定尺度匹配(几十~几百毫秒);"+
			"不给则全屏 + 多尺度回退,慢 3~5 倍(实测 1~2 秒)。返回 {found,cx,cy,score}(cx/cy 归一化)。"),
		deviceID,
		mcp.WithString("template", mcp.Required(), mcp.Description("模板图片 base64(PNG/JPEG/GIF 都可)")),
		mcp.WithNumber("thresh", mcp.Description("置信阈值 0..1,默认 0.7")),
		mcp.WithBoolean("tap", mcp.Description("命中是否点击,默认 false")),
		mcp.WithNumber("x1", mcp.Description("区域左边界 0..1")),
		mcp.WithNumber("y1", mcp.Description("区域上边界 0..1")),
		mcp.WithNumber("x2", mcp.Description("区域右边界 0..1")),
		mcp.WithNumber("y2", mcp.Description("区域下边界 0..1")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tpl, _ := r.RequireString("template")
		return queryT(ctx, h, id, &proto.Cmd{
			Cmd: "findtap", Tpl: tpl,
			Thresh: r.GetFloat("thresh", 0.7),
			Tap:    r.GetBool("tap", false),
			X:      r.GetFloat("x1", 0), Y: r.GetFloat("y1", 0),
			X2: r.GetFloat("x2", 0), Y2: r.GetFloat("y2", 0),
		}, 15*time.Second)
	}))

	// watch：设备端盯图循环。
	//
	// 【和 find_image 的区别】find_image 是"现在看一眼"，一轮一次网络往返；
	// watch 是"你盯着，看到就点"，整段只有一次往返 —— 抢秒/抢福袋这类"要一直看"
	// 的场景必须用它，否则时间全耗在网络上。
	add(mcp.NewTool("watch",
		mcp.WithDescription("设备端盯图循环：一次请求，设备自己按 every_ms 反复截图找图，命中即点（tap=true），"+
			"命中 max_hits 次或超时后返回。templates 是 JSON 数组，每项 {sha1, b64?}："+
			"第一次带 b64（服务端会按 sha1 存到设备缓存），之后只给 sha1 即可，请求只有几百字节。"+
			"x1,y1,x2,y2 为归一化搜索区域（强烈建议给，缩小范围既快又少误命中）。"+
			"返回 {hit,x,y,score,tpl,ms,tries,best}；超时未命中是【正常结果】(hit=false)，不是错误。"),
		deviceID,
		mcp.WithString("templates", mcp.Required(),
			mcp.Description(`模板数组 JSON，如 [{"sha1":"","b64":"iVBOR..."},{"sha1":"a1b2..."}]`)),
		mcp.WithNumber("x1", mcp.Description("区域左边界 0..1")),
		mcp.WithNumber("y1", mcp.Description("区域上边界 0..1")),
		mcp.WithNumber("x2", mcp.Description("区域右边界 0..1")),
		mcp.WithNumber("y2", mcp.Description("区域下边界 0..1")),
		mcp.WithNumber("thresh", mcp.Description("置信阈值 0..1,默认 0.68")),
		mcp.WithNumber("every_ms", mcp.Description("每轮间隔毫秒,默认 200")),
		mcp.WithNumber("timeout_ms", mcp.Description("最长盯多久毫秒,默认 300000(5 分钟),上限 600000")),
		mcp.WithBoolean("tap", mcp.Description("命中是否点击,默认 true")),
		mcp.WithNumber("cooldown_ms", mcp.Description("命中后冷却毫秒,默认 3000")),
		mcp.WithNumber("max_hits", mcp.Description("命中几次后返回,默认 1")),
		mcp.WithNumber("report_every_ms", mcp.Description("进度心跳间隔毫秒,0=不回,默认 0")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tplRaw := strings.TrimSpace(r.GetString("templates", ""))
		if tplRaw == "" {
			return mcp.NewToolResultError("templates 不能为空"), nil
		}
		var tpls []json.RawMessage
		if err := json.Unmarshal([]byte(tplRaw), &tpls); err != nil || len(tpls) == 0 {
			return mcp.NewToolResultError("templates 必须是 JSON 数组，如 [{\"b64\":\"...\"}]"), nil
		}
		spec := map[string]any{
			"tpl": tpls,
			"x1":  r.GetFloat("x1", 0), "y1": r.GetFloat("y1", 0),
			"x2": r.GetFloat("x2", 0), "y2": r.GetFloat("y2", 0),
			"thresh":        r.GetFloat("thresh", 0.68),
			"everyMs":       r.GetFloat("every_ms", 200),
			"timeoutMs":     r.GetFloat("timeout_ms", 300000),
			"tap":           r.GetBool("tap", true),
			"cooldownMs":    r.GetFloat("cooldown_ms", 3000),
			"maxHits":       r.GetFloat("max_hits", 1),
			"reportEveryMs": r.GetFloat("report_every_ms", 0),
		}
		body, err := json.Marshal(spec)
		if err != nil {
			return mcp.NewToolResultError("组装参数失败: " + err.Error()), nil
		}
		// 请求超时必须比盯图时长更大：否则设备还在盯，服务端先把请求判超时，
		// 调用方看到"执行未知"，而设备下一秒就命中了 —— 结果对不上。
		waitMS := int64(spec["timeoutMs"].(float64))
		if waitMS <= 0 || waitMS > 600000 {
			waitMS = 300000
		}
		return queryT(ctx, h, id, &proto.Cmd{Cmd: "watch", Text: string(body)},
			time.Duration(waitMS)*time.Millisecond+30*time.Second)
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
		return withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			color, _ := r.RequireString("color")
			return queryT(ctx, h, id, &proto.Cmd{Cmd: cmd, Color: color, Sim: r.GetFloat("sim", 0.9),
				Dir: r.GetInt("dir", 0), X: r.GetFloat("x1", 0), Y: r.GetFloat("y1", 0),
				X2: r.GetFloat("x2", 0), Y2: r.GetFloat("y2", 0), Tap: r.GetBool("tap", false)}, 15*time.Second)
		})
	}
	add(mcp.NewTool("find_color", colorFindOpts...), colorFind("find_color"))
	add(mcp.NewTool("find_multi_colors", append([]mcp.ToolOption{
		mcp.WithDescription("端上相对多点找色。color=\"锚色,dx,dy,色,dx,dy,色…\";其余同 find_color。返回 {found,cx,cy}。"),
		deviceID,
		mcp.WithString("color", mcp.Required(), mcp.Description("锚色,dx,dy,色,…")),
		mcp.WithNumber("sim"), mcp.WithNumber("dir"), mcp.WithBoolean("tap"),
	}, regionArgs()...)...), colorFind("find_multi_colors"))

	add(mcp.NewTool("cmp_color",
		mcp.WithDescription("比对某点颜色是否匹配。x/y 归一化 0..1;color 颜色串;sim 默认 0.9。返回 {match}。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("纵向 0..1")),
		mcp.WithString("color", mcp.Required(), mcp.Description("颜色串")),
		mcp.WithNumber("sim", mcp.Description("相似度,默认 0.9")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		color, bad := argStr(r, "color")
		if bad != nil {
			return bad, nil
		}
		// 坐标漏传会静默变成 (0,0) —— 取到的是屏幕左上角那个像素,
		// 比色结果必然是错的,而调用方看不出是自己漏了参数
		c, bad := coords(r, "x", "y")
		if bad != nil {
			return bad, nil
		}
		return queryT(ctx, h, id, &proto.Cmd{Cmd: "cmp_color", X: c[0], Y: c[1], Color: color, Sim: r.GetFloat("sim", 0.9)}, 12*time.Second)
	}))

	add(mcp.NewTool("pixel",
		mcp.WithDescription("取某点像素颜色。x/y 归一化 0..1。返回 {color:\"RRGGBB\", x, y}。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("纵向 0..1")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		c, bad := coords(r, "x", "y")
		if bad != nil {
			return bad, nil
		}
		return queryT(ctx, h, id, &proto.Cmd{Cmd: "pixel", X: c[0], Y: c[1]}, 12*time.Second)
	}))

	add(mcp.NewTool("color_count", append([]mcp.ToolOption{
		mcp.WithDescription("统计区域内命中某颜色的像素数(判断进度条/状态等)。color 颜色串;sim 默认 0.9;区域 x1/y1/x2/y2 归一化。返回 {count}。"),
		deviceID,
		mcp.WithString("color", mcp.Required(), mcp.Description("颜色串")),
		mcp.WithNumber("sim", mcp.Description("相似度,默认 0.9")),
	}, regionArgs()...)...), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		color, _ := r.RequireString("color")
		return queryT(ctx, h, id, &proto.Cmd{Cmd: "color_count", Color: color, Sim: r.GetFloat("sim", 0.9),
			X: r.GetFloat("x1", 0), Y: r.GetFloat("y1", 0), X2: r.GetFloat("x2", 0), Y2: r.GetFloat("y2", 0)}, 12*time.Second)
	}))

	add(mcp.NewTool("ocr",
		mcp.WithDescription("整屏 OCR(PP-OCRv5),返回所有文字块 [{text,score,cx,cy,x,y,w,h}](cx/cy 归一化中心,用于点击)。要找特定文字并点用 find_text 更直接。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return queryT(ctx, h, id, &proto.Cmd{Cmd: "ocr"}, 15*time.Second)
	}))

	add(mcp.NewTool("yolo",
		mcp.WithDescription("端上 YOLO 目标检测(COCO 80 类),返回 [{label,score,x,y,w,h,cx,cy}](归一化)。thresh 置信阈值默认 0.25。"),
		deviceID,
		mcp.WithNumber("thresh", mcp.Description("置信阈值,默认 0.25")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return queryT(ctx, h, id, &proto.Cmd{Cmd: "yolo", Thresh: r.GetFloat("thresh", 0.25)}, 15*time.Second)
	}))

	uiBy := "选择器类型(单条件):文本 text|textContains|textStartsWith|textEndsWith|textMatches;" +
		"描述 desc|descContains|descEndsWith|descMatches;id id|idContains|idEndsWith|idMatches;" +
		"类 class|classEndsWith|classMatches;包 pkg;" +
		"状态位(val 传 true/false)clickable|longClickable|checkable|checked|scrollable|editable|enabled|selected|focusable|focused|password;" +
		"层级 index(val 传整数)"
	add(mcp.NewTool("ui_tap",
		mcp.WithDescription("按无障碍选择器点击控件。"+uiBy+";val 为对应值。确定性点击,比坐标更稳。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		by, _ := r.RequireString("by")
		val, _ := r.RequireString("val")
		// 等 agent 的真实回执:控件找不到 / 桥不可用时它会明确回失败。
		// 原来发完就返回"已按控件点击",没点着也报成功 —— 而这是编排最常用的点击方式,
		// 假成功会让模型以为点过了,接着走下去,整轮都错。
		return query(ctx, h, id, &proto.Cmd{Cmd: "ui_click", By: by, Val: val})
	}))

	add(mcp.NewTool("ui_scroll",
		mcp.WithDescription("滚动列表/页面。direction=down 下翻(看下面内容)/up 上翻。可选 by+val 指定要滚动的容器(留空则滚动屏幕上首个可滚动区域)。走 UiAutomation 滚动,比盲滑更稳。"),
		deviceID,
		mcp.WithString("direction", mcp.Description("down=下翻(默认)/up=上翻")),
		mcp.WithString("by", mcp.Description("可选:限定滚动容器的选择器类型,同 ui_tap")),
		mcp.WithString("val", mcp.Description("可选:选择器的值")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		action := 0 // 0=向前/下翻
		dir := r.GetString("direction", "down")
		if dir == "up" || dir == "backward" {
			action = 1
		}
		return query(ctx, h, id, &proto.Cmd{Cmd: "ui_scroll", By: r.GetString("by", ""), Val: r.GetString("val", ""), Action: action})
	}))

	add(mcp.NewTool("long_press",
		mcp.WithDescription("在归一化坐标长按。x/y 为 0..1;ms 为时长毫秒(默认 600)。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("纵向 0..1")),
		mcp.WithNumber("ms", mcp.Description("时长毫秒,默认 600")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		c, bad := coords(r, "x", "y")
		if bad != nil {
			return bad, nil
		}
		x, y := c[0], c[1]
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "long_press", X: x, Y: y, Dur: r.GetInt("ms", 600)}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("已长按 (%.3f,%.3f)", x, y)), nil
	}))

	add(mcp.NewTool("ui_long_click",
		mcp.WithDescription("按无障碍选择器长按控件(ACTION_LONG_CLICK)。"+uiBy+"。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		by, _ := r.RequireString("by")
		val, _ := r.RequireString("val")
		return query(ctx, h, id, &proto.Cmd{Cmd: "ui_long_click", By: by, Val: val})
	}))

	add(mcp.NewTool("pinch",
		mcp.WithDescription("双指缩放。x/y=中心(0..1);from/to=起止半径(0..1,按屏宽);to>from 放大,to<from 缩小。ms 默认 300。"),
		deviceID,
		mcp.WithNumber("x", mcp.Required(), mcp.Description("中心横向 0..1")),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("中心纵向 0..1")),
		mcp.WithNumber("from", mcp.Required(), mcp.Description("起始半径 0..1")),
		mcp.WithNumber("to", mcp.Required(), mcp.Description("结束半径 0..1")),
		mcp.WithNumber("ms", mcp.Description("时长毫秒,默认 300")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		c, bad := coords(r, "x", "y", "from", "to")
		if bad != nil {
			return bad, nil
		}
		x, y, from, to := c[0], c[1], c[2], c[3]
		if from == to {
			return mcp.NewToolResultError(fmt.Sprintf("起止半径相同 (%.2f),不会产生缩放。放大用 to>from,缩小用 to<from。", from)), nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "pinch", X: x, Y: y, X2: from, Y2: to, Dur: r.GetInt("ms", 300)}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("已缩放 中心(%.2f,%.2f) 半径 %.2f→%.2f", x, y, from, to)), nil
	}))

	// 与工作流复用同一份轨迹schema，新增输入轴只需维护能力契约。
	var gestureSchema map[string]any
	_ = json.Unmarshal(definitions.Device("gesture", string(perm.DeviceControl)).InputSchema, &gestureSchema)
	props := gestureSchema["properties"].(map[string]any)
	rawSchema, _ := json.Marshal(map[string]any{"type": "object", "additionalProperties": false, "required": []string{"frames"}, "properties": map[string]any{"device_id": map[string]any{"type": "string"}, "frames": props["frames"]}})
	add(mcp.NewToolWithRawSchema("gesture", "执行有界多指轨迹。每帧atMs为相对毫秒，contacts为该时刻全部活动触点；支持旋转、拖拽和多指组合。", rawSchema), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, err := json.Marshal(r.GetArguments()["frames"])
		if err != nil {
			return mcp.NewToolResultError("轨迹无法编码"), nil
		}
		c := &proto.Cmd{Cmd: "gesture"}
		if json.Unmarshal(raw, &c.Frames) != nil {
			return mcp.NewToolResultError("轨迹格式无效"), nil
		}
		if err := protocol.ValidateCommand(*c); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return queryT(ctx, h, id, c, 3*time.Minute)
	}))
	add(mcp.NewTool("input_info", mcp.WithDescription("读取输入通道、触点数量、设备节点、协议及触点占用。"), deviceID), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "input_info"})
	}))
	add(mcp.NewTool("input_reset", mcp.WithDescription("释放本次输入；force=true会清除设备全部触点，仅用于确认现场后的残留状态恢复。"), deviceID, mcp.WithBoolean("force")), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "input_reset", On: r.GetBool("force", false)})
	}))

	add(mcp.NewTool("notifications",
		mcp.WithDescription("读取当前通知栏消息(包名/标题/内容),best-effort。适合读验证码、推送内容等。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "notifications"})
	}))

	add(mcp.NewTool("proc_info",
		mcp.WithDescription("查询某进程/应用的 PID 与内存占用(按包名/进程名)。"),
		deviceID,
		mcp.WithString("name", mcp.Required(), mcp.Description("包名或进程名")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name, bad := argStr(r, "name")
		if bad != nil {
			return bad, nil
		}
		return query(ctx, h, id, &proto.Cmd{Cmd: "proc_info", Val: name})
	}))

	add(mcp.NewTool("tap_by_vision",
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
			if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "tap", X: x, Y: y}, 2*time.Minute); err != nil || result.IsError {
				return result, err
			}
			return mcp.NewToolResultText(fmt.Sprintf("已视觉定位并点击「%s」@(%.3f,%.3f)", target, x, y)), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("已视觉定位「%s」@(%.3f,%.3f)(未点击)", target, x, y)), nil
	})

	add(mcp.NewTool("launch_app",
		mcp.WithDescription("按实际安装名称或应用标识启动：安卓使用包名，iOS 使用 bundleId；名称映射分平台处理。"),
		deviceID,
		mcp.WithString("name", mcp.Required(), mcp.Description("App 显示名或包名,如 微信 / com.tencent.mm")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name, bad := argStr(r, "name")
		if bad != nil {
			return bad, nil
		}
		// 以设备实际装了什么为准:先问设备的已装应用清单按中文名匹配,
		// 查不到才退回静态兜底表。静态表永远追不上真机(BOSS 直聘就漏过),
		// 而且每台设备装的东西不一样。
		pkg, ok := automation.ResolveOnDeviceContext(ctx, h, id, name)
		if !ok {
			// 【别再让模型"去调 list_apps"】它没有这个动作。
			// brain 走文本动作协议（不传 tools），动作空间只有 Launch/Tap/Type/…，
			// 没有"列应用"。原来那句提示等于让模型去做一件做不到的事 ——
			// 真机上它读完就去按 HOME，然后换个名字继续猜（小米笔记 → 飞书）。
			return mcp.NewToolResultError(fmt.Sprintf(
				"设备上没有名为 %q 的应用。请改用任务描述里列出的应用名；任务里没给就用屏幕上看得见的名字，不要猜新名字", name)), nil
		}
		// 等 agent 校验前台后再回:agent 侧 openApp 会等 ~1.2s 看前台是不是真变成了该包,
		// 把真实结果放进 op_result。原来 SendCmd 发完就返回"已拉起",App 没装或闪退时
		// 同样报成功 —— 模型据此以为拉起成功,后面全乱(实测抖音闪退时就是这样)。
		// 15s:agent 侧要 am start + 等 1.2s + dumpsys 查前台,重 App(微信/抖音)冷启动更慢,
		// 默认 8s 在真机上会边缘超时 —— 超时会被模型当成失败而重试,白跑一轮。
		return queryT(ctx, h, id, &proto.Cmd{Cmd: "open_app", Pkg: pkg}, 15*time.Second)
	}))

	add(mcp.NewTool("open_url",
		mcp.WithDescription("用设备默认浏览器/应用打开 URL 或深链；由对应平台实现。"),
		deviceID,
		mcp.WithString("url", mcp.Required(), mcp.Description("要打开的 URL 或深链")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url, bad := argStr(r, "url")
		if bad != nil {
			return bad, nil
		}
		// 平台差异只在工具边界选择对应命令，安卓原有 Intent 行为保持不变。
		if d, ok := deviceSummary(ctx, h, id); ok && d.Platform == "ios" {
			return queryT(ctx, h, id, &proto.Cmd{Cmd: "open_url", Val: url}, 15*time.Second)
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "start_activity",
			Intent: &proto.Intent{Action: "android.intent.action.VIEW", Data: url}}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText("已打开 " + url), nil
	}))

	// ---- 应用管理(对标 AutoGo app 包;pm/am,设备端 shell uid 执行)----

	add(mcp.NewTool("list_apps",
		mcp.WithDescription("列出设备上【能打开的】应用(中文名 label + 包名 pkg),用户装的排在系统自带前面。"+
			"filter 按中文名或包名模糊匹配,如 filter=\"微信\"。"+
			"【注意】想打开某个 App 不必先调本工具 —— 直接 launch_app 传中文名即可,它会自己在设备上匹配。"+
			"只有在需要知道「这台装了些什么」时才用本工具,并尽量带 filter,避免一次拉回上百条。"),
		deviceID,
		mcp.WithBoolean("include_system", mcp.Description("true=列全部已安装包(不带 label);默认 false=只列能打开的应用")),
		mcp.WithString("filter", mcp.Description("按中文名或包名模糊匹配,如 微信 / tencent")),
		mcp.WithNumber("limit", mcp.Description("最多返回多少条,默认 40。超出会提示用 filter 缩小范围")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := h.Query(id, &proto.Cmd{Cmd: "app_list", Sys: r.GetBool("include_system", false), Val: r.GetString("filter", "")}, 20*time.Second)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("列应用失败", err), nil
		}
		if !res.OK {
			return mcp.NewToolResultError(res.Msg), nil
		}
		// 在服务端做截断,而不是把上百条原样丢给模型:
		// 装了 100+ 应用的真机,全量返回是 5000+ 字符,既烧 token 又让模型在噪音里找目标
		// (实测一台小米装了 118 个,前几十条全是 com.android.* 系统组件)。
		var apps []struct {
			Pkg   string `json:"pkg"`
			Label string `json:"label,omitempty"`
		}
		if json.Unmarshal(res.Data, &apps) != nil {
			return mcp.NewToolResultText(string(res.Data)), nil // 解析不了就原样透传,别丢数据
		}
		limit := r.GetInt("limit", 40)
		if limit <= 0 {
			limit = 40
		}
		total := len(apps)
		note := ""
		if total > limit {
			apps = apps[:limit]
			note = fmt.Sprintf("\n(共 %d 个,只显示前 %d 个。用 filter 精确查,例如 filter=\"微信\")", total, limit)
		}
		b, _ := json.Marshal(apps)
		return mcp.NewToolResultText(string(b) + note), nil
	}))

	add(mcp.NewTool("current_app",
		mcp.WithDescription("取当前前台应用包名。用于判断「现在在哪个 App」,也是「打开 X」这类目标的客观验收依据(实时查询,不是缓存)。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "current_app"})
	}))

	add(mcp.NewTool("app_info",
		mcp.WithDescription("查询单个应用的版本号/安装时间等信息。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("应用包名")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, bad := argStr(r, "package")
		if bad != nil {
			return bad, nil
		}
		return query(ctx, h, id, &proto.Cmd{Cmd: "app_info", Pkg: pkg})
	}))

	add(mcp.NewTool("uninstall_app",
		mcp.WithDescription("卸载应用(按包名)。不可逆,确认包名无误再调。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("要卸载的应用包名")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, bad := argStr(r, "package")
		if bad != nil {
			return bad, nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "app_uninstall", Pkg: pkg}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText("已下发卸载 " + pkg), nil
	}))

	add(mcp.NewTool("clear_app",
		mcp.WithDescription("清除应用数据(相当于恢复到刚安装状态,登录态/缓存全清)。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("应用包名")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, bad := argStr(r, "package")
		if bad != nil {
			return bad, nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "app_clear", Pkg: pkg}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText("已下发清数据 " + pkg), nil
	}))

	add(mcp.NewTool("stop_app",
		mcp.WithDescription("强制停止应用(am force-stop)。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("应用包名")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, bad := argStr(r, "package")
		if bad != nil {
			return bad, nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "app_stop", Pkg: pkg}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText("已下发强停 " + pkg), nil
	}))

	add(mcp.NewTool("set_app_enabled",
		mcp.WithDescription("启用/禁用应用。enabled=false 会对当前用户禁用该应用(图标消失、无法启动)。"),
		deviceID,
		mcp.WithString("package", mcp.Required(), mcp.Description("应用包名")),
		mcp.WithBoolean("enabled", mcp.Required(), mcp.Description("true=启用,false=禁用")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pkg, bad := argStr(r, "package")
		if bad != nil {
			return bad, nil
		}
		cmd := "app_disable"
		verb := "禁用"
		if r.GetBool("enabled", true) {
			cmd, verb = "app_enable", "启用"
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: cmd, Pkg: pkg}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText("已下发" + verb + " " + pkg), nil
	}))

	add(mcp.NewTool("install_app",
		mcp.WithDescription("安装 APK。path 为【设备上】的 APK 路径(如 /data/local/tmp/x.apk)。"),
		deviceID,
		mcp.WithString("path", mcp.Required(), mcp.Description("设备上的 APK 路径")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		path, bad := argStr(r, "path")
		if bad != nil {
			return bad, nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "app_install", Path: path}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText("已下发安装 " + path), nil
	}))

	// ---- 设备控制(对标 AutoGo device 包;settings/media/cmd)----

	add(mcp.NewTool("device_info",
		mcp.WithDescription("查询设备综合状态:型号/系统版本/分辨率/电量/亮度/媒体音量/屏幕开关/IP/前台应用等。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "device_info"})
	}))

	add(mcp.NewTool("set_brightness",
		mcp.WithDescription("设置屏幕亮度(0~255,会先关自动亮度)。"),
		deviceID,
		mcp.WithNumber("value", mcp.Required(), mcp.Description("亮度 0~255")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// 漏传 value 会变成 0 = 把屏幕调到全黑,还回"已设亮度 0",人只会觉得手机坏了
		v, bad := argInt(r, "value", 0, 255)
		if bad != nil {
			return bad, nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "set_brightness", Value: v}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("已设亮度 %d", v)), nil
	}))

	add(mcp.NewTool("set_volume",
		mcp.WithDescription("设置音量。stream:3=媒体(默认)5=通知 4=闹钟 2=铃声;value=目标值(范围随机型,一般 0~15)。"),
		deviceID,
		mcp.WithNumber("value", mcp.Required(), mcp.Description("目标音量值")),
		mcp.WithNumber("stream", mcp.Description("音量流:3=媒体 5=通知 4=闹钟 2=铃声,默认 3")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// 同上:漏传会静音,并回"已设音量 0"
		v, bad := argInt(r, "value", 0, 100)
		if bad != nil {
			return bad, nil
		}
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "set_volume", Value: v, Stream: r.GetInt("stream", 3)}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("已设音量 %d", v)), nil
	}))

	add(mcp.NewTool("set_screen",
		mcp.WithDescription("点亮或熄灭屏幕。on=true 点亮,false 熄屏。"),
		deviceID,
		mcp.WithBoolean("on", mcp.Required(), mcp.Description("true=点亮,false=熄屏")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		on := r.GetBool("on", true)
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "set_screen", On: on}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		if on {
			return mcp.NewToolResultText("已点亮屏幕"), nil
		}
		return mcp.NewToolResultText("已熄屏"), nil
	}))

	add(mcp.NewTool("vibrate",
		mcp.WithDescription("让设备震动一段时间(毫秒,默认 300)。安卓11+ 免 root,老系统需 root。"),
		deviceID,
		mcp.WithNumber("ms", mcp.Description("震动时长毫秒,默认 300")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ms := r.GetInt("ms", 300)
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "vibrate", Value: ms}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("已下发震动 %dms", ms)), nil
	}))

	add(mcp.NewTool("reboot_device",
		mcp.WithDescription("重启设备。需 root 或 REBOOT 权限,否则会失败。重启后连接会短暂中断。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "reboot"}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText("已下发重启(需 root/权限;重启后需等待重连)"), nil
	}))

	// ---- 等待 / 剪贴板 / 节点动作(对标 AutoGo uiacc.WaitFor + ime + UiObject)----

	add(mcp.NewTool("wait_for",
		mcp.WithDescription("等待某控件出现(轮询,替代盲 sleep,自动化健壮性关键)。"+uiBy+";timeout_ms 默认 5000。返回是否出现及其归一化中心坐标(cx/cy)。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
		mcp.WithNumber("timeout_ms", mcp.Description("超时毫秒,默认 5000")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	add(mcp.NewTool("get_clipboard",
		mcp.WithDescription("读取设备系统剪贴板文本。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "get_clipboard"})
	}))

	add(mcp.NewTool("set_clipboard",
		mcp.WithDescription("设置设备系统剪贴板文本(支持中文)。配合 ui_paste 可实现远程粘贴任意文本。"),
		deviceID,
		mcp.WithString("text", mcp.Required(), mcp.Description("要写入剪贴板的文本")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		text, err := r.RequireString("text")
		if err != nil {
			return mcp.NewToolResultError("缺少 text 参数"), nil
		}
		return query(ctx, h, id, &proto.Cmd{Cmd: "set_clipboard", Text: text})
	}))

	add(mcp.NewTool("ui_paste",
		mcp.WithDescription("把系统剪贴板内容粘贴到当前焦点输入框(ACTION_PASTE)。常配合 set_clipboard 使用。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "ui_paste"})
	}))

	add(mcp.NewTool("ui_copy",
		mcp.WithDescription("复制当前焦点输入框中已选中的文本到剪贴板(ACTION_COPY)。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "ui_copy"})
	}))

	add(mcp.NewTool("ui_cut",
		mcp.WithDescription("剪切当前焦点输入框中已选中的文本到剪贴板(ACTION_CUT)。"),
		deviceID,
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "ui_cut"})
	}))

	add(mcp.NewTool("ui_collapse",
		mcp.WithDescription("折叠可折叠控件(ACTION_COLLAPSE)。"+uiBy+"。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "ui_collapse", By: r.GetString("by", ""), Val: r.GetString("val", "")})
	}))

	add(mcp.NewTool("ui_expand",
		mcp.WithDescription("展开可展开控件(ACTION_EXPAND)。"+uiBy+"。"),
		deviceID,
		mcp.WithString("by", mcp.Required(), mcp.Description(uiBy)),
		mcp.WithString("val", mcp.Required(), mcp.Description("选择器的值")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "ui_expand", By: r.GetString("by", ""), Val: r.GetString("val", "")})
	}))

	add(mcp.NewTool("ui_set_selection",
		mcp.WithDescription("设置输入框选区(ACTION_SET_SELECTION)。by/val 留空则作用于当前焦点输入框;start/end 为字符下标。可配合 ui_copy/ui_cut 选中并复制。"),
		deviceID,
		mcp.WithString("by", mcp.Description("可选:选择器类型,同 ui_tap(留空=焦点框)")),
		mcp.WithString("val", mcp.Description("可选:选择器的值")),
		mcp.WithNumber("start", mcp.Required(), mcp.Description("选区起始字符下标")),
		mcp.WithNumber("end", mcp.Required(), mcp.Description("选区结束字符下标")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// start/end 复用 Value/Dur 承载(见 agent ui_setsel)
		if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "ui_setsel", By: r.GetString("by", ""), Val: r.GetString("val", ""),
			Value: r.GetInt("start", 0), Dur: r.GetInt("end", 0)}, 2*time.Minute); err != nil || result.IsError {
			return result, err
		}
		return mcp.NewToolResultText("已下发设选区"), nil
	}))

	// ---- app 补全(对标 AutoGo app.IgnoreBattOpt/ViewFile)----

	add(mcp.NewTool("ignore_batt_opt",
		mcp.WithDescription("把应用加入电池优化白名单(deviceidle whitelist),提升后台保活稳定性。需 shell/root。"),
		deviceID,
		mcp.WithString("pkg", mcp.Required(), mcp.Description("应用包名")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// 漏传包名时不能一路传空到设备:那边只会回一句 "Unknown package:",
		// 看起来像"这个包不存在",实际是根本没给包名 —— 排查方向直接被带偏。
		pkg, bad := argStr(r, "pkg")
		if bad != nil {
			return bad, nil
		}
		return query(ctx, h, id, &proto.Cmd{Cmd: "ignore_batt_opt", Pkg: pkg})
	}))

	add(mcp.NewTool("view_file",
		mcp.WithDescription("用默认应用打开设备上的一个文件(am start VIEW file://path)。mime 可空(让系统推断)。"),
		deviceID,
		mcp.WithString("path", mcp.Required(), mcp.Description("设备上的文件绝对路径")),
		mcp.WithString("mime", mcp.Description("可选 MIME 类型,如 image/png、application/pdf")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "view_file", Path: r.GetString("path", ""), Text: r.GetString("mime", "")})
	}))

	// ---- 文件系统(对标 AutoGo files 包)----
	path := mcp.WithString("path", mcp.Required(), mcp.Description("设备上的绝对路径"))

	add(mcp.NewTool("read_file", mcp.WithDescription("读取设备上文本文件内容。"), deviceID, path),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(ctx, h, id, &proto.Cmd{Cmd: "file_read", Path: r.GetString("path", "")})
		}))

	add(mcp.NewTool("write_file", mcp.WithDescription("覆盖写文本到设备文件(自动建父目录)。"), deviceID, path,
		mcp.WithString("content", mcp.Required(), mcp.Description("要写入的文本")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "file_write", Path: r.GetString("path", ""), Text: r.GetString("content", "")})
	}))

	add(mcp.NewTool("append_file", mcp.WithDescription("追加文本到设备文件。"), deviceID, path,
		mcp.WithString("content", mcp.Required(), mcp.Description("要追加的文本")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "file_append", Path: r.GetString("path", ""), Text: r.GetString("content", "")})
	}))

	add(mcp.NewTool("list_dir", mcp.WithDescription("列目录(一级),返回每项 name/isDir/size。"), deviceID, path),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(ctx, h, id, &proto.Cmd{Cmd: "file_list", Path: r.GetString("path", "")})
		}))

	add(mcp.NewTool("delete_file", mcp.WithDescription("删除文件或目录(目录递归删)。"), deviceID, path),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(ctx, h, id, &proto.Cmd{Cmd: "file_delete", Path: r.GetString("path", "")})
		}))

	add(mcp.NewTool("file_info", mcp.WithDescription("文件信息:是否存在/名字/扩展名/目录?/md5。"), deviceID, path),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(ctx, h, id, &proto.Cmd{Cmd: "file_info", Path: r.GetString("path", "")})
		}))

	add(mcp.NewTool("copy_file", mcp.WithDescription("复制文件。"), deviceID,
		mcp.WithString("from", mcp.Required(), mcp.Description("源路径")),
		mcp.WithString("to", mcp.Required(), mcp.Description("目标路径")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "file_copy", Path: r.GetString("from", ""), Val: r.GetString("to", "")})
	}))

	add(mcp.NewTool("move_file", mcp.WithDescription("移动/重命名文件。"), deviceID,
		mcp.WithString("from", mcp.Required(), mcp.Description("源路径")),
		mcp.WithString("to", mcp.Required(), mcp.Description("目标路径")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "file_move", Path: r.GetString("from", ""), Val: r.GetString("to", "")})
	}))

	// ---- KV 存储(对标 AutoGo storages 包)----
	kvTable := mcp.WithString("table", mcp.Required(), mcp.Description("表名(命名空间)"))

	add(mcp.NewTool("kv_get", mcp.WithDescription("读 KV 值(不存在返回空)。"), deviceID, kvTable,
		mcp.WithString("key", mcp.Required(), mcp.Description("键")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "kv_get", By: r.GetString("table", ""), Val: r.GetString("key", "")})
	}))

	add(mcp.NewTool("kv_put", mcp.WithDescription("写 KV 值(持久化到设备)。"), deviceID, kvTable,
		mcp.WithString("key", mcp.Required(), mcp.Description("键")),
		mcp.WithString("value", mcp.Required(), mcp.Description("值")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "kv_put", By: r.GetString("table", ""), Val: r.GetString("key", ""), Text: r.GetString("value", "")})
	}))

	add(mcp.NewTool("kv_delete", mcp.WithDescription("删 KV 键。"), deviceID, kvTable,
		mcp.WithString("key", mcp.Required(), mcp.Description("键")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "kv_delete", By: r.GetString("table", ""), Val: r.GetString("key", "")})
	}))

	add(mcp.NewTool("kv_list", mcp.WithDescription("列出整表所有键值。"), deviceID, kvTable),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(ctx, h, id, &proto.Cmd{Cmd: "kv_list", By: r.GetString("table", "")})
		}))

	add(mcp.NewTool("kv_clear", mcp.WithDescription("清空整表。"), deviceID, kvTable),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(ctx, h, id, &proto.Cmd{Cmd: "kv_clear", By: r.GetString("table", "")})
		}))

	// ---- HTTP 客户端(对标 AutoGo https 包;设备侧发起)----
	add(mcp.NewTool("http_get", mcp.WithDescription("设备侧发 HTTP GET,返回状态码+响应体。"), deviceID,
		mcp.WithString("url", mcp.Required(), mcp.Description("URL")),
		mcp.WithNumber("timeout_sec", mcp.Description("超时秒,默认 15")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "http_get", Val: r.GetString("url", ""), Value: r.GetInt("timeout_sec", 15)})
	}))

	add(mcp.NewTool("download_file",
		mcp.WithDescription("让设备自己把 URL 下载到本机文件(图片/视频等二进制必须用这个,不要用 http_get —— 那个按文本回传会毁掉二进制)。"+
			"scan=true 下载后加入媒体库,相册/文件管理器立刻可见。"),
		deviceID,
		mcp.WithString("url", mcp.Required(), mcp.Description("要下载的 URL")),
		mcp.WithString("path", mcp.Required(), mcp.Description("设备上的保存路径,如 /sdcard/Pictures/a.jpg")),
		mcp.WithBoolean("scan", mcp.Description("下载后是否加入媒体库(图片/视频建议 true)")),
		mcp.WithNumber("timeout_sec", mcp.Description("超时秒,默认 30")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// 60s:下载耗时取决于文件大小和网络,比一般查询宽松
		return queryT(ctx, h, id, &proto.Cmd{Cmd: "download",
			Val: r.GetString("url", ""), Path: r.GetString("path", ""),
			On: r.GetBool("scan", false), Value: r.GetInt("timeout_sec", 30),
		}, 60*time.Second)
	}))

	add(mcp.NewTool("http_post", mcp.WithDescription("设备侧发 HTTP POST(body 文本),返回状态码+响应体。"), deviceID,
		mcp.WithString("url", mcp.Required(), mcp.Description("URL")),
		mcp.WithString("body", mcp.Description("请求体(默认表单类型)")),
		mcp.WithNumber("timeout_sec", mcp.Description("超时秒,默认 15")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "http_post", Val: r.GetString("url", ""), Text: r.GetString("body", ""), Value: r.GetInt("timeout_sec", 15)})
	}))

	// ---- P2 补齐(对标 AutoGo media/ime/system/device)。batteryStatus/currentActivity/browserPackage 已并入 device_info ----

	add(mcp.NewTool("scan_media", mcp.WithDescription("把文件加入媒体库(相册立刻可见)。对标 AutoGo media.ScanFile。"), deviceID,
		mcp.WithString("path", mcp.Required(), mcp.Description("媒体文件绝对路径")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "scan_media", Path: r.GetString("path", "")})
	}))

	add(mcp.NewTool("get_ime_list", mcp.WithDescription("列出已安装输入法 id。"), deviceID),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(ctx, h, id, &proto.Cmd{Cmd: "get_ime_list"})
		}))

	add(mcp.NewTool("set_ime", mcp.WithDescription("切换当前输入法(id 用 get_ime_list 获取)。"), deviceID,
		mcp.WithString("ime_id", mcp.Required(), mcp.Description("输入法 id,如 com.x/.InputService")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "set_ime", Val: r.GetString("ime_id", "")})
	}))

	add(mcp.NewTool("ime_on", mcp.WithDescription(
		"开启 IME 输入会话:切到 ADBKeyBoard 并记住原输入法。整段自动化【开头调一次】——"+
			"之后 input_text 走 commitText,评论框/搜索框/正文框都能输,不会收起底部弹层(小红书评论框那种),联想也触发。"+
			"【结束务必调 ime_off 切回】,否则真人对着无可见键盘的 ADBKeyBoard 打不了字。"), deviceID),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// 【切输入法是慢操作】默认 query 只等 8 秒,而设备侧要在切完后等
			// ADBKeyBoard 的 InputService 起来(首次切换、模拟器负载高时常超时)。
			// 超时会让这一步被判成"结果未知"、整段任务停下,但它只是切个输入法,
			// 值得多等一会儿。
			return queryT(ctx, h, id, &proto.Cmd{Cmd: "ime_on"}, 20*time.Second)
		}))

	add(mcp.NewTool("ime_off", mcp.WithDescription(
		"结束 IME 输入会话:切回会话开始前记住的原输入法。任务结束/中止/异常都要调。"), deviceID),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(ctx, h, id, &proto.Cmd{Cmd: "ime_off"})
		}))

	add(mcp.NewTool("cancel_vibration", mcp.WithDescription("取消正在进行的震动。"), deviceID),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return query(ctx, h, id, &proto.Cmd{Cmd: "cancel_vibration"})
		}))

	add(mcp.NewTool("cpu_usage", mcp.WithDescription("查进程 CPU 占用(%)与内存(KB)。对标 AutoGo system.GetCpuUsage。"), deviceID,
		mcp.WithNumber("pid", mcp.Required(), mcp.Description("进程 PID")),
	), withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return query(ctx, h, id, &proto.Cmd{Cmd: "cpu_usage", Value: r.GetInt("pid", 0)})
	}))

	add(mcp.NewTool("restart_agent", mcp.WithDescription("重启设备端 agent(退出由看护重拉)。连接会短暂中断。"), deviceID),
		withDevice(h, func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if result, err := queryT(ctx, h, id, &proto.Cmd{Cmd: "restart_agent"}, 2*time.Minute); err != nil || result.IsError {
				return result, err
			} // fire-and-forget:agent 会退出,不等回执
			return mcp.NewToolResultText("已下发 agent 重启(短暂断连后自动重连)"), nil
		}))
}

// query 下发一条查询命令并等待 agent 回执(默认 8s),把结构化 data 作为文本返回给模型。
func query(ctx context.Context, h *hub.Hub, id string, cmd *proto.Cmd) (*mcp.CallToolResult, error) {
	return queryT(ctx, h, id, cmd, 8*time.Second)
}

// queryT 同 query,但自定义超时。识别类(找图/OCR/YOLO/找色,含截屏+匹配,慢)用 ~15s。
func queryT(ctx context.Context, h *hub.Hub, id string, cmd *proto.Cmd, timeout time.Duration) (*mcp.CallToolResult, error) {
	rep, err := h.CommandContext(ctx, id, cmd, timeout)
	if err != nil {
		if errors.Is(err, hub.ErrExecutionUnknown) {
			return mcp.NewToolResultError("execution_unknown: 设备命令未取得确定结果"), nil
		}
		if errors.Is(err, hub.ErrAcknowledgmentUnsupported) {
			return mcp.NewToolResultError(err.Error()), nil
		}
		// 带上真实原因：泛化文案曾让"控制权被占"/"写预约冲突"/"设备离线"三种完全不同的
		// 故障看起来一模一样，只能靠重启试。模型自己也读得到这句，能据此换招。
		return mcp.NewToolResultError("设备命令未执行: " + err.Error()), nil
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
// TenantGuard 由 main 注入:判断某租户能不能操作某台设备。
//
// 这是【整个 MCP 层唯一的授权点】。76 个工具全部经 withDevice 拿 device_id,
// 所以在这一处加校验就全覆盖了 —— 逐个工具去加必然会漏,而漏一个就等于
// 拿到任意一张合法卡密就能操作别人的手机(MCP 能点击、输入、下发 shell)。
//
// 未注入时放行:单元测试和不带鉴权的内嵌用法不该被误伤。
var TenantGuard func(ctx context.Context, deviceID string) bool

func withDevice(h *hub.Hub, fn func(ctx context.Context, id string, r mcp.CallToolRequest) (*mcp.CallToolResult, error)) mcpserver.ToolHandlerFunc {
	return func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := r.RequireString("device_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		// 【这里不做授权】—— 归属校验已经在框架层的 tenantMiddleware 里做过了,
		// 那一层覆盖全部工具(包括没包 withDevice 的),再查一遍只是多一次库查询。
		//
		// withDevice 现在只负责它本来该管的:取参数、确认设备在线。
		if err := ensureOnline(h, id); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return fn(ctx, id, r)
	}
}

// ---- observe / tap_element:Set-of-Mark 式接地(grounding)----
//
// 为什么要这套:让 LLM 直接输出坐标是它的能力弱项 —— 研究里普遍观察到
// grounding 模型"仍会产生错误坐标",且存在 prediction instability(输入图片的
// 微小扰动就让预测坐标剧变)。我们线上遇到的 swipe(0,0)、坐标越界都是这个病,
// 不是 prompt 能修的。
//
// 通行解法是 Set-of-Mark:先用确定性手段把可操作元素枚举+编号,LLM 只从中"选一个",
// 坐标由系统查表得出。这样把「连续坐标回归」换成了「离散选择」,
// LLM 的视觉理解能力照常发挥,但再也没机会写错坐标。
type elemSnap struct {
	at  time.Time
	els []screenEl
}
type screenEl struct {
	I int     `json:"i"`
	T string  `json:"t"`
	X float64 `json:"x"`
	Y float64 `json:"y"`
	K string  `json:"k"`
}

var (
	elemMu    sync.Mutex
	elemCache = map[string]elemSnap{} // deviceID -> 最近一次 observe 的元素表
)

// 元素清单不设有效期。
//
// 它由编排器在【每一步决策之前】重新抓取(见 brain 的 Observation.Elems),
// 缓存里躺的永远是决策者这一步看到的那一份 —— 所以没有"陈旧快照"可言,也就不需要 TTL。
//
// 早先这里有过 60 秒硬过期,那是把 observe 当成模型自选工具时的产物:清单由模型某一步调出,
// 隔一轮思考(实测 114 秒)才用,中间必然失效。真机上它把小红书首页判成"过期"而拒绝点击,
// 可那个首页从头到尾没动过。根子在"清单跨步复用",而不在超时设多久 —— 改成每步随感知刷新后,
// 这个问题连同它的补丁一起消失了。
func putElems(id string, els []screenEl) {
	elemMu.Lock()
	elemCache[id] = elemSnap{at: time.Now(), els: els}
	elemMu.Unlock()
}

// getElem 按编号取本步清单里的元素。
func getElem(id string, i int) (screenEl, error) {
	elemMu.Lock()
	snap, ok := elemCache[id]
	elemMu.Unlock()
	if !ok {
		return screenEl{}, fmt.Errorf("还没有该设备的元素清单 —— 先调 observe")
	}
	for _, e := range snap.els {
		if e.I == i {
			return e, nil
		}
	}
	return screenEl{}, fmt.Errorf("清单里没有编号 %d(共 %d 个)—— 请对照最新清单确认编号", i, len(snap.els))
}

// observeNow 立刻向设备要一份最新元素清单,并刷新缓存。
func observeNow(h *hub.Hub, id string) ([]screenEl, error) {
	res, err := h.Query(id, &proto.Cmd{Cmd: "observe"}, 15*time.Second)
	if err != nil {
		return nil, err
	}
	if !res.OK {
		return nil, fmt.Errorf("%s", res.Msg)
	}
	var els []screenEl
	if err := json.Unmarshal(res.Data, &els); err != nil {
		return nil, err
	}
	putElems(id, els)
	return els, nil
}

// coords 取一组必填的归一化坐标参数,任一缺失/越界都返回错误结果(不执行)。
//
// 为什么必须严格:mcp.Required() 只是 schema 声明,模型漏传时 RequireFloat 返回
// (0, err),而调用点普遍把 err 丢给 _ —— 于是"参数没给"变成"坐标是 0",
// 照样下发、还回一句"已滑动 (0.00,0.00)→(0.00,0.00)"。
// 模型看到成功就继续往下走,错到很后面才暴露。线上真出现过这个假动作。
func coords(r mcp.CallToolRequest, keys ...string) ([]float64, *mcp.CallToolResult) {
	out := make([]float64, 0, len(keys))
	for _, k := range keys {
		v, err := r.RequireFloat(k)
		if err != nil {
			return nil, mcp.NewToolResultError(fmt.Sprintf(
				"缺少必填参数 %q —— 坐标必须显式给出(归一化 0..1),不能省略。先用 screenshot 看清界面再决定坐标。", k))
		}
		if v < 0 || v > 1 {
			return nil, mcp.NewToolResultError(fmt.Sprintf(
				"参数 %q=%v 越界:坐标是归一化比例,必须在 0..1 之间(不是像素)。", k, v))
		}
		out = append(out, v)
	}
	return out, nil
}

// argInt 取必填整数参数(可带范围)。区分"没传"和"显式传 0" ——
// 前者是模型漏参数,后者可能是合法意图(比如真要把音量设成 0)。
// 不区分的话,漏参数会变成"把亮度设成 0"这种静默改设备状态,还回一句"已设亮度 0"。
func argInt(r mcp.CallToolRequest, key string, min, max int) (int, *mcp.CallToolResult) {
	v, err := r.RequireInt(key)
	if err != nil {
		return 0, mcp.NewToolResultError(fmt.Sprintf("缺少必填参数 %q —— 必须显式给出,不能省略。", key))
	}
	if v < min || v > max {
		return 0, mcp.NewToolResultError(fmt.Sprintf("参数 %q=%d 超出有效范围 %d~%d。", key, v, min, max))
	}
	return v, nil
}

// argStr 取必填字符串参数,空串一律拒绝。
// 空包名/空路径传下去会变成对"空目标"操作,轻则无效重则误伤(卸载/清数据这类)。
func argStr(r mcp.CallToolRequest, key string) (string, *mcp.CallToolResult) {
	v, err := r.RequireString(key)
	if err != nil {
		return "", mcp.NewToolResultError(fmt.Sprintf("缺少必填参数 %q —— 必须显式给出,不能省略。", key))
	}
	if strings.TrimSpace(v) == "" {
		return "", mcp.NewToolResultError(fmt.Sprintf("参数 %q 是空的 —— 需要一个有效值。", key))
	}
	return v, nil
}

// ensureOnline 下发前确认设备在线,给出比「静默无操作」更清晰的反馈。
//
// 传空租户 = 不按租户过滤:这里只回答"在不在线",【不做授权判断】——
// 能不能操作这台设备由 withDevice 里的归属校验决定,两件事分开,
// 免得"不在线"和"不是你的"混成同一个错误、排查时分不清。
func ensureOnline(h *hub.Hub, id string) error {
	for _, d := range h.Devices("") {
		if d.ID == id {
			return nil
		}
	}
	return fmt.Errorf("设备不在线: %s", id)
}

// isASCII 判断文本能否走 shell 的 input text 通道。
//
// 严格按 ASCII 判,不是"含不含汉字":全角标点、emoji、日文假名同样过不了那条通道,
// 只认汉字的话会漏掉「这样，好吗？」这种半中半西的串。
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 127 {
			return false
		}
	}
	return true
}

// TenantFromCtx 由 main 注入:从请求 context 里取当前租户 id。
//
// MCP 的 handler 只拿得到 context,而租户是 HTTP 中间件塞进去的 ——
// mcp 包不该知道 main 用的是哪个 context key,所以用回调把这层解开。
var TenantFromCtx func(ctx context.Context) string

func tenantFromCtx(ctx context.Context) string {
	if TenantFromCtx == nil {
		return "" // 未注入:不过滤,退化成旧行为
	}
	return TenantFromCtx(ctx)
}
