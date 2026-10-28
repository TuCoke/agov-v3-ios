# agov —— autogov SDK 的 CLI 内核(对标 AutoGo 的 ag)

IDE 插件是零逻辑壳,所有编译/部署/运行都调这个可执行文件。

| 命令 | 作用 |
|---|---|
| `agov init <name>` | 新建项目(模板 + 释放 stub 空壳 + resources 布局) |
| `agov build [-t abi] [-g]` | 换身(replace→自包含 sdk 真身)+ NDK 交叉编译 → build/<abi>/<name> |
| `agov run [-t abi] [-s dev]` | build + deploy + 起进程 + 跟日志(= IDE 的 F7) |
| `agov stop [-s dev]` | 按名停止设备上的进程(= F8) |
| `agov deploy [-t abi] [-s dev]` | 推 libs + resources + utils.dex + 二进制到 /data/local/tmp/<name>/ |
| `agov devices` | 列设备 |
| `agov doctor` | 自检 go / NDK / adb / sdk / libagovkit |
| `agov version` | 版本 |

路径可用环境变量覆盖:`AGOV_HOME`(agent-sdk 目录)/ `AGOV_GO` / `AGOV_NDK` / `AGOV_ADB`。

构建:`cd agov && go build -o agov .`(或 agov.exe);放到 PATH 或在插件设置里指路径。
真机编译依赖 NDK r27c + OpenCV + libagovkit.so(见 `agov doctor` 与 `sdk/native/build-kit.ps1`)。

`template/` = `agov init` 用的项目模板。
