# 01. AutoGo 2.0.9 完整技术栈、原生库 ABI 与开源复用边界

本文基于对 `autogo.exe`（2.0.9，`7254e13f...`）、5 个内嵌归档源码、`java-runtime` 反编译件及 9 个 Android ARM64 `.so` 静态解析得到的**确凿证据**整理而成。

---

## 1. 五个内嵌归档总览（`autogo.exe` 内部结构）

`autogo.exe` 是一个 Go 1.25 编译的 Windows x64 单文件 CLI（`CGO_ENABLED=0`），尾部/数据段内嵌 5 个 ZIP 归档：

| 归档 | 偏移 / 文件数 | 内容与角色 | 对应我们复刻时的归属 |
|---|---|---|---|
| **archive-01** | `offset=14722208`, 1 文件 | `classes.dex` (12 KB) —— 极简辅助 DEX（设备端轻量命令/探测壳） | 自有 Java 源码重写 |
| **archive-02** | `offset=14822626`, 630 文件 | **Yaegi 源码解释器工程**（编译产出 `libgoeval.so`）：含 `yaegi/` (Go 1.21/1.22 stdlib)、`eval.go`、`debug_adapter.go` (DAP)、`symbols_sdk.go`、`symbols_thirdparty.go`、`webui/runtime/` | 上游 Yaegi 直用 + 自有符号表/DAP/WebUI 桥重写 |
| **archive-03** | `offset=17350854`, 547 文件 | **双平台真实 Go SDK (`AutoGo/`) + 平台运行壳**：Android (`jni_.c`, `export_.go`, `showui_.go`, `Release/main.c`, `cloud17_policy*`, `classes.dex`, `rhino.dex`)；iOS (`export_.go`, `showui_.go`, `STKit.h`, `libSTKit.a`, `AutoGoRunner.app/{AutoGoRunner,agoverlayd,floatball}`, `scriptloader.m`) | 上游开源库直用 + 自有 SDK/Java/ObjC 运行时重写 |
| **archive-04** | APK 模板归档 | `app-release/` **Android APK 宿主模板**：`assets/shell.dex` (11 KB)、`classes.dex` (7.8 MB)、`classes2.dex` (9.0 MB)、`classes3.dex` (4.2 MB)、`res/`、`AndroidManifest.xml` | 自研 Android APK 宿主工程（独立 Gradle 构建） |
| **archive-05** | 项目模板归档 | `AutoGo/` 空声明桩、`go.mod`、`webui/` 模板、`resources/libs/<abi>/*.so`（9 个 ARM64 原生库） | `agov init` 模板 + 自编译原生 `.so` |

---

## 2. 完整技术栈与上游版本指纹

### 2.1 Go 运行时与核心第三方依赖

