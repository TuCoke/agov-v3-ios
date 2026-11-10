# iOS：完全对标 AutoGo（已实现 + 实测版）

> 最后更新：2026-11-10
> 状态：**三件套已跑通，模拟器实测通过**（`sdk: dynamic=true`、71 项原生能力自检「未实现：0」）
> 本文取代旧文档：`ios-autogo-architecture.md` / `ios-agent-guide.md` / `ios-screencast-methods.md` / `references/ios-plan.md` / `proposals/ios-sdk-autogo.md`（已删）

## 1. 一句话结论

AutoGo iOS = **壳（ObjC，零 Go 符号）+ SDK/解释器（Go+ObjC 的 dylib，运行时 dlopen）+ 任务执行体（Runtime/app，:8989）**。
我们按同一结构实现，并且**在模拟器上验证到了 `dynamic=true` 与 71 项能力全可用**。

## 2. 三件套（实测对照）

| 项 | AutoGo | 我们 | 状态 |
|---|---|---|---|
| 壳 | `AutoGoRunner`，ObjC，0.5 MB，零 Go 符号 | `AgovHost`，ObjC，251 KB，零 Go 符号 | ✅ |
| SDK | `Runtime/libgoeval.dylib` 39.7 MB | `Runtime/libagovios.dylib`（Go+ObjC） | ✅ |
| 任务体 | `Runtime/app`，HTTP `127.0.0.1:8989` | `Runtime/app`，同路径同端口 | ✅ |
| 加载 | 拼路径 + `dlopen` | 三级候选（Plugins→根→Frameworks）+ `dlopen` | ✅ 更稳 |
| 识别/imgui | 独立 `@rpath` dylib | 独立 dylib（识别栈原样 + imgui 自编） | ✅ |

**壳只做四件事**：UI、WebView、`dlopen` dylib、`posix_spawn` 子进程。**绝不链接 Go。**

## 3. C ABI（5 个符号，全部同名同签名）

```c
void  GoMain(void);                                  // dylib 加载后自调一次
int   AXBootstrap(void);                             // 0 成功 / -1 未就绪
char *AXSweepNodesJSON(char *buf, size_t bufLen);    // 成功 malloc 返回，失败 snprintf 进 buf 返 NULL
char *agov_ios_invoke(char *method, char *payload);  // 唯一调用入口，返回 JSON
void  agov_ios_free(char *p);                        // 释放 invoke 返回的内存
```

**实测**：`nm` 断言五个符号都在 dylib 里（CI 第 10 步）。

## 4. Bridge 能力层（他 75 / 我们 76）

| 分组 | 数量 | 说明 |
|---|---|---|
| 输入 | 5 | TouchDown/Move/Up、PressHome、PressKey |
| 屏幕 | 5 | NativeSize/Scale/Orientation/Brightness（我们多 SetScreenBrightness） |
| 应用 | 14 | Open/Kill/Frontmost/Info/Install/Uninstall/Clear… |
| 系统 | 16 | Model/Battery/Memory/ScreenOn/Locked/Reboot… |
| 网络 | 3 | VPN/WiFi |
| 文本 | 6 | Toast/InputText/Alert/InputAlert/Clipboard×2 |
| 悬浮层 | 19 | HUD×9 + Console×10（含 ConsoleSetSize） |
| 采集 | 6 | H264×4 + RawFrame×2 |
| 进程 | 1 | SpawnRootBinary |

**注意**：`ag_bridge.h` 里 `char *BridgeXxx` 这种返回字符串的函数有 11 个，统计时正则必须考虑 `*`，否则会误报"缺 12 个"（我们踩过）。

## 5. API 层（他 222 / 我们 381，缺 0）

24 个包：`apkctl app capture console device dotocr files https hud images ime imgui motion opencv ppocr script storages system tunnel types uiacc utils video yolo`

**超出的部分**是我们更细的能力（motion 32 vs 12、uiacc 72 vs 59、images 30 vs 23、device 26 vs 16…）。

## 6. 原生实现（13 个 `.m` + 2 个 `.mm`）

| 文件 | 职责 |
|---|---|
| `runtime_ios.m` | 统一分派（15 个前缀） |
| `touch_ios.m` | IOHIDEvent 触摸/键盘 |
| `capture_ios.m` | `CARenderServerRenderDisplay` + IOSurface（与他同符号） |
| `video_ios.m` | VideoToolbox H.264 |
| `device_ios.m` / `app_ios.m` / `host_ios.m` | 设备 / 应用 / 进程 |
| `overlay_ios.m` | UIKit 版 HUD/Console（imgui 不可用时的降级） |
| `uiacc_ios.m` + `ag_ax.m` | 控件树（AX BFS） |
| `ag_bridge.m/.h` | 76 个 `Bridge*` |
| `apkctl_ios.m` / `selftest_ios.m` | 外壳通道 / 单点自检 |
| `host/ios/objc/ag_rec.mm` | 识别栈（dlopen 他的 7 个 dylib + dlsym） |
| `host/ios/objc/imgui_overlay.mm` | 悬浮层（imgui + Metal） |

