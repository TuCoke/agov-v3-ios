package perm

// DeviceCommand 是原始设备命令的完整权限入口。未知命令默认拒绝，不能继承外层 cmd 的权限。
// 服务端内部信令可以直接调用驱动；用户透传命令必须先查询此表。
var DeviceCommand = map[string]Point{
	"screenshot": DeviceView, "snap": DeviceView, "ui_dump": DeviceView, "observe": DeviceView,
	"ocr": DeviceView, "yolo": DeviceView, "cmp_color": DeviceView, "pixel": DeviceView, "color_count": DeviceView,
	"app_list": DeviceView, "app_info": DeviceView, "current_app": DeviceView, "device_info": DeviceView,
	"notifications": DeviceView, "proc_info": DeviceView, "cpu_usage": DeviceView, "kernel_info": DeviceView,
	"file_list": DeviceView, "file_info": DeviceView, "file_read": DeviceView, "view_file": DeviceView,
	"kv_get": DeviceView, "kv_list": DeviceView, "get_clipboard": DeviceView, "get_ime_list": DeviceView,
	"video_start": DeviceView, "video_stop": DeviceView, "video_key": DeviceView, "webrtc_answer": DeviceView, "webrtc_ice": DeviceView,
	"open_url": DeviceControl, "prepare_task": DeviceControl, "screen_state": DeviceView,
	"tap": DeviceControl, "touch": DeviceControl, "swipe": DeviceControl, "key": DeviceControl, "text": DeviceControl,
	"long_press": DeviceControl, "pinch": DeviceControl, "gesture": DeviceControl, "input_reset": DeviceControl, "input_info": DeviceView, "wake": DeviceControl, "sleep": DeviceControl,
	"findtap": DeviceControl, "watch": DeviceControl, "find_text": DeviceControl, "find_color": DeviceControl, "find_multi_colors": DeviceControl,
	"open_app": DeviceControl, "app_stop": DeviceControl, "app_setting": DeviceControl, "start_activity": DeviceControl,
	"ui_click": DeviceControl, "ui_long_click": DeviceControl, "ui_scroll": DeviceControl, "ui_paste": DeviceControl,
	"ui_copy": DeviceControl, "ui_cut": DeviceControl, "ui_expand": DeviceControl, "ui_collapse": DeviceControl, "ui_setsel": DeviceControl, "ui_wait": DeviceView,
	"set_clipboard": DeviceControl, "ime_on": DeviceControl, "ime_off": DeviceControl,
	"set_brightness": DeviceControl, "set_volume": DeviceControl, "set_screen": DeviceControl, "vibrate": DeviceControl, "cancel_vibration": DeviceControl, "video_cfg": DeviceControl,
	"http_get": DeviceControl, "http_post": DeviceControl, "scan_media": DeviceControl,
	"app_install": DeviceEdit, "app_uninstall": DeviceEdit, "app_clear": DeviceEdit, "app_enable": DeviceEdit, "app_disable": DeviceEdit,
	"file_write": DeviceEdit, "file_append": DeviceEdit, "file_copy": DeviceEdit, "file_move": DeviceEdit, "file_delete": DeviceEdit, "clear_dir": DeviceEdit, "download": DeviceEdit,
	"kv_put": DeviceEdit, "kv_delete": DeviceEdit, "kv_clear": DeviceEdit, "set_ime": DeviceEdit, "ignore_batt_opt": DeviceEdit, "keepalive": DeviceEdit,
	"send_broadcast": DeviceAdmin, "start_service": DeviceAdmin, "set_battery": DeviceAdmin,
	"self_update": DeviceAdmin, "server_endpoints": DeviceAdmin, "switch_conn": DeviceAdmin, "shell": DeviceAdmin,
	"reboot": DeviceAdmin, "reboot_device": DeviceAdmin, "restart_agent": DeviceAdmin, "pause_kernel": DeviceAdmin, "self_uninstall": DeviceRemove,
}
