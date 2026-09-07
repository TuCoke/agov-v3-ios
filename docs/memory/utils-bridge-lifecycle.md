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

## 2026-08-30 · 桥起不来(no_bridge)根因:root 属主 utils.dex,shell 读不了
**现象**:MI 5X 投屏没画面,日志 `框架桥 socket 连不上,回退 input/dev-input` + `桥编码器不可用(err no_bridge)`。
**根因**:`/data/local/tmp/utils.dex` 是 `root:root 0640`(上一轮 agent 以 **root** 跑时释放的),而本轮 agent 以 **shell(2000)** 跑(装机免root/我杀了 root agent 后)——others 无权限 → **shell 读不了这个 dex** → `app_process` 加载不了 → 桥起不来 → 视频源(bridgeStream MediaCodec)拿不到桥。之前有 screenrecord 兜底(现已停用)所以没暴露,停用后直接没画面。
**为什么覆盖不了**:`ensureUtilsDex` 用 `os.WriteFile` 覆盖,shell 改不动 root 的 0640 文件(EACCES)→ 退回"用现有的"(那个又读不了)。这是 [[flash-pkill-root-bug]] 同源的 root/shell 混用坑。
**修法(assets_dex.go ensureUtilsDex)**:WriteFile 失败时 `os.Remove` 旧文件再重写(/data/local/tmp 目录归 shell,删文件看目录权限不看文件属主)→ 拿到本进程属主、0644 全可读的新 dex(root 后来跑也能覆盖)。**需重编 agent 才对所有设备自愈**;单台救急=`rm utils.dex` 后重启 agent。
**真机验证**:删旧 dex → 跑 agent 重新释放为 `shell shell 0644`(READABLE)→ 手动 `app_process ... com.autogov.utils.Utils` → `@autogov-bridge` socket 绑上(SOCKET-UP)、桥起来了。
**诊断技巧**:桥启动被 `>/dev/null 2>&1` 吞错误 —— 手动不吞跑一次看真实报错;查进程/socket 别用含字面包名的命令(pkill/pgrep 自我匹配,exit 143),用变量拼 `P=com.autogov.utils; pgrep -f "${P}.Utils"`。
