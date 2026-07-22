---
name: rom-command-compat
description: HyperOS/A14 真机上 device 命令的 shell 兼容改法(media/vibrator 改名、音量set被拦等)
metadata: 
  node_type: memory
  type: reference
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-22T13:08:32.029Z
---

小米 2206122SC(unicorn)HyperOS/Android14、无 root、shell uid(在 input 组)实测,device 能力层 shell 命令的坑与改法:

- **音量**(已改框架方案,见 [[device-framework-scrcpy]]):shell 的 `media volume` 不存在、`cmd media_session volume --set` 被 MIUI 静默拦(shell 无 MODIFY_AUDIO)。**现改走 utils.dex 框架(scrcpy 式 FakeContext + AudioManager),MIUI 也能 set 生效(实测 15→95)**;shell 作回退(读用 `cmd media_session volume --get`)。stream:3媒体5通知4闹钟2铃声,range 常见 0..150(高值可能被 MIUI 安全音量上限截)。
- **震动**:`cmd vibrator` **不存在**(A12+ 服务改名);用 `cmd vibrator_manager synced oneshot <ms>`,老系统回退 `cmd vibrator vibrate <ms>`。
- **屏幕亮灭**:`dumpsys power | grep 'Display Power'` 在 MIUI **格式不对**(打对象引用+broken pipe);用 `dumpsys deviceidle | grep mScreenOn`(=true/false,跨 ROM 稳)。
- **亮度**:`settings get/put system screen_brightness` **可读可写**(实测 set 120/200 生效);set 前 `screen_brightness_mode 0` 关自动。
- **WIFI-MAC**:`/sys/class/net/wlan0/address` 和 `ip link show wlan0` 都 **Permission denied**(隐私锁),GetWifiMac 在这类机型返回空,属正常降级。
- **IP / android_id**:`ip -f inet addr show wlan0`、`settings get secure android_id` 均 OK。
- **/dev/input**:agent.log 报"不可用,回退 input 命令"——但注入实际走 utils.dex 的 injectInputEvent,不受影响。

以上改法已落进 `agent/device/device.go`。相关:[[compat-first-requirement]] [[utils-bridge-lifecycle]] [[injection-no-root-needed]]
