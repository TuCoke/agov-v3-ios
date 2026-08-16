---
name: apkless-mode
description: "主力形态是「无 APK 精简模式」——aa.bat 非 root 分支只推 dex+内核+守护,不装 APK;APK 只在 root 机上当发动机舱"
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-15T17:23:10.666Z
---

2026-08-16 核实:**「无 APK 模式」早就实现了**,就是 `aa.bat run` 的非 root 分支,而且是我们的主力形态。用户实际部署 = **非 root + adb 插电脑激活一次**。

## 哪个入口装 APK(查证过)

| 入口 | 装 APK |
|---|---|
| **`aa.bat run` 非 root 分支** | ❌ **一条 install 都没有**,只推 dex + agent.bin + so + 模型,起 `sh` 守护循环 |
| `aa.bat run` root 分支 | ✅ 装,由 APK 管 agent |
| `deploy-phone/一键安装.bat` | ✅ 装 |
| Tauri 装机器(`flash/mod.rs`) | ✅ 装 |

## 分工:dex 给能力,APK 给存活

**dex(`utils.dex`,33KB)+ agent 自带的 = 几乎全部业务能力**,不需要 APK:
触控注入 / 控件树 dump·click·settext·input·scroll·longclick / copy·cut·**paste**·剪贴板 /
音量·震动·屏幕态·锁屏态 / **投屏 VideoEncoder**(含在线改码率) / 找图·OCR·YOLO / 文件·App 管理

**只有 APK 能给的**(都和"还在不在"有关,不是能力):
- 前台服务保活锚点(app uid,抗 LMK)+ `PARTIAL_WAKE_LOCK`
- 免电脑激活 / 开机自启 / 悬浮窗日志 / 配置界面 / 从 assets 释放内核

## 无 APK 下保活能做到哪一步(比想象的好)

| 手段 | 要 root | 无 APK 能做 |
|---|---|---|
| `/sys/power/wake_lock` 内核唤醒锁 | 要 | ❌ |
| **压制 Doze**(`dumpsys deviceidle disable`) | 不要 | ✅ 有看守定期复查 |
| **屏幕常亮**(`screen_off_timeout` + `svc power stayon`) | 不要 | ✅ |

屏幕亮着 CPU 就不深睡,所以少了唤醒锁影响有限。⚠️ 代码注释明写**挡不住用户手动按电源键锁屏**。

## 不重启也会断的几种

agent 被 LMK 杀(会,`sh` 守护 2 秒拉回)/ **手动锁屏(没人兜)** / OTA·电池耗尽(只能接电脑)/ UiAutomation 槽位被抢(已做自动清理,见 [[uiautomation-single-slot]])。

**重启是硬伤**:非 root 开机自启安卓不允许,adb-tcp 激活态重启即失效 → 必须再接一次电脑。用户明确说"手机不会重启",所以这条可接受。

## 由此推出的两个结论

1. **远程重启设备 = 远程自杀**(非 root)。`device.Reboot()` 实现了(`svc power reboot || reboot`),权限上大概率能用(shell 有 REBOOT),但重启完起不来。界面上对非 root 设备应该直接禁用并写明原因。
2. **APK 里那个「停止内核」勾选框,主力形态根本用不上**。该做的是把闸接到控制台:服务端下发命令让 agent 自己 touch 闸文件。闸 = `/sdcard/Android/data/com.autoagent/files/agent.paused`,任何能跑 shell 的路径都能落。

顺带:不装 APK 就省掉 149MB,[[apk-size-hotupdate]] 那个"APK 太大要拆 assets"的待办在这条路上直接不存在。

相关 [[phone-installer.md]] [[injection-no-root-needed]] [[nonroot-agent-lmk-oom]] [[apk-shell-plan]]
