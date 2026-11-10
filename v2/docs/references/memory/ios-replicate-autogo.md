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

## 原生侧待实现的方法（Go 已经调用的契约）

```
files       —（纯 Go，无原生）
https       —（纯 Go，无原生）
storages    —（纯 Go，无原生）
system      system.pid{name} / system.memory{pid} / system.cpu{pid} / system.restart_self
utils       utils.toast / utils.alert / utils.input_alert / utils.exec
images      （走 capture.Screenshot，已有 motion/capture 原生）
ppocr       ppocr.ocr{version,base64,color} / ppocr.close
yolo        yolo.load / yolo.set_image / yolo.detect / yolo.detect_image / yolo.close
dotocr      dotocr.set_dict / dotocr.ocr / dotocr.find
motion      motion.key{code}（按下/移动/抬起已走 motion.frame）
ime         device.clipget / device.clipset（已有）
app         app.stop / app.bundle_path / app.data_path / app.list_all / app.self /
            app.info / app.icon / app.installed / app.uninstall / app.install /
            app.clear / app.open_url（app.launch/foreground/list 已有）
device      device.battery / device.battery_status / device.screen_on / device.unlocked /
            device.brightness_get / device.memory / device.vpn_status / device.vpn_set /
            device.wifi_set / device.keep_awake / device.ip / device.wifi_mac / device.reboot
uiacc       uiacc.snapshot → {nodes:[{text,value,identifier,class,role,bundle,
                                    left,top,right,bottom,parentL/T/R/B,index,
                                    childCount,clickable,selected,enabled,scrollable,
                                    editable,checked,password}]}
hud         hud.show/hide/visible/destroy
console     console.show/hide/visible/destroy/print/clear
apkctl      apkctl.eval / apkctl.reg_event / apkctl.poll
```

## 下一轮（原生侧）

1. `internal/native` 增加上述方法的 C 桥（ObjC 实现 + dlsym 解析私有符号）
2. uiacc.snapshot：接 `AXBootstrap` / `AXSweepNodesJSON`，返回上面那份节点 JSON
3. ppocr/yolo/dotocr：编 ncnn + 模型为 iOS arm64 dylib，桥接
4. entitlements + ldid 打包（platform-application / run-unsigned-code / frontboard.*）
5. imgui/opencv 绑定按生成流程补齐（不手写）
