---
name: ios-replicate-autogo
description: "按 AutoGo iOS 完全复刻的执行计划与进度：逐个包/逐个原生符号对照，含已落地代码与待做项"
metadata:
  node_type: memory
  type: project
  modified: 2026-11-10T14:10:00.000Z
---

# 按 AutoGo iOS 路线复刻（计划 + 进度）

## 依据（全部来自实测，不是推测）

工程目录：`E:\Code\golandCode\iosNew`（AutoGo 官方 iOS SDK 工程）

```
AutoGo/                19 个包，函数体为空，只给 IDE 补全
resources/libs/ios/    libgoeval.dylib 39.7 MB（Go 1.25.5 / c-archive / MH_EXECUTE）
                       libppocr 22.8 MB（内嵌 PP-OCRv5 mobile det+rec）
                       libncnn 3.0 / libopencv_{core,imgproc,imgcodecs} 6.3
                       libimgui 1.8 / libyolo 0.1 / libdotocr 0.1
build/app-release.ipa  33.3 MB：AutoGoRunner + Runtime/app + 上述 dylib +
                       frpc-ios 12.8 / ldid 2.2 / ct_bypass / agoverlayd / floatball
resources/META-INF/ios.toml  appPackage=com.auto.go  appName=AutoGo  autoRun=false
```

`go version -m libgoeval.dylib`：`go1.25.5`、`GOOS=ios GOARCH=arm64`、`CGO_ENABLED=1`、
`-buildmode=c-archive`、`-trimpath`；依赖 gin / gorilla-websocket / quic-go / paho-mqtt /
protobuf / gjson / goqr / mimetype。

链接框架（Mach-O load commands，28 个）：Foundation UIKit QuartzCore CoreGraphics
CoreFoundation CoreMedia CoreVideo VideoToolbox Accelerate IOKit IOSurface Security
NetworkExtension Metal MetalKit libc++ libobjc libSystem libresolv + 8 个 @rpath 自有 dylib。

私有符号（字符串实测）：IOHIDEventSystemClientCreate / IOHIDEventCreateDigitizerEvent /
IOHIDEventCreateDigitizerFingerEvent / IOHIDEventSystemClientDispatchEvent /
IOHIDEventCreateKeyboardEvent / IOHIDEventCreateUnicodeEvent /
CARenderServerRenderDisplay / IOSurfaceCreate / AXBootstrap / AXSweepNodesJSON /
LSApplicationWorkspace / FBSSystemService / SBSCopyFrontmostApplicationDisplayIdentifier /
VTCompressionSessionCreate / posix_spawn / sysctlby / host_statistics64 / proc_pidinfo；`yaegi` 2609 处。

entitlements.plist 970 行，含 **platform-application** 与 **run-unsigned-code**
⇒ 必须 TrollStore / 越狱环境。

## 目标 API 面（19 包 / 222 个函数，不含生成的 imgui 4835、opencv 362）

apkctl 3 · app 15 · console 12 · device 16 · dotocr 9 · files 26 · https 3 · hud 9 ·
images 23 · motion 12 · ppocr 6 · storages 6 · system 4 · uiacc 59 · utils 12 · yolo 7

## 进度（2026-11-10 第一轮：Go 层全量落地）

| 包 | 目标 | 状态 | 落地文件 | 说明 |
| --- | --- | --- | --- | --- |
| files | 26 | ✅ 纯 Go | `sdk/ios/files/files.go` | os + md5 + XML plist（二进制 plist 明确不支持） |
| https | 3 | ✅ 纯 Go | `sdk/ios/https/https.go` | net/http，multipart 字段名 `file` |
| storages | 6 | ✅ 纯 Go | `sdk/ios/storages/storages.go` | 表 → 沙盒 JSON 文件 |
| system | 4 | ✅ 桥 | `sdk/ios/system/system.go` | system.pid/memory/cpu/restart_self |
| utils | 12 | ✅ 混合 | `sdk/ios/utils/utils.go` | 类型转换与随机纯 Go；Toast/Alert/Exec 走桥 |
| images | 23 | ✅ 复用算法 | `sdk/ios/images/images.go` | 取图走 capture，算法复用 `sdk/images`（纯 Go） |
| ppocr | 6 | ✅ 桥 | `sdk/ios/ppocr/ppocr.go` | 原生 `ppocr.*`，字段名与 AutoGo 一致（中文 tag） |
| yolo | 7 | ✅ 桥 | `sdk/ios/yolo/yolo.go` | 原生 `yolo.*`，模型 param/bin/labels 由调用方给 |
| dotocr | 9 | ✅ 桥 | `sdk/ios/dotocr/dotocr.go` | 原生 `dotocr.*` |
| motion | 12 | ✅ 桥 | `sdk/ios/motion/touch.go + key.go` | TouchDown/Move/Up 走 TouchFrame；Swipe2 二次贝塞尔 |
| ime | 3 | ✅ 桥 | `sdk/ios/ime/text.go` | InputText/GetClipText/SetClipText |
| app | 15 | ✅ 桥 | `sdk/ios/app/manage.go` | 含 Install/Uninstall/Clear（需 MobileInstallation 权限） |
| device | 16 | ✅ 桥 | `sdk/ios/device/status.go` | 电量/内存/IP/MAC/亮屏/VPN/WiFi/Reboot |
| uiacc | 59 | ✅ 桥 + 纯 Go 过滤 | `sdk/ios/uiacc/selector.go` | 选择器与节点封装全部实现；原生 `uiacc.snapshot` 待接 |
| hud | 9 | ✅ 桥 | `sdk/ios/hud/hud.go` | 原生 `hud.*` |
| console | 12 | ✅ 桥 | `sdk/ios/console/console.go` | 原生 `console.*` |
| apkctl | 3 | ✅ 桥 + 轮询 | `sdk/ios/apkctl/apkctl.go` | 事件用 300ms 轮询拉回 |
| imgui | 4835 | ⏸ 生成物 | `sdk/ios/imgui/doc.go` | cimgui 机械生成，不手抄 |
| opencv | 362 | ⏸ 生成物 | `sdk/ios/opencv/doc.go` | 三模块 dylib + 机械生成 |

