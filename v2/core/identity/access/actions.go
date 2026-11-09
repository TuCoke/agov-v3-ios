package perm

// 三条入口各自的"动作 → 权限点"映射。
//
// 【查不到就拒绝】是这三张表的核心约定(default deny)。新增一个工具/命令/接口时
// 忘了登记,后果是"这个功能用不了"——有人会立刻来报;
// 反过来默认放行的话,后果是"谁都能用",而这个没人会发现,直到出事。
//
// 三张表各自由【启动期自检】兜住一致性,漏登记就起不来:
//   Tool       -> mcp/tools.go 的 add():工具没登记就 log.Fatal
//   WSCommand  -> router/router.go 的 checkPerms():命令没登记就 log.Fatal
//   HTTPRoute  -> main.go 的 route()/routeRW() 把权限点做成【必填参数】,
//                 想注册一条没权限的路由,代码根本编不过
//
// 为什么是启动期而不是测试:测试可能不跑,启动一定跑。
// (WSCommand 那条自检是补上去的 —— 之前只有 MCP 有,于是 WS 这边漏了 14 个命令,
//  一直到用户点 YOLO 报"未登记权限"才暴露。同一个道理只做一半,漏的那半必出事。)

// Tool 是 MCP 工具名 → 权限点。77 个,一个不能少。
//
// 分档的依据是【后果】,不是"看起来危不危险":
//   - view    只读,不改变设备上的任何状态
//   - control 操作屏幕,后果可逆(点错了再点回来)
//   - edit    改配置/装卸载/写文件,后果不可逆或影响持久状态
//   - admin   重启设备或内核,会打断正在跑的一切
var Tool = map[string]Point{
	"list_capabilities": ToolView,
	"invoke_tool":       ToolInvoke,
	"get_operation":     ToolView,
	// ---- 只读:截图、找图、读控件树、读文件 ----
	"screenshot":        DeviceView,
	"screenshot_region": DeviceView,
	"observe":           DeviceView,
	"ocr":               DeviceView,
	"yolo":              DeviceView,
	"ui_dump":           DeviceView,
	"find_text":         DeviceView,
	"find_image":        DeviceView,
	// watch 会点击（tap 默认 true），按控制算 —— 和 findtap 同一档。
	// 不能登记成 view：只读角色不该有"自己盯着并动手点"的能力。
	"watch":             DeviceControl,
	"find_color":        DeviceView,
	"find_multi_colors": DeviceView,
	"cmp_color":         DeviceView,
	"color_count":       DeviceView,
	"pixel":             DeviceView,
	"current_app":       DeviceView,
	"app_info":          DeviceView,
	"list_apps":         DeviceView,
	"list_devices":      DeviceView,
	"device_info":       DeviceView,
	"proc_info":         DeviceView,
	"cpu_usage":         DeviceView,
	"notifications":     DeviceView,
	"get_clipboard":     DeviceView,
	"get_ime_list":      DeviceView,
	"wait_for":          DeviceView,
	"list_dir":          DeviceView,
	"file_info":         DeviceView,
	"read_file":         DeviceView,
	"view_file":         DeviceView,
	"download_file":     DeviceView,
	"kv_get":            DeviceView,
	"kv_list":           DeviceView,

	// ---- 操作屏幕 ----
	"tap":                DeviceControl,
	"tap_element":        DeviceControl,
	"tap_by_vision":      DeviceControl,
	"long_press":         DeviceControl,
	"long_press_element": DeviceControl,
	"swipe":              DeviceControl,
	"pinch":              DeviceControl,
	"gesture":            DeviceControl, "input_reset": DeviceControl, "input_info": DeviceView,
	"press_key":     DeviceControl,
	"input_text":    DeviceControl,
	"set_clipboard": DeviceControl,
	// IME 输入会话(用时切 ADBKeyBoard、用完切回):输入管线的一部分,瞬态,和 input_text 同档。
	// 【必须登记】—— 漏了会让 registerTools 的自检 log.Fatalf 掉整个进程(踩过:brain 一调 ime_on 服务就崩循环)。
	"ime_on":           DeviceControl,
	"ime_off":          DeviceControl,
	"ui_tap":           DeviceControl,
	"ui_long_click":    DeviceControl,
	"ui_scroll":        DeviceControl,
	"ui_copy":          DeviceControl,
	"ui_cut":           DeviceControl,
	"ui_paste":         DeviceControl,
	"ui_expand":        DeviceControl,
	"ui_collapse":      DeviceControl,
	"ui_set_selection": DeviceControl,
	"launch_app":       DeviceControl,
	"stop_app":         DeviceControl,
	"open_url":         DeviceControl,
	"scan_media":       DeviceControl,
	"vibrate":          DeviceControl,
	"cancel_vibration": DeviceControl,
	"set_screen":       DeviceControl,
	"set_brightness":   DeviceControl,
	"set_volume":       DeviceControl,
	// http_get/http_post 让设备去请求任意 URL —— 理论上能把设备上的数据外传。
	// 归 control 而不是 view:它有对外的副作用,不是只读。
	"http_get":  DeviceControl,
	"http_post": DeviceControl,

	// ---- 改配置 / 装卸载 / 写文件 ----
	"install_app":     DeviceEdit,
	"uninstall_app":   DeviceEdit,
	"clear_app":       DeviceEdit,
	"set_app_enabled": DeviceEdit,
	"set_ime":         DeviceEdit,
	"ignore_batt_opt": DeviceEdit,
	"write_file":      DeviceEdit,
	"append_file":     DeviceEdit,
	"delete_file":     DeviceEdit,
	"copy_file":       DeviceEdit,
	"move_file":       DeviceEdit,
	"kv_put":          DeviceEdit,
	"kv_delete":       DeviceEdit,
	"kv_clear":        DeviceEdit,

	// ---- 会打断一切 ----
	"reboot_device": DeviceAdmin,
	"restart_agent": DeviceAdmin,
}

