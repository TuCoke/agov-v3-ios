package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// 动作人话化 —— 把 brain 的机器语义(工具名 + JSON 参数)翻成用户看得懂的一句话。
//
// 【为什么放在这里,不放 brain】brain 给的是 `tap_element {"i":3}` 这种东西,那是
// 工具契约;"点击「WLAN」"是展示层的事。放进 brain 会污染它的对外契约,而 MCP 那
// 几十个工具的措辞也不该由脑来定。
//
// 【为什么一行里不许出现坐标】悬浮窗那一行是给普通用户看的,"点击 (499,342)"对他
// 毫无信息量(他看不见坐标系),反而挤掉了真正有用的东西。坐标只在 App 内的
// 执行卡和诊断包里留。

// decideMsg brain 的 "decide" 日志:`<tool> <json-args> — <reason>`
// (见 brain/orchestrator.go 的 argsBrief:参数是 JSON,且可能被截断到 200 字符)。
type decideMsg struct {
	Tool   string
	Args   map[string]any
	Reason string
}

// parseDecide 宽容解析。
//
// 【必须宽容】参数 JSON 会被 brain 截断(超 200 字符加省略号),那时 Unmarshal 必然
// 失败 —— 失败也要把 tool 和 reason 交出来,不能因为参数残缺就整条丢掉:
// 用户宁可看到"点击(参数看不全)"也不要看到一片空白。
func parseDecide(msg string) decideMsg {
	d := decideMsg{}
	head := msg
	if i := strings.Index(msg, " — "); i >= 0 {
		head, d.Reason = msg[:i], strings.TrimSpace(msg[i+len(" — "):])
	}
	head = strings.TrimSpace(head)
	if i := strings.IndexByte(head, ' '); i > 0 {
		d.Tool = head[:i]
		_ = json.Unmarshal([]byte(strings.TrimSpace(head[i+1:])), &d.Args) // 失败就当没参数
	} else {
		d.Tool = head
	}
	return d
}

// phrase 一句人话。认不出的工具就退回工具名 —— 【不要编】,
// 编出来的措辞和实际动作不符时,用户会照着错的理解去判断"它在干什么"。
func phrase(d decideMsg) string {
	s := func(k string) string {
		if v, ok := d.Args[k]; ok {
			return strings.TrimSpace(fmt.Sprint(v))
		}
		return ""
	}
	quote := func(v string) string {
		if v == "" {
			return ""
		}
		return "「" + trunc(v, 18) + "」"
	}
	// 控件类动作:brain 给的是编号(observe 出来的第 i 个),编号对用户没意义 ——
	// 但 text/desc 参数在的时候就能说出名字。
	target := quote(firstNonEmpty(s("text"), s("desc"), s("label")))

	switch d.Tool {
	case "tap_element", "ui_tap", "tap", "tap_by_vision":
		if target != "" {
			return "点击" + target
		}
		// 【坐标模型(autoglm-phone 这类)只给 x/y,没有控件名】——
		// 真机上表现为悬浮窗连着五条"点击屏幕",用户完全分不清进行到哪了。
		// 给个方位至少让相邻两步看起来不一样,也对得上他眼前看到的位置。
		return "点击屏幕" + spot(d)
	case "long_press_element", "long_press", "ui_long_click":
		if target != "" {
			return "长按" + target
		}
		return "长按屏幕" + spot(d)
	case "swipe", "ui_scroll":
		return "滑动屏幕" + swipeDir(d)
	case "input_text":
		return "输入" + quote(s("text"))
	case "press_key":
		return keyName(s("key"))
	case "launch_app":
		return "打开" + quote(firstNonEmpty(s("name"), s("package")))
	case "open_url":
		return "打开网页" + quote(s("url"))
	case "screenshot", "screenshot_region", "observe", "ui_dump":
		return "看一眼屏幕"
	case "find_text", "find_image", "find_color", "find_multi_colors", "ocr", "yolo":
		return "在屏幕上找" + firstNonEmpty(target, "目标")
	case "wait_for":
		return "等待" + firstNonEmpty(quote(s("text")), "界面变化")
	case "set_clipboard", "ui_paste":
		return "粘贴内容"
	case "get_clipboard", "ui_copy":
		return "复制内容"
	case "pinch":
		return "双指缩放"
	case "current_app", "list_apps", "app_info", "device_info", "proc_info", "notifications":
		return "查看设备信息"
	case "install_app", "uninstall_app", "clear_app", "stop_app", "set_app_enabled":
		return "管理应用" + quote(s("package"))
	case "set_brightness", "set_volume", "set_screen", "vibrate":
		return "调整设备设置"
	case "reboot_device":
		return "重启设备"
	}
	return d.Tool
}