### 命名冲突处理（保持 AutoGo 同名同参）

原来的 context/error 版本改名，AutoGo 形状的占用原名：

```
motion.Swipe(ctx,…)  → motion.SwipePath        （AutoGo: Swipe(x1,y1,x2,y2,duration,fingerID)）
ime.InputText(ctx,…) → ime.InputTextContext    （AutoGo: InputText(text string)）
app.Launch(ctx,…)    → app.LaunchBundle        （AutoGo: Launch(packageName string) bool）
uiacc.Rect(float64)  → uiacc.Bounds            （AutoGo: Rect 为 int 的 8 字段结构）
```

## 原生侧进度（2026-11-10 第二轮）

原生分派已扩到 **62 个方法**，按文件：

| 文件 | 方法数 | 覆盖 |
| --- | --- | --- |
| `app_ios.m` | 15 | foreground / launch / stop / list / list_all / self / info / installed / bundle_path / data_path / icon / install / uninstall / clear / open_url |
| `device_ios.m` | 21 | display / info / battery / battery_status / brightness / brightness_get / screen_on / unlocked / keep_awake / wake / clipget / clipset / button / lock / ip / wifi_mac / memory / vpn_status / vpn_set / wifi_set / reboot |
| `host_ios.m` | 8 | system.pid / system.memory / system.cpu / system.restart_self / utils.toast / utils.alert / utils.input_alert / utils.exec |
| `touch_ios.m` | 6 | motion.frame / motion.configure / motion.key / ime.text / ime.key / device.button |
| `uiacc_ios.m` | 1 | uiacc.snapshot（AXUIElement 广度优先遍历，取不到授权时明确报不可用） |
| `overlay_ios.m` | 9 | hud.show/hide/visible/destroy + console.show/hide/visible/destroy/print/clear（独立 UIWindow，触摸穿透） |
| `apkctl_ios.m` | 3 | apkctl.eval（无 JS 引擎，明确报不可用）/ reg_event / poll |
| `video_ios.m` | 5 | video.start / stop / read / keyframe / bitrate |
| `capture_ios.m` | 2 | capture.image / capture.release |
| `runtime_ios.m` | 3 | runtime.capabilities + 统一分派 |

### 仍未实现（3 组，都需要外部模型库）

| 方法 | 卡在哪 |
| --- | --- |
| `ppocr.ocr` / `ppocr.close` | 需要把 ncnn + PP-OCRv5 det/rec 编成 iOS arm64 dylib，并确定其 C ABI |
| `yolo.load` / `set_image` / `detect` / `detect_image` / `close` | 同上（ncnn + 检测模型） |
| `dotocr.set_dict` / `ocr` / `find` | 点阵 OCR 库的 ABI |

这三组在 Go 侧已经是完整实现，原生没接上时调用返回空结果（不假装成功）。

### 可用性前提（写进打包环节）

- 触摸/键盘/采集/编码：`IOHIDEvent*` / `CARenderServer` / `IOSurface` / `VideoToolbox`（已能用）
- 控件树：需要 Accessibility 授权（AXUIElement 系列），普通签名拿不到
- 安装/卸载/清数据、强杀、VPN/WiFi 开关、重启：需要 `platform-application` 权限
- 悬浮层：UIWindow 方案，不需要额外权限，但要在主线程创建

### 本轮新增的原生约定

- 所有私有入口先 `dlsym` 再 `respondsToSelector` 双重判定，缺失时返回"不可用"，不返回假数据
- `motion.key` 内置 Android 键码 → HID usage 映射表（HOME/POWER/VOLUME/DPAD/ENTER/DEL/ESC/APP_SWITCH）
- `uiacc.snapshot` 用 AXUIElementCreateApplication + 广度优先遍历，输出 19 个字段（含 parent 矩形与布尔态）
- 悬浮层窗口 `pointInside:` 返回 NO，触摸穿透到下层应用