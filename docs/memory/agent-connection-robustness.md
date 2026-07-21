---
name: agent-connection-robustness
description: agent 多端点+UDP自动发现+保活;首次adb配好、之后不关机拔adb也一直连
metadata: 
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-21T03:19:12.771Z
---

**目标**(用户 2026-07-21):首次用 adb 把 agent 配好、起来;之后**只要手机不关机,拔掉 adb 也一直能用**(投屏/操控/MCP/远程唤醒)。见 [[injection-no-root-needed]]、[[device-liveness-offline]]、[[agent-framework]]。

**✅ 已在雷电 x86 模拟器实测通过(2026-07-21)**:编 x86 agent → adb reverse → 起 agent。① 多端点按序:先试 `127.0.0.1`(adb reverse)秒连注册;② **杀服务端** → agent 日志见"掉线→重试 127.0.0.1→兜底 LAN→UDP发现→循环",不死;③ **重启服务端** → agent 自动重连(这次走 **LAN 兜底 192.168.1.3** 连上,证明多端点兜底真有效,雷电居然能到宿主 LAN IP);④ UDP 发现在 NAT 下正确"找不到"(要真机 WiFi 才通);⑤ 保活 `/sys/power/wake_lock` 可写、`dumpsys deviceidle disable` 无错。服务端两次都 `[ok] emu-x86 设备上线`。

**已实现(server 编过、React 编过、discovery 两端 linux/arm64 编过、服务端应答已 UDP 探测通过;agent 整体是 CGO/android,需 run.bat REBUILD 才真部署)**:

- **P1 多端点 + 永久重连**(`agent/main.go`):`-server` 支持逗号分隔端点列表,按序试(`127.0.0.1`=adb reverse 优先 → 配置的 LAN IP 兜底)。`runEndpoints`:某端点"曾连上过(>5s 掉线)"→ 重头再试(仍优先 adb);"快速失败"→ 试下一个。原本 `for{Run();sleep}` 单端点,拔了 127.0.0.1 永远拒绝=死;现在有 LAN 兜底 + 发现。
- **P2 UDP 自动发现**(`agent/discovery` + `server/discovery`,端口 **9092**):静态端点全不通 → agent 广播 `AUTOGO_DISCOVER` 到 255.255.255.255:9092 → 服务端回 `AUTOGO_SERVER <wsPort>` → agent 用**回复来源 IP + 端口**拼 `ws://IP:port/agent`。**IP 不用配、换网也自己找到**。server `main.go` 起 `go discovery.Serve(9092, wsPort)`。agent 广播需 SO_BROADCAST(android/linux `int(fd)`,windows 编不过属正常)。
- **保活可开关**(`agent/keepalive` + `commands/keepalive_cmds.go`):`keepalive` 命令 action=1 开/其它关。开=root 写 `/sys/power/wake_lock`(CPU 不睡)+ `dumpsys deviceidle disable`(关 doze),**息屏也在线可远程唤醒**;费电,故默认关。`main.go` `-keepalive` 启动即开。控制台"系统"区加了「息屏保活」开关按钮(走现有 cmd 路由发 keepalive,服务端不用改)。
- **run.bat**:算 PC LAN IP(带默认网关的网卡)→ `WSURLS=ws://127.0.0.1:PORT,ws://LANIP:PORT`;放行防火墙(TCP 9091 + **UDP 9092**,需管理员);root 路径改**后台 nohup 脱离启动**(拔 USB/关窗口也跑),日志 `/data/local/tmp/agent.log`。

**关键前提/坑**:①防火墙首次要管理员放行 9091+9092;②想用新逻辑必须 `set REBUILD=1` 重编 agent(默认用旧 prebuilt agent.bin);**⚠️ run.bat 的 REBUILD 原来漏了 `-lyolo`,`ld.lld: undefined symbol: yolo_load/detect/close` 直接编不过(arm64/x86 都中招)——已修:CGO_LDFLAGS 加 `-L%ROOT%/agent/resources/libs/<abi> -lyolo`(libyolo.so 由 [[yolo-ncnn-own-so]] 的 build.bat 预编到 resources/libs/<abi>/)。x86 手动编:CC/CXX 换 i686-linux-android21-clang(++)、GOARCH=386、libs/x86**;③**雷电模拟器 NAT → 广播发现到不了 PC**,模拟器走 127.0.0.1(adb reverse),**广播发现要真机 WiFi 测**;④关机/重启 agent 没了要重 adb(没上 Magisk 自启,用户说先不管面具)。

**调试**:`adb shell tail -f /data/local/tmp/agent.log`,连接流程有 `[conn]` 前缀日志(端点/发现/切换)。手机屏悬浮日志窗见 [[on-device-log-ui-todo]]。