// num 取一个归一化坐标参数(MCP 的坐标一律 0..1)。
func num(d decideMsg, k string) (float64, bool) {
	v, ok := d.Args[k]
	if !ok {
		return 0, false
	}
	f, ok := v.(float64) // JSON 数字进 map[string]any 一律是 float64
	return f, ok
}

// spot 把归一化坐标说成方位("右上"/"中部")。
//
// 【只说方位不说数字】"点击 (0.62, 0.31)" 对用户毫无意义 —— 他看不见坐标系,
// 但"屏幕右上"他一眼就能对上。
func spot(d decideMsg) string {
	x, ok1 := num(d, "x")
	y, ok2 := num(d, "y")
	if !(ok1 && ok2) {
		return ""
	}
	var v, h string
	switch {
	case y < 0.33:
		v = "上"
	case y > 0.67:
		v = "下"
	}
	switch {
	case x < 0.33:
		h = "左"
	case x > 0.67:
		h = "右"
	}
	if v == "" && h == "" {
		return "中部"
	}
	return h + v // "右上" / "左" / "下"
}

// swipeDir 从坐标推方向。给方向而不给坐标 —— 用户能对上眼前看到的动作。
func swipeDir(d decideMsg) string {
	num := func(k string) (float64, bool) { return num(d, k) }
	// MCP 的 swipe 参数名是 x,y → x2,y2(不是 x1,y1)。写错的话方向永远出不来,
	// 而且是静默的(拿不到参数就返回空)—— 真机上撞过。
	x1, ok1 := num("x")
	y1, ok2 := num("y")
	x2, ok3 := num("x2")
	y2, ok4 := num("y2")
	if !(ok1 && ok2 && ok3 && ok4) {
		return ""
	}
	dx, dy := x2-x1, y2-y1
	if abs(dy) >= abs(dx) {
		if dy < 0 {
			return "(向上)"
		}
		return "(向下)"
	}
	if dx < 0 {
		return "(向左)"
	}
	return "(向右)"
}

// keyName 键名 → 人话。
//
// 【必须认数字键码】模型给的常常是安卓的 keycode 数字(autoglm-phone 真机上发的是 4),
// 直接拼字符串的话悬浮窗上显示「按 4 键」—— 用户完全不知道那是什么,
// 而它其实就是"返回"。这一条是真机上一眼看出来的。
func keyName(k string) string {
	switch strings.ToLower(strings.TrimSpace(k)) {
	case "back", "4":
		return "返回"
	case "home", "3":
		return "回到桌面"
	case "enter", "66":
		return "回车"
	case "recents", "recent", "187":
		return "打开多任务"
	case "menu", "82":
		return "打开菜单"
	case "power", "26":
		return "按电源键"
	case "del", "delete", "67":
		return "删除一个字"
	case "":
		return "按键"
	}
	return "按 " + k + " 键"
}

// injectTools 会真的动手机的工具 —— 这些动作发出前要先让 APK 把悬浮窗置成不吃点击。
//
// 【为什么需要】注入的点击走系统正常输入派发,那个坐标最顶层的窗口吃掉它。
// 悬浮窗可拖可点就必然是 touchable,于是它会时不时抢走自动化自己的那一下,
// 表现是"莫名点不动"而日志全正常 —— 最难查的一类。见 OverlayService.ACT_PASSTHROUGH。
var injectTools = map[string]bool{
	"tap_element": true, "ui_tap": true, "tap": true, "tap_by_vision": true,
	"long_press_element": true, "long_press": true, "ui_long_click": true,
	"swipe": true, "ui_scroll": true, "pinch": true,
	"input_text": true, "press_key": true, "ui_paste": true,
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