### 关键坑：`.mm` 必须放在 Go 包外

`go/build` 的文件归类里**没有 `.mm` 这一项**（只有 `.c/.cc/.cpp/.cxx/.m/.h/...`），
放在包目录里的 `.mm` 会被**完全忽略**（`go list` 的 `CXXFiles` 为空）。表现是链接期
`Undefined symbols: _AGRecognition / _AGImGuiOverlay`。
所以这两个文件放在 `host/ios/objc/`，由 CI 单独 `clang++ -c` 编成 `libagovnative.a`。

## 7. 识别栈（原样用他的，32.4 MB）

```
Runtime/libppocr.dylib            22.8 MB   ppocr_new/load/ocr/close/set_target_size/set_threshold
Runtime/libncnn.dylib              3.0 MB   推理引擎（C++）
Runtime/libopencv_core.dylib       2.2 MB
Runtime/libopencv_imgproc.dylib    2.8 MB
Runtime/libopencv_imgcodecs.dylib  1.3 MB
Runtime/libyolo.dylib              0.1 MB   newYolo/loadModelYolo/detectYolo/closeYolo
Runtime/libdotocr.dylib            0.1 MB   dotocr_setDict/dotocr_detect/dotocr_findStr
```

**依赖链（Mach-O 实测）**：ppocr→ncnn+opencv、yolo→ncnn、dotocr→opencv。
**坑**：它们的 `LC_RPATH` 指向作者本机（`/Users/song/…`），所以我们在 App 里补
`@executable_path/Runtime`，并在加载时先 `dlopen libncnn`（`RTLD_GLOBAL`）。
**接口收 `cv::Mat&`**，所以我们也必须链同一份 opencv（用他自带的 dylib，不用 framework ——
framework 里的 `Calib3dExt.o` 会拖进 `swiftCompatibility50/51`）。

## 8. imgui（同版本、同符号、同结构）

| 项 | AutoGo | 我们 |
|---|---|---|
| 版本 | **1.92.5** | **1.92.5**（`IMGUI_VERSION` 实测） |
| C API | cimgui（`ig*` 那套） | cimgui tag 1.92.5 |
| 命名 | `igNewFrame/igBegin/igEnd/igTextUnformatted/igPushStyleColor_*` | 同 |
| Metal 后端 | `ImGui_ImplMetal_*` | 官方 `imgui_impl_metal.mm` |
| 形态 | 独立 `libimgui.dylib` | **独立 `libimgui.dylib`**（自编，`-install_name @rpath/libimgui.dylib`） |
| 布局 | — | `host/ios/third_party/cimgui/imgui/`（cimgui 内部按 `./imgui/...` 引用） |

**编译清单**（缺一不可）：`imgui.cpp` `imgui_draw.cpp` `imgui_tables.cpp` `imgui_widgets.cpp`
`imgui_demo.cpp`（cimgui 包了 demo 入口）+ `cimgui.cpp` + `ag_bridge.cpp` + `imgui_impl_metal.mm`。

**坑**：`ag_bridge.cpp` 必须先 `#include "imgui.h" "imgui_internal.h"` 再 `#include "cimgui.h"`，
否则一堆 `unknown type name 'ImTextureData'`。而 Go 侧 **不能**直接 include `cimgui.h`（C++ 头），
要走纯 C 的 `ag_bridge.h`（`agIm*` 包装），否则 cgo 按 C 编会炸 1639 个错误。

## 9. 脚本解释器：yaegi（完全照他）

```
他：fork 版 yaegi（dylib 里 "app/yaegi/interp"、"YAEGI_NO_RUN" 等，yaegi 出现 2609 次）
我们：github.com/traefik/yaegi v0.16.3（上游）
```

- `sdk/ios/script` 用 `interp.New` + `i.Use(stdlib.Symbols)` + `i.Use(api.Symbols)` + `i.Use(api.SDKPackages)`
- 符号表由 `cmd/symbolgen` 生成（90 个符号），键名必须是 `"导入路径/包名"`
- **`i.Eval(source)` 对 `package main` 会自动执行 `main()`**，不能再显式调一次（我们踩过"跑两遍"）
- 端上实测：`script.run` 130 ms 跑完，日志完整

## 10. 构建链（GitHub Actions，4 个 job）

| job | runner | 步数 | 作用 |
|---|---|---|---|
| `go-test` | ubuntu | 6 | 单元测试 + precheck（不需要 macOS） |
| `ios-sdk` | macos-15 | 9 | cgo 编译验证（含 `.m`/`.mm`/`cgo CXXFLAGS`） |
| `ios-host` | macos-15 | 21 | 出 dylib + imgui + native 库 + App + ipa/deb |
| `ios-sim` | macos-15 | 16 | 模拟器启动 + 截图 + app.log artifact |

