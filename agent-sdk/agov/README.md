# agov —— CLI 内核(照 AutoGo ag)

| ag | agov | 说明 |
|---|---|---|
| init  | `init`   | 释放 template + sdk 壳子到项目(go:embed);go.mod replace autogov.dev/sdk => ./sdk |
| build | `build -t arm64-v8a|x86_64|x86 [-g garble]` | NDK 编译用户脚本 + sdk 的 _android cgo 绑定,链接 libagov.so → build/<abi>/<name> |
| deploy| `deploy` | 推 libagov.so + 第三方 .so + resources + assets 到 /data/local/tmp/<name>/(按 abilist 选 ABI) |
| run   | `run [-s dev]` | build + deploy + push 二进制 + LD_LIBRARY_PATH 起进程 + 跟日志(F7) |
| stop  | `stop`   | 按记录 pid 停(F8) |
| push  | `push 本地 [远程]` | adb push |
| connect | `connect`/`devices` | adb connect / 列设备(P0 走 adb;P1 可选经 server 远程) |
| build -t apk | `build -t apk[abi]` | 壳 APK 打包(P2,JDK/apksigner 按需) |
| nodeserve | `nodes` | 节点助手 / 开控制台设备页 |
| version/CheckUpdate | `version`/`update` | 比版本下载覆盖;`update --sdk` 刷壳子 |
| — | `doctor` | 检查 go/NDK/adb 就位 |
| — | `mcp` | stdio MCP 壳(build/run/... 给 Cursor/Claude) |

NDK r27c 首编自动下载到 C:\Users\Public / /Users/Shared(本机已有);--json 供 IDE 壳。
libagov.so 由我们预编好,随 agov 内嵌、agov build 时链接(不发源码)。

> 2026-08-30:CLI 尚未落 Go 代码。build/deploy/run 三步先用 `../tools/agov-build.ps1`(换身 + NDK 编 + 推送 + 起进程,真机验过),
> 内核用 `../sokernel/build.ps1`;CLI 落地时把这两个脚本的逻辑搬进 cmd/build.go、cmd/deploy.go、cmd/run.go 即可。
