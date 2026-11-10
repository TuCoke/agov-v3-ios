# iOS：完全对标 AutoGo（逆向实测版）

> 最后更新：2026-11-10
> 依据：对 `AutoGoRunner`（壳）、`libgoeval.dylib`（SDK）、`Runtime/app`（任务体）的符号表与反汇编实测。
> 本文取代此前所有关于 iOS 壳/对标的推测性文档（那些已删除）。

## 1. 结论速览

```
AutoGoRunner（ObjC 壳，0.5 MB，**不含任何 Go 代码**）
  ├── WKWebView → http://localhost:65005/index.html
  ├── 自带 _AXBootstrap / _AXSweepNodesJSON（同一套 AX 源码）
  ├── AGAppCtlSession（fd 会话）+ AGAppCtlPendingWait + ScriptUI 注入
  ├── dlopen Runtime/libgoeval.dylib（不 dlsym GoMain）
  └── posix_spawn Runtime/app

Runtime/libgoeval.dylib（39.7 MB = Go + ObjC/C 混合）
  ├── void GoMain(void)              ← 加载后由 dylib 自己调用
  ├── 76 个 _Bridge*                 ← 原生能力，ObjC/C 实现
  ├── _AXBootstrap / _AXSweepNodesJSON
  └── @rpath 依赖 libppocr/libncnn/libyolo/libdotocr/libopencv_*/libimgui

Runtime/app（5 MB，同一套 Go+cgo 的可执行形态）
  └── HTTP 127.0.0.1:8989：/status、/task?cmd=…

frpc-ios → api.52ailin.com:7000
```

**关键判断：他们的"SDK"不是 Go 单语言，而是 Go + ObjC/C 一起编进同一个 dylib。**
`_Bridge*` 定义在 dylib 里，由 dylib 内的 Go 代码通过 cgo 调用。

## 2. 已确认的 C ABI

| 符号 | 签名 | 依据 |
| --- | --- | --- |
| `GoMain` | `void GoMain(void)` | 反汇编：不读 x0–x7，无返回值；内部读一个全局 bool 传给 Go 闭包 |
| `AXBootstrap` | `int AXBootstrap(void)` | `dispatch_once` 初始化后读就绪标志，`0` 成功 / `-1` 未就绪 |
| `AXSweepNodesJSON` | `char *AXSweepNodesJSON(char *buf, size_t bufLen)` | 失败时 `snprintf(buf, bufLen, "…")` 并返回 NULL；成功时 `malloc` + `memcpy` 返回 JSON（**调用方 free**） |

`AXSweepNodesJSON` 的实现里出现的错误串（可据此判断分支）：

```
"AX bootstrap failed (AXUIElement class unavailable)"
"JSON serialize failed: %s"
"malloc %zu failed"
```

## 3. 76 个 `_Bridge*`（原生能力面，按原顺序）

```
输入   TouchDownFinger TouchMoveFinger TouchUpFinger PressHome PressKey
设备   NativeSize ScreenScale ScreenOrientation
应用   OpenApp KillApp FrontmostApp SelfBundleID OpenURL
       GetAppList GetAppName GetAppVersion GetAppBundlePath GetAppDataPath
       IsAppInstalled GetAppIcon InstallApp UninstallApp ClearAppData
系统   DeviceModel SystemVersion SerialNumber BatteryLevel BatteryState
       IsScreenOn IsScreenLocked ScreenBrightness TotalMemory AvailableMemory
       KeepScreenOn WakeUp GetPidByName GetMemoryUsageKB GetCpuUsage Reboot
网络   VpnStatus SetVPNEnabled SetWiFiEnabled
文本   ShowToast InputText Alert InputAlert GetClipboard SetClipboard
悬浮   HudCreate HudDestroy HudShow HudHide HudIsVisible
       HudSetPosition HudSetBgColor HudSetFontSize HudSetText
       ConsoleCreate ConsoleDestroy ConsoleShow ConsoleHide ConsoleIsVisible
       ConsoleLog ConsoleClear ConsoleSetPosition ConsoleSetSize
       ConsoleSetFontSize ConsoleSetBgColor
采集   H264SetCallback H264SetEncoderParams H264StartEncoding H264StopEncoding
       RawFrameSetCallback RawFrameStart
进程   SpawnRootBinary
```

## 4. 壳的会话层（ObjC 元数据实测）

```
-[AGAppCtlSession initWithFD:]                    ← 用 fd 建会话（socketpair/Unix socket）
-[AGAppCtlSession writeStatus:messageID:payload:] ← 帧 = status + messageID + payload
-[AGAppCtlPendingWait semaphore] / setStatus:     ← 异步等待用信号量
AGAppCtlStartServer / SendAll / RecvAll
AGAppCtlReadInt / WriteInt / ReadString / WriteString
AGAppCtlEval / Emit / EmitLifecycleEvent
AGAppCtlOpenScriptUI / ScriptUIViewControlle[r] / ScriptUIRoot   ← 脚本可注入原生 UIView
```

## 5. 壳里挖出的地址与常量

