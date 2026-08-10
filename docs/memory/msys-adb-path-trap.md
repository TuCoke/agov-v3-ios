---
name: msys-adb-path-trap
description: "Git Bash 里跑 adb push 会把 /data/local/tmp 转成 Windows 路径,报成功但文件推到了本机"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-10T06:10:04.785Z
---

**在 Git Bash(MSYS)里执行 `adb push xxx /data/local/tmp/agent.bin`,目标路径会被静默改写**成
`C:\Program Files\Git\data\local\tmp\agent.bin` —— adb 照样打印 `1 file pushed`,
**文件却推到了本机磁盘,设备上一个字节没变**。

**Why 危险:** 它不报错。表现是"部署了但改动不生效",而你会以为是代码没编译对、缓存没清、
或者功能本身有问题。2026-08-10 在这上面绕了很久:改完 agent 反复推、日志里
`[build] 本体 10944624 字节` 始终是三天前那个,而 `adb push` 每次都说成功。
后来推到一个不存在的新文件名、再 `ls` 才发现文件根本没生成。

**How to apply:**
- **adb 操作一律用 PowerShell 跑**(项目里 deploy_agent.ps1 / redeploy_emu.ps1 就是这么写的),
  PowerShell 没有路径转换。
- 非要在 bash 里跑就设 `export MSYS_NO_PATHCONV=1`,或路径写成 `//data/local/tmp`。
- **验证部署是否真生效,不要信 `1 file pushed`**:比对设备上 `ls -la` 的字节数,
  或看 agent 启动日志里的 `[build] 本体 N 字节` 是否等于本地文件大小。

**顺带两条同源纪律:**
- 推可执行文件前**必须先停进程**:Linux 覆盖运行中的可执行文件会失败(ETXTBSY)。
  顺序是 pkill → push → chmod → 启动。
- 雷电模拟器在密集操作下会崩(当天崩了三次),掉线先看 `ldconsole list2` 的运行状态,
  不要一上来怀疑 agent。
