---
name: two-product-lock-collision
description: 云控版与脱机版抢同一把单例锁致新装 agent 永远连不上;烧录 exe 补杀 kernel.bin
metadata:
  type: project
---

**症状**:重新烧录云控 agent APK(com.autoagent)后设备一直连不上服务端;agent.log 每 5 分钟重复"已有 agent 在运行(单例锁被占用),本次退出" + "watchdog: another agent holds the lock, recheck in 5min"。

**根因(2026-09-06 真机 63dfa249 实锤)**:云控版(com.autoagent 的 `agent.bin`)和**脱机/单机版(com.gomaton.local 的 `kernel.bin`)是同一份 agent 源码编的,写死【同一把】单例锁 `@autogov1-agent`**(agent/main.go:59 net.Listen("unix","@autogov1-agent"))。脱机版先跑就把锁占死,云控新 agent bind 失败退 rc=3、看护每 5 分钟撞墙、永远起不来。

**为什么烧录脚本的 pkill 没杀到**:烧录/start-agent.sh 只 `pkill -x/-f agent.bin`,而占锁的叫 `kernel.bin`(名字对不上)、还是**另一个 APP**(force-stop com.autoagent 也碰不到)、shell 身份 detached(ppid=1)。定位神器=`ss -lxp | grep autogov` 直接吐出 `users:(("kernel.bin",pid=...))`;无 root(HyperOS su 不存在)但 kernel.bin 是 shell 身份可直接 pkill。

**手动救活**:`am force-stop com.gomaton.local; pkill -9 -x kernel.bin` → 锁释放 → 手动 `LD_LIBRARY_PATH=/data/local/tmp /data/local/tmp/agent.bin -server wss://frpc.api-y.cn/agent -token xx -id phone` → "已连接并注册: phone"。

**代码修法(已改+cargo check 过)**:`server/webapp/src-tauri/src/flash/mod.rs` 装机杀进程那步(原只 `pkill -9 -f agent.bin`)补成同时 `pkill -9 -f kernel.bin` + `am force-stop com.gomaton.local`(免 APK 2 秒把 kernel.bin 拉回)。**局限:只在装机时杀一次;若脱机版 APK 仍装着并开机自启,重启后仍可能重新抢锁**——彻底治要么云控机上卸载/pm disable 脱机版,要么给两产品不同锁名(但都跑会抢触摸/UiAutomation),要么 start-agent.sh 开机也杀对方(Assets.java/AgentLauncher.java,注意别双向互杀 ping-pong)。相关 [[flash-pkill-root-bug]]。
