---
name: agent-hot-update
description: "agent.bin 热更新可行性探讨(2026-08-08):可做,但 APK 无条件 cp -f 会抹掉更新,必须先修"
metadata: 
  node_type: memory
  type: project
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-10T01:19:05.414Z
---

**agent.bin 热更新的探讨结论(2026-08-08,只探讨未实施)**。动机:公网设备没有 USB 可插,改一行代码不可能每台都去接线。相关:[[apk-size-hotupdate]](APK 瘦身/assets 外置)、[[agent-connection-robustness]]。

**原料已齐**:`download` 命令(url+path)、`restart_agent`、心跳判活、APK 看护重拉,都在。缺的只是版本协商 + 下面那个冲突。

**⚠️ 致命冲突(不修则整件事无意义)**:`AutoAgent/.../activator/Assets.java` 的激活脚本里有
`cp -f $S/agent.bin $D/agent.bin` —— **无条件**用 APK 内嵌的 agent.bin 覆盖设备上的。
而 agent 退出后正是靠这条路被拉起来的(`RestartSelf() { os.Exit(123) }`,自己重启不了自己,依赖看护)。
于是链条变成:热更新写入新 bin → agent 退出 → 看护 tryAuto → 旧版覆盖 → 起来的还是旧版。
**热更新成果活不过第一次重启。**

**增量更新:现在不值得做。** Go 二进制改一行,符号表和地址偏移就大面积变动,不是局部改动。
bsdiff 对 Go 产物实测可压到 5~15%(10.6MB → 0.5~1.5MB),但要维护版本矩阵、分叉回退、两套校验。
全量 gzip 约 4~5MB,公网几秒到几十秒 —— 设备个位数时省下的带宽换不来这复杂度。
等设备上到几十上百台、更新频繁了再说。

**安全网比热更新本身更重要**:一次坏更新 = 所有远程设备一起失联,而它们没 USB 可插。
最小闭环必须含:① sha256 校验(下半截的二进制跑起来就是砖)② 保留 .bak,新版启动 N 秒内
连不上服务端就由看护回滚 ③ 灰度,先更 1 台再放全量。

**分两步做**:
- **P0(半天)**:编译期 `-ldflags` 注入版本号;APK 激活脚本改成**比较版本**,只有内嵌的更新才覆盖。
  这步独立可验证,而且顺带解决现存的"每次激活都白覆盖一次"。不做这步,P1 必然失败。
- **P1(约一天)**:agent 注册时上报版本 → 服务端比对下发 `self_update` → 下载+校验 →
  写 `.new` → rename(不能直接覆盖运行中的文件,会撞 ETXTBSY)→ `exit(123)` →
  看护拉起新版 → 启动自检,连不上回滚 `.bak`。