| 组件 | AutoGo 2.0.9 实测版本 / 证据 | 用途 | 许可证 | 复刻策略 |
|---|---|---|---|---|
| **Go 工具链** | `go 1.25.0`（`archive-02`/`03`/`05` `go.mod`） | SDK、CLI、解释器编译 | BSD-3 | 直接采用 Go 1.25.x |
| **gorilla/websocket** | `v1.5.3` | WebUI 双向事件、设备控制通道 | BSD-2 | **直接复用** |
| **mattn/go-sqlite3** | 内置于 `AutoGo/storages/sqlite3/` | `storages` 键值与 SQLite 本地存储 | MIT | **直接复用** |
| **DHowett/go-plist** | 内置于 `AutoGo/files/plist/` | `files.ReadPlist/WritePlist/GetPlistValue/SetPlistValue`（XML + binary plist） | MIT | **直接复用** |
| **traefik/yaegi** | 内置于 `archive-02/yaegi/`（支持 Go 1.21/1.22 标准库 + 断点调试钩子） | 免编译源码运行与 DAP 单步调试 (`libgoeval.so`) | Apache-2.0 | **直接采用上游源码** + 保留断点扩展 |
| **hajimehoshi/oto + Google Oboe** | 内置于 `AutoGo/media/oto/`（含 `internal/oboe` AAudio/OpenSLES C++ 绑定） | `media.PlayMP3` 跨平台低延迟音频输出 | Apache-2.0 | **直接采用上游源码** |
| **hajimehoshi/go-mp3** | 内置于 `AutoGo/media/gomp3/` | 纯 Go MP3 帧解码 | Apache-2.0 | **直接采用上游源码** |
| **disintegration/imaging** | 内置于 `AutoGo/images/imaging/`（`resize`/`scanner`/`transform`） | 图像缩放、旋转、裁剪 | MIT | **直接采用上游源码** |
| **解释器预置第三方库** | `archive-02/go.mod`：<br>• `github.com/gin-gonic/gin v1.11.0`<br>• `github.com/eclipse/paho.mqtt.golang v1.5.1`<br>• `github.com/tidwall/gjson v1.19.0`<br>• `github.com/liyue201/goqr` | 让免编译脚本可直接 `import` 常用网络/Web/MQTT/JSON/二维码库 | MIT / EPL / BSD | **直接引用同版本模块** |
| **CLI 构建依赖** | `autogo.exe` buildinfo：<br>• `BurntSushi/toml v1.5.0`<br>• `gofrs/flock v0.12.1`<br>• `clbanning/mxj v1.8.4`<br>• `mitchellh/mapstructure v1.4.3`<br>• `aliyun-oss-sdk-v2` / `tencentyun/cos-go-sdk-v5` | 配置解析、并发构建锁、XML/Plist 处理、云端发布 | MIT / Apache-2.0 | 按需选用（`toml` + `flock` 必用） |

### 2.2 C / C++ 原生图形、视觉与打包库

| 组件 | AutoGo 2.0.9 实测版本 / 证据 | Android 形态 | iOS 形态 | 许可证 | 复刻策略 |
|---|---|---|---|---|---|
| **Dear ImGui + cimgui** | **`1.92.4`** (`IMGUI_VERSION_NUM 19240`, `IMGUI_HAS_TEXTURES`, `IMGUI_USE_WCHAR32`) | `libimgui.so` (2.26 MB，EGL + GLESv3) | `libimgui.a` (Metal + MetalKit) | MIT | **直接采用上游 1.92.4 + cimgui** |
| **OpenCV** | **`4.10.0`**（无 VA、无 OpenCL） | `libopencv_core.so` (3.83 MB)<br>`libopencv_imgproc.so` (3.28 MB)<br>`libopencv_imgcodecs.so` (1.65 MB) | 静态库 `libagov_opencv.a` | Apache-2.0 | **直接采用 OpenCV 4.10.0 源码自编** |
| **Tencent NCNN** | `libncnn.so` (4.40 MB，导出 `ncnn_*` C/C++ API，支持 Vulkan/CPU 选项) | `libncnn.so` | `libncnn.a` | BSD-3 | **直接采用 NCNN 上游源码自编** |
| **PP-OCR (PaddleOCR)** | `libppocr.so` (23.36 MB，**内嵌默认模型权重**，依赖 `libncnn.so`) | C ABI：`ppocr_new`, `ppocr_load`, `ppocr_set_target_size`, `ppocr_set_threshold`, `ppocr_ocr`, `ppocr_close` | `libagov_ppocr.a` | Apache-2.0 | **使用 PaddleOCR/NCNN 自编，保持同 C ABI** |
| **YOLO (NCNN)** | `libyolo.so` (0.62 MB，含 `YoloV5Focus` 自定义层，依赖 `libncnn.so`) | C ABI：`newYolo`, `loadModelYolo`, `detectYolo`, `closeYolo` | `libagov_yolo.a` | MIT / BSD | **使用 NCNN 自编，保持同 C ABI** |
| **miniz** | **`11.0.2`** (`Release/miniz.h`) | 编译进 C 启动器用于自解压 ZIP | — | MIT | 可用 Go `archive/zip` 或 C `miniz` |
| **FFT 找图引擎 (`images/match.c`)** | `match.c` / `match_dft.h` / `match_butterflies.h` / `match_engine.h` | CGo 内联编译 | CGo 内联编译 | 待核对（参考规范重写） | 自主实现等价 SIMD/FFT 模板匹配 |
| **点阵字库 (`dotocr/dotocr.c`)** | `dotocr.c` / `dotocr.h` / `engine.go` / `order.go` | CGo 内联编译 | CGo 内联编译 | 自有实现（我们 v3 已有 `dotocr`） | 核对行为细节与排序规则 |