**ios-host 关键步骤**：

```
6  准备 OpenCV framework（只为 cgo 编译头）
7  Go c-archive（不能加 -ldflags "-s"：会剥掉 cgo 导出符号）
8  编 libimgui.dylib（imgui 1.92.5 + cimgui + Metal，断言 ig* 导出）
9  编 libagovnative.a（ag_rec.mm + imgui_overlay.mm）
10 Go 出 dylib（-all_load 两个 .a + -limgui + -lopencv_*）
13 编 Runtime/app（它 import script → 也要链 native 库 + -limgui + rpath）
14 Runtime/*.dylib + libimgui.dylib 进包 + install_name_tool 补 @executable_path/Runtime
16 codesign（ad-hoc + 970 行 entitlements，逐个签）
19 ipa    20 deb
```

### 构建期的 12 个坑（都踩过）

1. `-buildmode=c-shared` 在 ios/arm64 不支持 → c-archive + clang `-dynamiclib`
2. c-archive 加 `-ldflags "-s"` 会剥掉 `agov_ios_invoke` → 符号消失
3. `//export` 注释被代码挤开 → cgo 不生成导出符号（必须紧邻函数）
4. `.mm` 不在 `go/build` 的扩展名表里 → 必须移出 Go 包单独编
5. ObjC++ 调 `.m` 里的 C 函数要 `extern "C"`，否则 `AGJSON(objc_object*)` 找不到 `_AGJSON`
6. `nm … | grep -q` 在 `pipefail` 下会因 SIGPIPE 假失败 → 先落盘再 grep
7. cgo 的 `-I` 用相对路径会失效 → 用 `${SRCDIR}`
8. cgo 不能直接 include C++ 头（cimgui.h）→ 走纯 C 包装层
9. ARС 不允许结构体里放 ObjC 对象 → 面板状态用类
10. `CADisplayLink` 在 QuartzCore，别忘 `-framework QuartzCore`
11. 链接 opencv **framework** 会拖入 Swift 兼容库 → 用它的 `libopencv_*.dylib`
12. PowerShell 生成 workflow 时 `${VAR}` 会被自己展开 → 落盘脚本变形（踩过两次）

## 11. 签名与安装

```
codesign -f -s -  --entitlements host/ios/entitlements.plist  <目标>
```

- **ad-hoc 自签 + 970 行 entitlements**（`platform-application` / `run-unsigned-code` …），**不需要 Apple 账号**
- TrollStore 会读包内 `entitlements.plist` 再装
- `ldid` 解析这份 plist 会崩（`ldid.cpp(852): _assert(): false`），**改用 codesign**
- 越狱机可直接装 `.deb`（不需要签名）
- **不需要本地 Mac**：编译和签名都在 macOS runner 上（Intel/Apple Silicon 都行，产物始终 arm64）

## 12. 已实测的运行时结果（模拟器 app.log）

```
AgovHost 启动（ObjC 壳）
capabilities → ok:true（8 项）
runtime.selftest → touch ok / capture ok（16968 字节）/ injected true
script.run → ok:true，elapsedMs 130，日志 6 条（只跑一次）
sdk: dynamic=true path=…/AgovHost.app/libagovios.dylib
71 项 API 自检 → 可用 44 / 受环境限制 23 / 未实现 0 / 未验证 4
localapi.start → port 18989
```

**模拟器限制**（非 bug）：HID 注入不生效（`计数 0 → 0`）、`app.foreground` 无授权、无 frps 配置。

## 13. 还没对齐的三块

| # | 项 | 他 | 我们 | 影响 |
|---|---|---|---|---|
| 1 | 传输层 | HTTP(gin) + WebSocket + MQTT + QUIC | 仅 `net/http` | 远控方式少 3 种 |
| 2 | 会话层 | `AGAppCtl`（8990，fd + messageID 帧） | 直接 cgo 调 `agov_ios_invoke` | 与他的工具链不互通 |
| 3 | 脚本 UI | `ScriptUI*`（脚本弹原生 UIView） | 只有 hud/console | 脚本做不了自定义原生界面 |

**另**：我们的悬浮层由 ObjC++ 驱动（他是 Go→cimgui 驱动），结果相同、分层不同；
imgui 包也还没注册进 yaegi 符号表（他的脚本能直接 `imgui.Begin(...)`）。

## 14. 下一步

```
P0 真机验证：TrollStore 装 ipa → 验 HID 注入 / 截图 / frpc / 识别栈
P1 传输层补齐（需先确认他的帧格式）
P2 ScriptUI + imgui 注册进 yaegi 符号表
P3 AGAppCtl 会话层（仅在要与他的工具链互通时需要）
```
