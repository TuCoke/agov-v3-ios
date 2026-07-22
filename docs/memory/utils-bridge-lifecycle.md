---
name: utils-bridge-lifecycle
description: "utils.dex 桥必须随 agent 生死,否则孤儿占住 UiAutomation 致重启后控件树/滚动全废"
metadata: 
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-22T12:29:00.672Z
---

utils.dex 桥(`app_process ... com.autogov.utils.Utils`)是 agent 的子进程,靠 stdin 管道收命令。

**坑(真机 HyperOS/A14 实测)**:只 `pkill agent.bin` 重启 agent 时,旧桥不会退出——UiAutomation 的 binder 是**非守护线程**,读到 stdin EOF(父死)后 JVM 仍被吊住,桥被 reparent 成孤儿(PPID→1)并**继续占着 UiAutomation 连接**;新 agent 起的新桥连不上 → `ui.dump` 返回 null、`ui.scroll` 退化为盲滑、`ui.click` performAction 失败。无 root 看护每 15s 可能重拉 agent,这个 bug 在生产必现。

**修法(已做,双保险)**:
1. `Utils.java` main 读循环结束(stdin EOF)后 `System.exit(0)` 强退——保证桥随 agent 死。
2. 启动脚本(测试 start.sh + 生产 `Assets.java` 生成的 start-agent.sh)在 `pkill -f agent.bin` 旁加 `pkill -f com.autogov.utils.Utils`,兜底清硬崩残留的孤儿。

**验证法**:`ps -A -o PID,PPID,ARGS | grep com.autogov.utils`——桥的 PPID 应指向当前 agent,不是 1。`grep 'uiacc] scroll' agent.log` 看是 `(UiAutomation)` 还是 `(swipe fallback)`。

相关:[[ldlibrarypath-appprocess-trap]] [[injection-no-root-needed]] [[rom-command-compat]]
