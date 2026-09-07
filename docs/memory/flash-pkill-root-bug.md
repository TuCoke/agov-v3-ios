---
name: flash-pkill-root-bug
description: 烧录/装机的单例锁 bug(2026-08-30 真机诊断):旧 root agent 占着抽象socket锁,烧录的 pkill 是 shell 身份杀不掉→新卡密 agent 起不来→设备挂旧卡密租户下、新控制台看不到;修法=su -c pkill
metadata:
  type: project
---

**现象**:客户端装了机,但设备在控制台不显示。用户第一反应"卡密逻辑有问题"——**其实卡密逻辑没错**。

**真因(真机 Mi 5X 诊断)**:一台机上堆了 5+ 个 watchdog sh 循环 + 多个不同卡密,只有一个 **root 身份**的旧 agent(从 slot_a 自更新版、带 -keepalive、旧卡密)占着**单例锁**(`@autogov1-agent` 抽象命名空间 socket,见 agent/main.go singleton()),其余全 rc=3 退出("another agent holds the lock")。
- 单例锁是**抽象 socket 不是文件**,只有占它的进程死了才释放(删文件没用)。
- 烧录 mod.rs 起新内核前的 `pkill -f agent.bin` 是 **adb shell(uid 2000)身份**,**杀不掉 root 旧 agent**(跨 uid),旧的赖着占锁 → 新卡密 agent bind EADDRINUSE → 退 rc=3 → 看护判"holds the lock" → **新卡密 agent 永远起不来**,设备一直连在**旧卡密**的连接上、挂旧租户 → 新控制台看不到。
- 且 `pkill -f agent.bin` 后**没清 watchdog 的 sh 循环**(它们 cmdline 也含 agent.bin,但每次装机叠一个,全在抢锁)。

**修法(已改 server/webapp/src-tauri/src/flash/mod.rs)**:起新内核前
`su -c 'pkill -9 -f agent.bin' 2>/dev/null; pkill -9 -f agent.bin 2>/dev/null; true` + sleep 600ms。
优先 root 杀(能杀 root 旧 agent)、shell 兜底、-9 连 watchdog 一起清。**改完要重新打包 exe 才生效**(client-portable/AutoAgent云控台.exe 是旧的)。

**诊断技巧**:查 agent 进程别用含字面 `agent.bin` 的命令(pgrep/su 会自我匹配、全是假阳性);用变量拼 `P=age; pgrep -f "${P}nt.bin"` 躲开。确认锁占用:`grep autogov1-agent /proc/net/unix`。

**顺带**:同批加了客户端「只推内核(不装App)」勾选(kernel_only),给没开「USB安装」的 MIUI 手机用(装APK被拦但内核走命令行卡密照样连公网);见 [[apkless-mode]]。

## 2026-08-30 · 治本:内核运行身份一次定死(root/shell 一致)
上面 pkill、dex 都是补症状,总病根是**同机多 uid 混用**(客户端总 shell 起、aa.bat 有 root 走 APK、杀又用 su)。已在客户端修:
- **adb.rs 加 `has_root(serial)`**(`su -c id` 看 uid=0)。
- **mod.rs install_blocking 探一次 `use_root`**:有 root → 内核用 `su -c "LD_LIBRARY_PATH=… agent.bin …"` 起(内核=root,文件/单例锁 root 属主一致;su 转发退出码 rc=3 仍准);无 root → 原样 shell 起。启动时 emit 显示走哪种。
- 杀进程沿用 `su -c pkill; pkill` 双保险(清存量混态)。
- **待办**:aa.bat 的 root 分支还是 APK-managed(agent 跑在 APK uid/或 su),没和客户端的"su 直起 agent.bin"对齐;APK 内部起 agent 的身份要核 Kotlin。若只用客户端装机则已一致。
- 需重编客户端 exe 才生效。dex 删重写(agent)保留作存量兜底。
