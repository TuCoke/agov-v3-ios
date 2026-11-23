# agov —— autogov SDK 的 CLI 内核(对标 AutoGo 的 ag)

IDE 插件是零逻辑壳,所有编译/部署/运行都调这个可执行文件。

| 命令 | 作用 |
|---|---|
| `agov init <name>` | 新建项目(模板 + 释放 stub 空壳 + resources 布局) |
| `agov build [-t abi] [-g \| -debug]` | NDK 交叉编译。调试构建保留符号，输出到 `build/<abi>/debug/` |
| `agov run [-t abi] [-s dev]` | build + deploy + 起进程 + 跟日志(= IDE 的 F7) |
| `agov debug [-s dev]` | 编译并部署 ARM64 调试产物，启动设备端 Delve，再用 ADB 转发 DAP 会话 |
| `agov stop [-s dev]` | 按名停止设备上的进程(= F8) |
| `agov sync-resources [-s dev]` | 只同步当前项目的 resources，不构建、替换可执行文件或重启脚本 |
| `agov deploy [-fresh] [-t abi] [-s dev]` | 推 libs + resources + utils.dex + 二进制；-fresh 使用本地 SDK 重新编译 |
| `agov devices` | 列设备 |
| `agov doctor [-t abi]` | 自检 Go、ADB、SDK 和原生库，并用指定 ABI 实际编译、链接 C 和 C++ 探针（默认 ARM64） |
| `agov version` | 版本 |

路径可用环境变量覆盖:`AGOV_HOME`(agent-sdk 目录)/ `AGOV_GO` / `AGOV_NDK` / `AGOV_ADB`。

`doctor` 和构建使用相同的 Clang 探测。显式配置的 `AGOV_NDK` 无法使用时，构建会报出探测错误。
部署遇到 ADB 错误会立即停止，并输出失败阶段和原始错误。`agov run` 会把 `adb shell` 的退出码返回给调用方。

## Android 真机断点

1. 把用 Go 1.25 构建的 Linux ARM64 Delve 放到 `AGOV_HOME/debug/arm64-v8a/dlv`，或用 `AGOV_DLV` 指向电脑上的该文件。本次在 Android 12 ARM64 真机验证的是 Delve `v1.25.2`。
2. 在 AutoAgent IDE 打开项目、设置断点，选中设备构建配置并点 **调试**。IDE 自动读取本地端口和编译源码路径，连接设备端 Delve。
3. 手动调试时，运行 `agov debug -s <设备序列号>`。在 **Go Remote** 中使用 `127.0.0.1` 和 `AGOV_DEBUG_READY` 显示的端口，Remote root 填 `AGOV_DEBUG_SOURCE` 后的路径，Windows 上保留正斜杠。

设备上的 Delve 监听回环地址，ADB 使用动态端口。调试会话正常结束时，`agov` 会移除本次转发和设备临时 Delve 文件。

构建:`cd agov && go build -o agov .`(或 agov.exe);放到 PATH 或在插件设置里指路径。
真机编译依赖 NDK r27c + OpenCV + libagovkit.so(见 `agov doctor` 与 `sdk/native/build-kit.ps1`)。

`template/` = `agov init` 用的项目模板。
