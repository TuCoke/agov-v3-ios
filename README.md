# v4 SDK

iOS 编译命令、版本号与 CI 打包模式见 [v4 iOS 编译说明](ios/BUILD-V4.md)。

当前分支为 v4。2026-12-10 的 iOS 宿主编译、IDEA 接入、USB 检查和验证边界见 [本次记录](ios/V4-IOS-IDE-20261210.md)，五屏测试源码见 [测试示例](ios/examples/ide-five-screen-performance)。下文保留早期 v3 建设记录，历史命令不代表当前 v4 开发入口。

## 源码入口

| 要找的内容 | 目录 |
| --- | --- |
| Android Go SDK（motion、images、uiacc、imgui 等） | [android/sdk](android/sdk) |
| iOS Go SDK（同名包的 iOS 实现） | [ios/sdk](ios/sdk) |
| Android Java 运行时 | [android/java](android/java) |
| Android JNI 主入口（加载、启动、命令交换） | [display_android.c](android/sdk/internal/bridge/display_android.c) |
| Android H.264 的 JNI 数据回调 | [packet_android.c](android/sdk/core/packet_android.c) |
| Android 启动器、示例、测试 | [Release](android/Release)、[examples](android/examples)、[tests](android/tests) |
| iOS 启动器、ImGui 原生实现、示例 | [runtime](ios/runtime)、[imgui](ios/imgui)、[examples](ios/examples) |
| 构建脚本 | [tools](tools) |
| AutoGo 发布版参考，包括原始 jni_.c | [参考目录](third_party/autogo-reference) · [jni_.c](third_party/autogo-reference/android/sdk/jni_.c) |

两个平台各自维护完整的 `gomaton.dev/sdk` 模块。构建时只选一个目录，用户脚本的 import 保持一致。Android 项目模板中的 `sdk` 是 IDE 壳，生成的文件集中在 `out/`。

参考输入位于 `third_party/autogo-reference`，文件逐个取自 v2 提交 `7eeefaff59d493d9a5d7027f58525f302c5ef464` 的同名目录。

| 导入范围（相对于 `third_party/autogo-reference/`） | 用途 |
|---|---|
| android/sdk | 发布版 Go SDK、Go/JNI 入口、Android 启动器、配套 DEX，以及 SDK 内嵌文件 |
| ios/AutoGo | 发布版 iOS SDK 及其配套静态库 |
| ios/export_.go、showui_.go、roots.pem、shell/scriptloader.m | iOS 入口及宿主加载参考 |

本阶段未引入项目模板、整套宿主、解释器副本和反编译分析目录。后续如需使用，按对应模块从同一基线单独引入。参考目录中的 DEX、静态库和悬浮窗补丁保留原始二进制格式。

## 编译 Android 基线示例

在仓库根目录使用 Python 3、Go 1.25.0 或兼容版本和 Android NDK r27c：

```powershell
python tools/build_android_smoke.py --ndk "D:/Program Files/OpenIDEA/android/ndk-r27c"
```

输出为 `out/android-smoke`，目标为 Android ARM64、API 28。脚本在临时目录用本地 Go 模块编译示例与 JNI 入口，再把脚本库和参考 DEX 打进原始 C 启动器。示例会读取主屏尺寸，并用合成图片检查字库能否找到位于 (4,6) 的字形。设备端执行时使用可写、路径不含空格的专用目录，启动器会在其中展开资源。这个示例用于建立参考行为基线，后续 v3 自有实现可以在同样输入下对照。

## Android 目录与打包约定

v2 归档中的 Android 参考材料分为四组。v3 目前导入了第一组。这里列出的是构建所需的文件布局，AutoGo 原作者的开发仓库布局尚未核实。

| 参考目录（相对于 `third_party/autogo-reference/`） | 用途 |
|---|---|
| `android/sdk/AutoGo/`、`android/sdk/Release/` 和 `android/sdk` 下的入口文件 | 真实 Go 模块、启动器构建输入、脚本与 JNI 入口，作为一个工具链版本交付 |
| `android/project-template/` | 初始化项目用的 Go 模块、API 壳、WebUI 模板及分 ABI 资源 |
| `android/app-template/app-release/` | APK 宿主模板 |
| `android/interpreter/` | 解释器、符号和调试适配 |

v3 构建器分别选择 `android/sdk` 和 `ios/sdk`。Android 已有方法从 v2 迁移，iOS 的 Go 与 Objective-C 适配层来自参考树，原先由 STKit 提供的桥接操作改由 ios/sdk/core 下随 cgo 编译的 Objective-C 源码实现。

### Android 构建与采集

