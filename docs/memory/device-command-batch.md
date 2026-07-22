---
name: device-command-batch
description: "对标AutoGo实现的app/device批量命令+uiacc选择器扩展+滚动,含命令名/MCP工具/查询往返"
metadata: 
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-22T14:47:07.352Z
---

对标 AutoGo `app`/`device` 包(其源是空实现=API契约,真实现在闭源二进制),照函数名/语义用 shell 自建(agent 是 shell uid,pm/am/settings/cmd 免 root 可跑)。2026-07 实现并真机(HyperOS/A14 无root)验证通过。

**agent 能力**:`agent/app/app.go` 加 List/Info/Uninstall/Install/Clear/ForceStop/Enable/Disable/OpenSetting;`agent/device/device.go` 加亮度/音量get+set、Reboot/Vibrate/SetDisplayPower/IsScreenOn、GetIp/GetWifiMac/GetAndroidId;`agent/uiacc` 选择器加 textStartsWith/textMatches(正则)/descContains/idContains,`utils.dex` 加 `ui.scroll`(UiAutomation ACTION_SCROLL,回退整屏滑)。

**命令名(proto.Cmd,server↔agent)**:app_list/app_info/app_uninstall/app_clear/app_stop/app_enable/app_disable/app_setting/app_install;set_brightness/set_volume/set_screen/reboot/vibrate/device_info;ui_scroll。新增字段 ID/Path/Value/Stream/On/Sys。

**查询往返(关键设计)**:查询类(app_list/app_info/device_info)走 `hub.Query`——按 `cmd.id` 下发、agent 把 id 原样回填 `op_result{id,data}`、server 按 id 精确配对(`hub/query.go` 的 opWaiters map,非 FIFO,避开和 fire-and-forget 的 op_result 串味)。动作类 fire-and-forget(SendCmd)。控制台走通用 `cmd` 路由透传即可,新命令不必加 router 路由(只 describeCmd 补日志)。

**MCP 工具(=冻结API边界,LLM/brain 用)**:list_apps/app_info/uninstall_app/clear_app/stop_app/set_app_enabled/install_app;device_info/set_brightness/set_volume/set_screen/vibrate/reboot_device;ui_scroll。

**第二批补齐(对标 AutoGo ⚠️部分)**:device 加内存(/proc/meminfo)、dpi(wm density)、旋转(dumpsys)、IMEI(service call,A10+多半封)、电池模拟(dumpsys battery set/reset)、锁屏态(utils KeyguardManager)、通知读取(dumpsys notification 解析,best-effort);motion 加 long_press、pinch(双指,走 utils 多指 injectInputEvent,无 dex 改);uiacc 加 ui_long_click(utils ACTION_LONG_CLICK);app 加 send_broadcast/start_service(am)+ 应用名 Name(utils PackageManager pkg.label);新增 agent/system 包(proc_info=pid+VmRSS)。device_info 已含 dpi/rotation/unlocked/mem/imei。utils.dex 加 ui.longclick/dev.locked/pkg.label(复用 FakeContext)。MCP 新增 long_press/ui_long_click/pinch/notifications/proc_info。**待做**:console/hud 手机端日志窗、opencv 独立模块、system 的 CPU/RestartSelf/自启、剪贴板(ime,见 [[remote-clipboard-todo]])、files/storages/https/media。

蓝图与坑见 `docs/autogo-device-layer.md` §9。真机命令兼容改法见 [[rom-command-compat]];桥生命周期见 [[utils-bridge-lifecycle]];框架方案见 [[device-framework-scrcpy]]。相关:[[framework-business-separation]] [[mcp-server-integration]] [[backend-layering]]