### 2.3 Android Java / 系统框架技术栈

| 组件 | AutoGo 2.0.9 证据 | 职责 | 许可证 | 复刻策略 |
|---|---|---|---|---|
| **Genymobile scrcpy** | `com.genymobile.scrcpy.*`（`AndroidVersions` 覆盖到 `API_35_ANDROID_15`，含 `Workarounds`, `FakeContext`, `VirtualDisplayManager`, `wrappers/*`, `opengl/*`, `audio/*`, `video/*`） | Android 5~16+ 隐藏系统 API 反射、多 ROM 兼容补丁、音视频编码、虚拟屏底层封装 | Apache-2.0 | **直接引入上游 scrcpy 3.x 源码并保留 LICENSE**，将我们自有逻辑放独立包 |
| **Mozilla Rhino** | `AutoGo/core/rhino.dex` (1.19 MB)，`GoJni.rhinoInit` 用 `PathClassLoader` 加载 `com.rhino.EvalEngine` | `rhino.Eval` 动态 JS 执行引擎 + `uiacc_android.js` | MPL-2.0 | **直接采用上游 Rhino JAR + 自有轻量 `EvalEngine` 壳** |
| **AutoGo Server & Binder** | `com.autogo.GoJni`, `com.autogo.binder.*`, `com.autogo.server.*`, `com.autogo.vdm.Main` | JNI 入口、Root→Shell 降权虚拟屏 Binder 服务、屏幕/触摸/无障碍/悬浮窗管理 | 闭源参考 | **按行为规格用自有源码完整重写** |
| **APK 宿主壳 (`app-release`)** | `shell.dex` + `classes1~3.dex` | 完整 Android App 壳（授权引导、悬浮球、WebView、脚本守护、`apkctl` 8989 服务端） | 闭源参考 | **新建独立 Android Gradle 宿主工程自主实现** |

### 2.4 iOS 原生框架与系统技术栈

| 组件 / 框架 | AutoGo 2.0.9 证据 | 职责 | 复刻策略 |
|---|---|---|---|
| **FrontBoard / FrontBoardServices / RunningBoardServices** | `agoverlayd` Mach-O 符号与反汇编 | 外部 App 场景冷启动、已有场景接管、`FBScenePresenter` 呈现与 `CALayerHost` 合成 | 自有 ObjC 源码（`ios/runtime/app/frontboard_scene.m`）对照反汇编补齐 |
| **IOKit / HID Virtual Digitizer** | `IOHIDEventCreateDigitizerEvent` / `FingerEvent` / `IOHIDEventSystemClient*` | 跨 App、多指、虚拟屏坐标触摸注入（不依赖主屏可见性） | 自有 ObjC 源码（`virtual_digitizer.m`）对照状态机补齐 |
| **libAccessibility / AXRuntime** | `_AXUIElementCreateAppElementWithPid`、`AXElement` | 按目标 PID 跨 App 抓取无障碍控件树与执行 Action | 自有 ObjC 源码（`ios/sdk/uiacc/axcore.m`）持续对齐 |
| **VideoToolbox + CoreVideo + IOSurface** | H.264 硬件编码 + 离屏表面读帧 | 高帧率录屏推流与虚拟屏帧采集 | 已有基础，对照补齐外部副屏取帧路径 |
| **Metal + MetalKit** | `libimgui.a` 后端 | iOS 原生 ImGui 悬浮渲染 | 已有基础，对齐 ImGui 1.92.4 |
| **Jetsam Bypass (`memorystatus_control`)** | `scriptloader.m` `BypassJetsam()` | 解除 iOS 后台进程内存上限与优先级限制，防止长跑脚本被杀 | 自有 C/ObjC 入口补齐 |
| **本地签名与打包** | `AutoGoRunner.app` 含 Entitlements（FrontBoard/RunningBoard/AX/HID） | TrollStore IPA / 越狱 DEB 打包与 Mach-O 权限签名 | 已有 `tools/ios-sign` + `agov ios`，补齐 Entitlements 与多进程打包 |

