# Go CLI 构建、运行与便携版

## 维护入口

所有 Android、iOS 项目编译、资源处理、设备连接、上传、启动和停止逻辑维护在 `tools/agov`。产品链路不调用 Python，不分发 Python 运行时，也不调用 AutoGo 编译器后端。Go CLI 仍调用 Go 编译器、JDK/D8、Clang、系统链接器等原生工具。

Android 的真实 SDK 为 `android/sdk`，iOS 的真实 SDK 为 `ios/sdk`。初始化项目使用各平台的 `ide-sdk` 公开声明，通过 `require gomaton.dev/sdk v0.0.0` 和 `replace gomaton.dev/sdk => ./sdk` 补全。构建时私有工作区或 modfile 指向真实实现，不将原生实现混入用户项目。

| 文件 | 职责 |
|---|---|
| `agov/android_native.go` | Java/Dex、Go 动态库、原生预览、ELF 依赖闭包及启动器构建 |
| `agov/ios_native.go` | 私有项目快照、SDK 映射与 Go 脚本入口 |
| `agov/ios_builder.go` | Apple 工具链、Go 归档、UIKit 链接、版本号、签名校验和 IPA |
| `agov/ios_resources.go` | 项目资源归档和嵌入，保留共享 SDK 资源 |
| `agov/ios_assets.go` | 图标和打包参数校验 |
| `agov/ios_device.go` | 使用原生 Go USB 工具连接自有宿主，上传并控制脚本 |
| `agov/ios_push.go` | 兼容宿主源码解释服务的长度分帧、日志和退出回执 |
| `agov/ios_ci.go` | 模拟器选择、录像像素检查与验收报告 |
| `agov/kit.go` | 便携版组装、包内双平台构建检查、ZIP 与 CRC 校验 |
| `ios-sign` | Go 实现的本地签名工具；不替代 Apple 开发证书 |

## 编译与使用

```text
go -C tools/agov test ./...
go -C tools/agov build -o ../../out/agov.exe .

agov init <Android 项目目录>
agov build -t arm64-v8a
agov run -s <Android 序列号>

agov ios init
agov ios sdk
agov ios ipa
agov ios connect [UDID]
agov ios run
agov ios stop
agov ios status
agov ios logs
```

项目命令在对应项目目录执行。iOS 编译设置 `AGOV_V3_ROOT`、`AGOV_IOS_TOOLCHAIN_ROOT`；便携版会自动定位配套目录。USB 工具 `ios.exe` / `ios` 放在 CLI 同目录，或用 `AGOV_IOS_DEVICE_TOOL` 指定。连接、状态、日志和停止不要求安装编译工具链。

`agov ios host` 编译手机宿主；验收宿主可执行：

```text
agov ios host {"Probe":true,"FrontBoard":true,"Role":"host"}
```

已合并远端的宿主源码解释执行层，客户端改为 `agov ios push <转发后的 host:port> <main.go>`，不再保留 Python 客户端。宿主解释服务仅监听本机 18920 端口，可由原生 Go USB 工具转发；不对局域网开放匿名代码执行。该解释层当前只注册 vdisplay、app、utils 和内部兼容桥，不能代替覆盖整个 SDK 的编译运行链路。普通项目继续使用 `agov ios run`，不需要这个服务。项目 IPA 不链接解释服务，避免引用只存在于验收宿主的 Go 导出符号。

版本下限和 CI 基线来自 `ios/build-version.json`。本地在 `~/.agov/ios-build-number` 文件锁内结合已有输出递增；CI 通过 `agov ios version` 按运行编号计算。固定构建版本可显式设置 `AGOV_IOS_BUILD_NUMBER`，不得低于已发布基线。完整规则与 FrontBoard 构建参数见 [v4 iOS 编译说明](../ios/BUILD-V4.md)。

## 便携版和缓存

IDE 仓库 `Build-Mobile-IDE.cmd` 引导编译 Go CLI，然后执行 `agov kit package`。配置文件为 `scripts/agov-portable/package.config.json`，不提交本机配置。保留的 PowerShell 包装脚本只调用同一 CLI。

Android Java/Dex 缓存按源码、编译器输入和 Java 环境计算指纹，项目构建缓存加文件锁。Java 使用参数文件支持长命令和带空格路径。iOS 项目快照构建后清理，只将产物复制回项目。便携版记录源仓库版本和是否存在本地修改，使用包内 CLI 编译新 Android ARM64 和 iOS 项目后再压缩、校验 ZIP。

旧 Python HTML 调试器及 Python 诊断脚本不进入当前产品、CI 验收包和提交。本地历史日志、设备会话令牌、编译输出和工具链缓存同样不提交。

## 2026-12-07 构建阶段验证

- Go CLI 单元测试和 `go vet` 通过，包括路径含空格、SDK 入口、资源覆盖、图标、ZIP、模拟器选择和报告。
- Windows 上完成 Android ARM64 独立二进制、iOS 项目 IPA 及 UIKit 验收宿主构建；宿主为 7.6（build 76），执行了 Go 签名结构校验。
- CLI 可交叉编译为 Linux amd64、macOS arm64；这不是这两个系统上的完整工具链运行验收。
- IDE 前端和 Windows 桌面程序构建通过。
- 本次未操作手机；点击、跨 App 副屏、后台画面和 USB 会话仍须配套宿主的真机验收。模拟器 CI 代码已迁移至 Go，尚未在远程 macOS 执行本次更新。
- `files` 等带 iOS 构建约束的 SDK 测试不能在 Windows 宿主直接运行；本次通过 IPA 构建验证其源码编译，平台测试仍需 iOS 环境。`resource` 的宿主单元测试通过。

后续设备测试和未通过项见 [IDE 真机测试记录](../ios/IDE-device-test-20261207.md)。其中发现的独立脚本应用标识问题已通过嵌入 Info.plist 修复，2 倍屏坐标和取帧目标校验已修正；外部 App 实际交互和 SDK 截图仍未通过。

新增编译或启动能力继续接入 Go CLI，避免引入新的 Python 启动器或另一个独立构建实现。
