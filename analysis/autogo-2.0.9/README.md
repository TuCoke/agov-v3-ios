# AutoGo 2.0.9 逆向分析与复刻蓝图（Phase 0）

本目录沉淀对 **AutoGo 2.0.9**（Windows 更新包 `autogo.exe` + 5 个内嵌归档 + Android/iOS 二进制样本 + 官方文档）的系统化逆向分析、兼容矩阵、协议规范，以及我们 v3 自主实现（开源组件直用 + 架构与兼容逻辑自有源码重写）的落地蓝图。

> **目录隔离约定**：本目录只存放纯文本分析文档、架构图、兼容矩阵与协议表，**不存放任何第三方原始二进制，也不参与 `android/sdk`、`ios/sdk` 或 `tools/agov` 的编译构建**。

---

## 样本基准（SHA-256 锁定）

| 样本 | 路径 | 大小 | SHA-256 / 备注 |
|---|---|---|---|
| AutoGo 2.0.9 CLI 本体 | `E:\hb\qq\AutoGo_2.0.9_更新包_Windows\files\autogo\bin\autogo.exe` | 213,469,696 B | `7254e13f61f41035be735263aa6c554e7776f200f6b0c7d3140fd7c176ac8ed7` |
| 官方 SDK 文档与 CLI/WebUI 规范 | `E:\hb\qq\AutoGo_2.0.9_更新包_Windows\files\autogo-docs\`<br>`...\bundled-skills\autogo\` | 23 份 SDK 文档 + 3 份规范 | 公开 API、参数语义与 CLI 行为基准 |
| OTA 更新服务端 | `E:\hb\qq\AutoGo_2.0.9_更新包_Windows\files\autogo\server\` | `autogo-update-server.zip` (6.0 MB) + `linux-amd64` (6.7 MB) | 服务端更新协议参考 |
| 内嵌 5 归档可读源码 & 反编译 Java | `third_party/autogo-reference/releases/2.0.9/20261209-readable/` | 2,025 文件 (~42 MB) | `archive-02`(Yaegi)、`archive-03`(SDK+平台壳)、`archive-04`(APK 资源)、`archive-05`(项目模板)、`java-runtime` |
| 关键二进制静态样本 | `third_party/autogo-reference/releases/2.0.9/20261209-native-samples/` | 20 个核心样本 + ARM64 反汇编证据 | `libSTKit.a`、`AutoGoRunner`/`agoverlayd`/`floatball`、Android DEX、9 个 ARM64 `.so` |

---

## 文档导航

| 文档 | 内容摘要 | 状态 |
|---|---|---|
| [01-tech-stack-and-licenses.md](./01-tech-stack-and-licenses.md) | 完整技术栈清单、精确上游版本、9 个 Android `.so` 依赖图、开源直用 vs 自有重写边界 | 已完成 |
| [02-architecture-and-patterns.md](./02-architecture-and-patterns.md) | 核心架构与设计模式（`core` 统一收口、`businesspause` 协作式暂停、进程模型、JNI/Socket/Binder 帧协议） | 已完成 |
| [03-cli-and-packaging/cli-commands-and-protocol.md](./03-cli-and-packaging/cli-commands-and-protocol.md) | `autogo.exe` 全部命令、设备/屏幕/截图/节点直连协议与 OTA 更新服务端 | 已完成 |
| [03-cli-and-packaging/build-and-apk-pipeline.md](./03-cli-and-packaging/build-and-apk-pipeline.md) | Android 多 ABI、APK 重打包/签名、`-only-used-so`、garble 混淆、iOS IPA/DEB 构建链 | 已完成 |
| [03-cli-and-packaging/yaegi-and-webui.md](./03-cli-and-packaging/yaegi-and-webui.md) | `archive-02` (`libgoeval.so`) Yaegi 源码解释器、DAP 断点调试适配器、WebUI 自动注入桥 | 已完成 |
| [04-android-compat/os-version-matrix.md](./04-android-compat/os-version-matrix.md) | Android 5~17 (API 21~37) 隐藏 API 反射与 `scrcpy` 兼容底座 | 已完成 |
| [04-android-compat/rom-and-device-workarounds.md](./04-android-compat/rom-and-device-workarounds.md) | 小米/OPPO/vivo/华为/荣耀/三星/文石/模拟器/云手机 (`cloud17_policy`) 逐项兼容策略 | 已完成 |
| [04-android-compat/vdisplay-and-binder.md](./04-android-compat/vdisplay-and-binder.md) | Root→Shell (`uid=2000`) 降权虚拟屏 Binder 服务、`DisplayHandoff`、防污染、AAudio 静音 | 已完成 |
| [04-android-compat/input-and-capture.md](./04-android-compat/input-and-capture.md) | `uinput` vs `InputManager`、`ImageReader`/`SurfaceControl`、H.264、系统音频采集与 `ime` 三层输入 | 已完成 |
| [04-android-compat/apk-host-shell.md](./04-android-compat/apk-host-shell.md) | `archive-04` APK 宿主壳（`libsu`/`Shizuku`/`IME`/Rhino）、`apkctl` (8989) 协议与热更新 | 已完成 |
| [05-ios-internals/architecture-3-binaries.md](./05-ios-internals/architecture-3-binaries.md) | `AutoGoRunner` + `agoverlayd` + `floatball` 三进程架构、`/tmp/autogo_overlay.sock` 双通道协议 | 已完成 |
| [05-ios-internals/stkit-api-spec.md](./05-ios-internals/stkit-api-spec.md) | `libSTKit.a` 70+ 符号全量规格与系统框架映射 | 已完成 |
| [05-ios-internals/frontboard-scene-takeover.md](./05-ios-internals/frontboard-scene-takeover.md) | `agoverlayd` FrontBoard 场景创建、`AGVUIInitServer` BoardServices 动态初始化与销毁契约 | 已完成 |
| [05-ios-internals/touch-ax-and-capture.md](./05-ios-internals/touch-ax-and-capture.md) | Virtual Digitizer、`CAFilter colorMatrix` 隐藏预览透明触摸、跨 App AX、`virtualCaptureInto` 直采 | 已完成 |
| [05-ios-internals/stability-and-entitlements.md](./05-ios-internals/stability-and-entitlements.md) | `BypassJetsam`、`roots.pem` 兜底、防息屏线索、9 大 Entitlements 权限矩阵 | 已完成 |
| [06-gap-matrix-vs-v3.md](./06-gap-matrix-vs-v3.md) | AutoGo 2.0.9 vs 我们 v3 (`8db77f9`) 的逐项差距矩阵（P0 / P1 / P2） | 已完成 |
| [07-migration-blueprint.md](./07-migration-blueprint.md) | 我们自有源码分阶段复刻实施蓝图（Phase 1 → Phase 5）与真机验收标准 | 已完成 |
| [08-v4-architecture-plan.md](./08-v4-architecture-plan.md) | **AutoGov v4 完整架构设计与演进方案**（结合 v3 资产复用与 2.0.9 全量对标） | 已完成 |
| [09-openidea-v4-and-contract-plan.md](./09-openidea-v4-and-contract-plan.md) | **OpenIDEA v4 架构方案与 SDK ↔ IDE 7 大冻结契约 + 5 波次协同计划** | 已完成 |