```
http://127.0.0.1:8989/status
http://127.0.0.1:8989/task?cmd=%@
http://localhost:65005/index.html
api.52ailin.com:7000                    ← 他们的 frps
/System/Library/PrivateFrameworks/AXRuntime.framework/AXRuntime
MGCopyAnswer                            ← 设备信息走 libMobileGestalt
_AXSFullKeyboardAccessEnabled / SetEnabled
uiacc: _AXSFullKeyboardAccessSetEnabled not found, falling back to CFPreferences write
```

最后一条是他们 uiacc 的降级策略：`_AXSFullKeyboardAccessSetEnabled` 不在时改写 CFPreferences。

## 6. 依赖关系（`otool -L` 实测）

**libgoeval.dylib：**

```
Foundation UIKit QuartzCore CoreGraphics CoreFoundation CoreMedia CoreVideo
VideoToolbox Accelerate IOKit IOSurface Security NetworkExtension Metal MetalKit
libresolv.9 libc++ libobjc libSystem
@rpath: libdotocr libimgui libncnn libopencv_core libopencv_imgcodecs
        libopencv_imgproc libppocr libyolo
```

**AutoGoRunner：**

```
libobjc libSystem libz
Security CoreFoundation CoreGraphics QuartzCore ImageIO UIKit WebKit JavaScriptCore
AVFoundation AVKit AudioToolbox Accelerate CoreLocation NetworkExtension IOSurface
```

## 7. 我们的实现计划（一次性落地）

| # | 文件 | 内容 |
| --- | --- | --- |
| ① | `sdk/ios/internal/native/ag_bridge.h` | 76 个 `AgBridge*` 的 C 声明（命名对齐 `_Bridge*` 的职责） |
| ② | `sdk/ios/internal/native/ag_bridge.m` | 实现：触摸/按键/应用/系统/悬浮/采集 |
| ③ | `sdk/ios/internal/native/ag_ax.m` | `AXBootstrap` / `AXSweepNodesJSON`（按确认签名） |
| ④ | `sdk/ios/internal/native/ag_main.go`+`.c` | `GoMain`，dylib 初始化时自调用 |
| ⑤ | `cmd/agovsdk/main.go` | Go 侧入口，编成 `libagovios.dylib` |
| ⑥ | `cmd/runtimeapp/main.go` | `Runtime/app`：`/status` + `/task?cmd=`（127.0.0.1:8989） |
| ⑦ | `host/ios/Sources/*.swift` | 壳：WKWebView + dlopen(dylib) + spawn(Runtime/app) |
| ⑧ | `.github/workflows/ios-sdk.yml` | 一次产出三件套并断言都在包内 |

**构建要点（均已实测）：**

```bash
# 1. 静态归档（Go 原生支持）
go build -buildmode=c-archive -o GoLib/libagovios.a ./cmd/agovsdk

# 2. 包成 dylib（Go 不支持 ios 上的 c-shared，必须 clang）
clang -dynamiclib -arch arm64 -isysroot "$SDK" -mios-version-min=14.0 \
      -Wl,-all_load GoLib/libagovios.a \
      -framework Foundation -framework UIKit -framework CoreFoundation \
      -framework CoreGraphics -framework ImageIO -framework VideoToolbox \
      -framework CoreMedia -framework CoreVideo -framework Security \
      -lresolv -lpthread -lm \
      -o Frameworks/libagovios.dylib

# 3. 任务执行体
go build -buildmode=exe -o Runtime/app ./cmd/runtimeapp

# 4. 壳：不链任何 Go 产物
xcodebuild -project AgovHost.xcodeproj -sdk iphoneos ...
```

## 8. 已废弃的路线（不要再走）

| 路线 | 为什么废弃 |
| --- | --- |
| 壳静态链接 `libagovios.a` | 参考实现的壳不含 Go；链了就要处理 `_cgo_export.o`、`-lresolv`、force_load 等一堆问题，且壳体积暴涨 |
| 三层加载回退（沙盒 dylib → 包内 dylib → 静态实现） | 我们自造的复杂度；参考实现只有 dylib 一条路径 |
| `-buildmode=c-shared` | 实测 `-buildmode=c-shared not supported on ios/arm64` |
| WDA / XCUITest 路线 | 与"完全对标 AutoGo"目标不符，已放弃 |
| `@Environment(\.dismiss)` 等 iOS 15 API | 最低版本 14.0，编译期报 availability |

## 9. 仍待确认（不影响动工）

| # | 未知 | 影响 |
| --- | --- | --- |
| 1 | `GoMain` 的调用者所在的函数（是否 `constructor`） | 决定我们的 dylib 如何自启动 |
| 2 | `AGAppCtlSession` 的帧字节布局 | 只有要兼容他们的壳才需要 |
| 3 | 节点 JSON 的字段名 | 影响脚本跨端复用 |

本地（Intel Mac）查法：

```bash
otool -tvV libgoeval.dylib > /tmp/d.out
grep -n "bl[[:space:]]*_GoMain" /tmp/d.out          # 找到调用点
awk 'NR>=6000 && NR<=6100' /tmp/d.out               # 看调用点所属函数
```

## 10. 复现逆向分析

仓库里的 `reverse/` 放着两个参考二进制（**只用于分析，不进 app 包**）：

```
reverse/libgoeval.dylib   39.7 MB
reverse/AutoGoRunner       0.5 MB
```

手动触发 `.github/workflows/reverse.yml` 可重新产出符号表与反汇编报告（`nm` / `otool`）。