// DangerousCmd 仅保留旧调用方的兼容名称；云端透传以完整 DeviceCommand 表为准。
// 不得依据该兼容表对未列出的命令默认放行。
var DangerousCmd = map[string]Point{
	// 移除设备的设备端那一半:卸 APK + 删内核文件。和解绑同一档 ——
	// 分成两个权限点会出现"能解绑但清不掉手机"这种半成品状态。
	"self_uninstall": DeviceRemove,
	"reboot_device":  DeviceAdmin,
	"restart_agent":  DeviceAdmin,
	// 停内核。比 restart 重一档的地方在于它【不会自己回来】——
	// 恢复要等设备上的守护轮询,所以按 restart 同一档来管,别让它比点一下还随意。
	"pause_kernel": DeviceAdmin,
}

// WSCommand 是控制台 WebSocket 的命令类型 → 权限点。
//
// 【这条路最容易被漏掉】:控制台上的点击、滑动、输入走的是 WebSocket,不走 HTTP。
// 只给 HTTP 加权限的话,viewer 在界面上照样能点手机。
var WSCommand = map[string]Point{
	"subscribe":   DeviceView, // 订阅视频流 = 看画面
	"unsubscribe": DeviceView,
	// WebRTC 投屏信令 = 看画面,同 subscribe(租户闸在 SFU 建订阅 PC 前还会再把一次)。
	"webrtc_start":    DeviceView,
	"webrtc_stop":     DeviceView,
	"webrtc_answer":   DeviceView,
	"webrtc_ice":      DeviceView,
	"webrtc_keyframe": DeviceView, // 催关键帧 = 看画面自愈,不改任何设备状态,同 view
	// 改投屏码率/分辨率。【算控制不算查看】:一台设备只有一条编码流,
	// 改了影响【所有正在观看的人】—— 只读角色不该有把别人画质拉低的能力。
	"video_cfg":   DeviceControl,
	"cmd":         DeviceControl, // 单台下发:点击/滑动/输入/按键
	"batch":       DeviceControl, // 批量下发,同上
	"task":        FlowRun,
	"task_create": FlowRun,
	"task_stop":   FlowRun,
	"task_retry":  FlowRun,
	"task_resume": FlowRun,
	"agent":       FlowRun, // 旧版 agent 执行
	"agentv2":     FlowRun,
	"brain":       FlowRun, // AI 执行

	// ---- 识别类 ----
	// 【看 Tap 字段:会点的算控制,不会点的算查看】。
	// findtap 带 Tap 参数,一句话就能变成"找到就点",所以按控制算;
	// yolo/ocr 只回结果不动设备,只读角色可以用来看看画面里有什么。
	"yolo":     DeviceView,
	"ocr":      DeviceView,
	"ui_dump":  DeviceView, // 读控件树
	"findtap":  DeviceControl,
	"ui_click": DeviceControl,

	// ---- 打开东西 ----
	// 都是往设备上发 am start,能拉起任意 Activity/深链 —— 是控制,不是查看。
	"launch":         DeviceControl,
	"open_url":       DeviceControl,
	"start_activity": DeviceControl,

	// ---- 脚本 / AI 的运行控制 ----
	"flow_run":       FlowRun,
	"brain_stop":     FlowRun,
	"brain_stop_all": FlowRun,
	"brain_pause":    FlowRun,
	"brain_resume":   FlowRun,
	"brain_running":  DeviceView, // 只是问"现在有哪些在跑",不改任何东西
}

// HTTPRoute 是接口路径 → 权限点。
//
// 不在表里的路径【不等于放行】:注册时就要求给出权限点(见 main.go 的 route 函数),
// 这张表只是把"哪条路要什么权限"集中到一处好 review。
var HTTPRoute = map[string]Point{
	"/api/audit/events":         AuditView,
	"/api/control-sessions":     DeviceView,
	"/api/operations/reconcile": ToolReconcile,
	"/api/capabilities":         ToolView,
	"/api/operations":           ToolView,
	"/api/devices":              DeviceView, // 写操作在 handler 内按方法再判一次(POST 要 edit,DELETE 要 remove)
	"/api/tokens":               TokenView,
	"/api/flows":                FlowView,
	"/api/materials":            MaterialView,
	"/api/materials/upload":     MaterialEdit,
	"/api/dispatch":             DeviceControl,
	"/api/dispatch/status":      DeviceView,
	"/api/runs":                 DeviceView,
	"/api/devices/hold":         DeviceAdmin,
	"/api/schedules":            ToolView,
	"/api/dispatch/stop":        DeviceControl,
	// 模型列表【不含完整 key】(只有尾四位),所以读的门槛按"谁要用它"来定:
	// 能跑 AI 的人都得在对话框里选模型。写操作在 handler 内按方法再判一次。
	"/api/models":         FlowRun,
	"/api/models/test":    SettingsEdit,
	"/api/models/default": SettingsEdit,
	"/api/kernels":        DeviceView,
	"/api/kernels/push":   DeviceAdmin,
	"/api/shell":          DeviceAdmin,
	"/api/members":        MemberManage,
	"/api/audit":          AuditView,
	"/api/settings":       SettingsEdit,
}