`tools/build_android.py` 编译用户脚本、Java 源码、Rhino 和启动器，产出 ARM64 ELF。通过 `--libs` 或 `AGOV_ANDROID_LIBS` 指定同版 ARM64 原生库目录。构建器递归读取 ELF 的 DT_NEEDED 并嵌入目录中的匹配库。SDK 的系统桥与当前脚本共享本次生成的 DEX。独立副屏预览还依赖移植的原生库和辅助 DEX。

Java 入口在 `android/java/dev/agov/runtime/`，显示查询和 AVC 分别在 `platform/display/`、`platform/capture/`。镜像兼容分支在 `compat/DisplayMirror.java`。已有框架操作位于 `com/autogov/utils/`。H.264 由 MediaCodec 编码，经 JNI 把编码器输出复制给 Go。Go 回调按 displayId 标识来源，数据所有权归 Go；编码会话由内部调用方的 context 管理。

### iOS 源码

宿主入口在 `ios/runtime/main.m`。公开包的签名以 iOS 参考版本为准，例如 `device.GetDisplayInfo()` 返回 scale 和角度。H.264 使用 VideoToolbox；输入按 BGRA 行跨度复制，输出按 Annex B 组织并进入 Go 回调。跨应用取屏、输入等能力仍受系统版本和宿主身份约束。当前未进行 iOS 真机验收。

### iOS 首批源码核对

依据 v2 的 `v2/third_party/autogo-reference/analysis/ios-2.0.3-stkit-reconstruction/STKit.partial.m` 和同目录的方法清单，并对照 v3 保存的 iOS 发布版 Go 封装。还原文件中的“已编译为 ARM64 对象”记录的是参考对象的状态；v3 的设备行为需要单独验收。

- `ios/sdk/core/device_info_ios.m` 实现型号、系统版本、电量、电池状态、亮度、亮屏估算、总内存、可用内存、剪贴板读写十个桥函数。可用内存按 free 与 inactive 页数计算，Go 设备 API 返回 KiB。未知电量返回 -1。亮屏估算沿用亮度大于零的判断，无法区分锁屏与亮度为零的其他情况。
- `ios/sdk/device/display_ios.go` 统一调用 `core.DeviceGetDisplayInfo`，分辨率、scale 和方向均从 SDK 的同一套屏幕几何信息读取。该几何实现从 display_ios.m 读取系统显示状态，方向与截图对应关系需要 iPhone 验收。
- `ios/examples/ios-display/main_ios.go` 增加只读验收入口，检查设备信息、显示参数、电池和内存返回范围。剪贴板需要单独在前台验证，读写可能受系统的粘贴授权约束。
- 这一批仅在电脑上用 iPhoneOS SDK 做 Objective-C 语法检查和 Go iOS/ARM64 文件选择检查。截图与触摸桥、应用控制、节点及预览需按各自的原生依赖逐项核对。
## Android JNI 对照

参考版本的三个文件要一起读：[jni_.c](third_party/autogo-reference/android/sdk/jni_.c) 接 Java 回调，[export_.go](third_party/autogo-reference/android/sdk/export_.go) 转交 Go SDK，[core.h](third_party/autogo-reference/android/sdk/AutoGo/core/core.h) 缓存 Java 方法及签名，供 Go 反向调用 Java。

| 参考入口 | v3 对应位置与验证范围 |
| --- | --- |
| JNI_OnLoad、GoMain | [display_android.c](android/sdk/internal/bridge/display_android.c) 缓存 VM 和方法，ScriptMain.runScript 调用 [AGOVRun](android/export_.go) |
| ProcessImageReader、ProcessBitmap | [VirtualScreens.java](android/java/com/autogov/utils/VirtualScreens.java) 读取副屏 ImageReader，按行处理像素；[frame.Screen](android/sdk/internal/frame/screens.go) 供应主副屏帧。两种参考回调的输入格式、异常路径尚未逐项比对 |
| ProcessH264Stream | [packet_android.c](android/sdk/core/packet_android.c) 接收带 displayId 的 DirectByteBuffer，检查 offset、length，再交 Go 回调 |
| ProcessAudioStream | 参考接口传 AAC 字节、PTS、isConfig。v3 的 API 对照仍登记音频启动、停止和回调为缺失 |
| AlertCallback | [ScriptAlert.java](android/java/com/autogov/utils/ScriptAlert.java) 走 open/poll 取回结果。参考的 core.AlertCallback 入口仍有差异 |
| FloatwinPatch | 参考 JNI 入口转交同名 Go 函数。v3 已有副屏预览，通用悬浮窗兼容行为仍需单独验证 |