---

## 3. Android 9 个 `.so` 动态依赖拓扑（实测 `DT_NEEDED`）

使用 `llvm-readobj --dynamic-table` 解析 `archive-05/resources/libs/arm64-v8a/` 全部 9 个库，得到精确依赖关系：

```text
libppocr.so (23.36 MB) ──▶ libncnn.so (4.40 MB) ──▶ [系统库: android, jnigraphics, log, m, dl, c]
libyolo.so  ( 0.62 MB) ──▶ libncnn.so (4.40 MB)

libopencv_imgcodecs.so (1.65 MB) ──▶ libopencv_imgproc.so (3.28 MB) ──▶ libopencv_core.so (3.83 MB) ──▶ [libz + 系统库]

libimgui.so ( 2.26 MB) ──▶ libc++_shared.so (1.71 MB) + [libEGL, libGLESv3, libandroid, liblog]

libgoeval.so (15.23 MB) ──▶ 仅依赖 [libdl, libc]
    ※ 重要发现：libgoeval.so 虽然以 .so 命名，但 ELF Entry=0xF28F38，是 PIE 可执行文件！
      原因：Android 10+ (API 29+) 禁止在 /data/data/<pkg>/ 执行普通文件，
      但允许执行 APK 解压到 nativeLibraryDir 下符合 lib*.so 命名规范的可执行 ELF。
```

> **工程启示**：我们复刻 `-only-used-so` 裁剪和 APK 打包时，必须同时保留两套能力：
> 1. 递归扫描用户编译出的 `libscript.so` 的 `DT_NEEDED` 闭包，只打包真正被链接到的 `.so`（例如没用 OCR 就不打 23MB 的 `libppocr.so`）；
> 2. 解释器模式（`libgoeval.so`）作为一个独立的 Go PIE 产物命名为 `lib*.so`，才能在 Android 10~16 的 APK 宿主内直接 `execve` 运行。

---

## 4. 复刻时的三层代码归属红线

| 层级 | 归属方式 | 范围 |
|---|---|---|
| **Tier 1：上游开源直用** | 从官方上游仓库拉取对应版本，完整保留 `LICENSE` 与版本记录 | `scrcpy`、`Dear ImGui 1.92.4 + cimgui`、`OpenCV 4.10.0`、`NCNN`、`PaddleOCR`、`go-sqlite3`、`go-plist`、`gorilla/websocket`、`oto + Oboe + gomp3`、`imaging`、`Rhino`、`Yaegi`、`miniz` |
| **Tier 2：规格对齐 + 自有源码重写** | 1:1 对齐架构设计模式、兼容矩阵、状态机、协议帧格式与 API 语义，用我们自己的 Go/Java/C/ObjC 源码实现并配回归测试 | `core` 统一抽象层、`businesspause`、Android Java 运行时与 Root→Shell Binder 服务、APK 宿主工程、iOS `AutoGoRunner`/`agoverlayd`/`floatball` 等价运行时、`agov` 全量 CLI |
| **Tier 3：不引入的黑盒内容** | 明确剥离，不纳入任何生产构建 | AutoGo 私有商业授权/账号校验、原始闭源二进制（`libSTKit.a`、`autogo.exe`、`app-release` 原始 DEX 等仅存参考目录做静态分析） |
