package mcp

import (
	"sort"
	"strings"
)

// canonicalToolset 把顺序、大小写和重复组名归一化，避免任意查询串撑大缓存。
func canonicalToolset(query string) string {
	groups := wantedGroups(query)
	names := make([]string, 0, len(groups))
	for group := range groups {
		names = append(names, group)
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

// 工具集分组 —— 治「工具过载」。
//
// 实测基线:全量 76 个工具的 tools/list 是 43,018 字节、schema 36,221 字符,
// 约 16,500 token,而且**每一轮决策都要重发一遍**。业界对这个问题的结论很一致:
// 接入 MCP 平均让 LLM 效果下降约 9.5%,主因是上下文被工具定义吃掉 + 注意力被稀释
// ("lost in the middle");而「8 个对口工具的 agent 几乎全面胜过 80 个通用工具的 agent」。
// MCP 官方客户端最佳实践也写着:工具定义超过上下文 1%~5% 就该改。
//
// 这里不搞编译期写死,按名字分组、运行时按 URL 参数 ?tools= 组合,
// 于是同一个服务端能同时服务「精简的 brain」和「要全量的外部宿主」。
// 新增工具默认落进 device 组(见 allowTool),不会因为忘记归类而消失。

// 各组成员。同一个工具可以属于多个组(如 observe 既在 core 也在 sense)。
// 只列组名到工具名的映射,注册顺序仍由 registerTools 决定。
var toolGroups = map[string][]string{
	"tools": {"list_capabilities", "invoke_tool", "get_operation"},
	// 感知:编排器每步自己调,拿 ground truth。这些【不进模型的选项】
	// (brain 侧由 perceptionTools 过滤),所以不占决策时的注意力,可以放心常驻。
	"sense": {"screenshot", "ui_dump", "observe", "current_app"},
	// 动作:模型真正要从中挑一个的。手机上的人类操作本来就这么几种:
	// 开 App、点、写、按键、滑、按文字点、开链接。
	//
	// tap / long_press(按坐标)必须在这儿,虽然「编号版」tap_element 已经在了:
	// 这组当初是照着"不让模型自己算坐标"设计的,只给了编号版。而 autoglm-phone
	// 是拿坐标训出来的,协议里 Tap 就是 element=[x,y] —— 真机上它第一次点搜索按钮
	// 就报 `tool 'tap' not found`,整个任务卡死在第 2 步。
	// 两个都留着:通用模型走 tap_element,phone 走 tap,由 actproto 按协议选。
	//
	// 组大小不再是负担 —— brain 走文本协议,压根不把工具定义发给模型
	// (见 bridge.go 顶部),这里只决定"允许 brain 调哪些",不占决策上下文。
	"act": {
		"launch_app", "tap_element", "long_press_element", "input_text", "press_key", "swipe",
		"find_text", "open_url",
		"tap", "long_press",
		// 会话式 IME:编排器在任务首尾自动调 ime_on/ime_off(不是模型选的)。
		// 【必须在 brain 的工具集(agent=sense+act)里】—— 否则 brain 的 MCP 桥调它时
		// "tool not found",ime_on 失败 → 退回粘贴、评论框走不了 commitText(踩过:
		// 直接 curl 默认 /mcp=full 有它、能用,brain 走 ?tools=agent 却没有,现象="就是不走 IME")。
		"ime_on", "ime_off",
	},
	// 核心:定位 + 操作。任何任务都用得上,常驻。
	// observe/tap_element 排第一 —— 它们是「不让模型自己算坐标」的关键路径。
	"core": {
		"list_devices", "observe", "tap_element", "screenshot",
		"input_text", "press_key", "swipe", "current_app",
	},
	// 应用:开关、查装了什么
	"app": {
		"launch_app", "list_apps", "stop_app", "app_info", "open_url",
	},
	// 识别兜底:控件树读不到时(纯图形界面/被应用屏蔽)才需要
	"vision": {
		"find_text", "find_image", "ocr", "yolo", "tap_by_vision",
		"screenshot_region", "find_color", "cmp_color", "pixel", "color_count", "find_multi_colors",
	},
	// 控件级精细操作:选择器点击/滚动/长按等
	"ui": {
		"ui_dump", "ui_tap", "ui_scroll", "ui_long_click", "ui_wait",
		"ui_paste", "ui_copy", "ui_cut", "ui_collapse", "ui_expand", "ui_set_selection",
		"long_press", "pinch", "gesture", "input_info", "input_reset", "wait_for",
	},
	// 设备管理 + 文件 + 存储 + 网络。低频,平时不该占上下文。
	"device": {
		"device_info", "set_brightness", "set_volume", "set_screen", "vibrate",
		"cancel_vibration", "reboot_device", "cpu_usage", "proc_info", "notifications",
		"get_clipboard", "set_clipboard", "ignore_batt_opt", "restart_agent",
		"uninstall_app", "clear_app", "set_app_enabled", "install_app",
		"get_ime_list", "set_ime", "scan_media",
		"view_file", "read_file", "write_file", "append_file", "list_dir",
		"delete_file", "file_info", "copy_file", "move_file",
		"kv_get", "kv_put", "kv_delete", "kv_list", "kv_clear",
		"http_get", "http_post", "download_file",
	},
}

// 预设组合。?tools= 收这些名字,也接受逗号分隔的组名自由组合。
var toolPresets = map[string][]string{
	"core":     {"core"},
	"standard": {"core", "app"}, // 够跑绝大多数「开App→操作」任务
	// brain 默认。模型只看见 act 的 7 个 + task_done;sense 那 4 个由编排器自己调,不进选项。
	//
	// 曾经是 core+app+vision(24 个),实测 glm-4.6v 在这个规模下 function calling 会退化:
	// 明明输出了"我将点击第一个帖子…"却不产出 tool_call,连着废两步才蒙对一次;
	// 而 tool_choice:"required" 它不遵守、回灌重问也叫不动 —— 协议层和提示层都堵不住,
	// 只能从源头少给。顺带修了个静默 bug:ui_dump 属于 ui 组,而老预设根本没带 ui,
	// 于是每步感知取控件树都在悄悄失败(错误被 err==nil 吞掉),现在它进了 sense。
	"agent": {"sense", "act"},
	"full":  {"core", "app", "vision", "ui", "device", "sense", "act", "tools"}, // 全量,兼容既有外部宿主
}

// allowTool 判断工具是否落在要启用的组里。
//
// 注意是「属于任意一个被选中的组」,不是「它的那个组被选中」—— 一个工具可以同时归多组
// (observe 既是 core 也是 sense)。早先按单组反查,map 遍历顺序又是随机的,
// 同一个工具这次判进 core、下次判进 sense,启用哪些工具会随进程启动而漂移。
func allowTool(name string, want map[string]bool) bool {
	var listed bool
	for g, names := range toolGroups {
		for _, n := range names {
			if n != name {
				continue
			}
			listed = true
			if want[g] {
				return true
			}
			break
		}
	}
	// 没登记的一律归 device —— 新增工具时忘了归类,最坏是它进不了精简集,而不是彻底消失。
	return !listed && want["device"]
}

// wantedGroups 解析 ?tools= 的值,返回要启用的组集合。
// 空值 → full(向后兼容:既有调用方什么都不带时行为不变)。
func wantedGroups(q string) map[string]bool {
	q = strings.TrimSpace(strings.ToLower(q))
	if q == "" {
		q = "full"
	}
	out := map[string]bool{}
	for _, part := range strings.Split(q, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if preset, ok := toolPresets[part]; ok {
			for _, g := range preset {
				out[g] = true
			}
			continue
		}
		if _, ok := toolGroups[part]; ok { // 直接给组名也行,如 ?tools=core,device
			out[part] = true
		}
	}
	if len(out) == 0 { // 名字全写错时别返回空工具集,退回 full 更安全
		for g := range toolGroups {
			out[g] = true
		}
	}
	return out
}
