---
name: injection-no-root-needed
description: "执行(注入)不需要 root——USB调试(shell uid)即可,root 只为开机自启方便"
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-21T14:37:12.977Z
---

**注入能不能免 root,取决于 ROM/Android 版本,不能一概而论:**
- **老机型(MI 5X,旧 Android)**:shell 身份(uid=2000,纯 USB 调试)即可,`input tap` 生效,且能**直写 `/dev/input/eventX`**(shell 在 1004(input) 组)。
- **HyperOS / Android 14(Redmi K50 2206122SC)实测(2026-07-19)**:两条都不通——
  - `input tap/keyevent` → `SecurityException: INJECT_EVENTS`(走 InputManagerService,被拦);
  - 直写 `/dev/input/event7`(fts 触摸屏,坐标空间 0..14399)→ **Permission denied**。DAC 是 `crw-rw---- root input`(组可写)本该行,但 SELinux `getenforce=Enforcing` + 标签 `u:r:shell:s0` 对 `input_device` 无写权限 → **/dev/input 直写这条路在新 ROM 无 root 下死掉**。
  - 唯一免 root 解:开发者选项开 **「USB调试(安全设置)」**,shell 才拿到 INJECT_EVENTS,`adb shell input` / scrcpy 才能点动。scrcpy 在小米上同样卡这个门槛。

**✅ 2026-07-21 复测(同一台 Redmi K50 HyperOS,无 root)——开关一开全解封,且无 SIM 也能开:**
- **「USB调试(安全设置)」不一定要 SIM**:这次 `gsm.sim.state=ABSENT,ABSENT`(没插卡)也把开关开上了(之前记的"需插 SIM"不总成立,视机型/系统版本)。
- 开关开后实测:`input tap`/`keyevent` ✅、`settings put secure` ✅(WRITE_SECURE_SETTINGS 到手)、**nohup 脱离进程里跑 `input` 也 ✅ 不报 INJECT_EVENTS**(所以 detached 的 agent 也能点)。
- **免 root 用 `deploy.bat` 拉起(不是 run.bat/activate.bat)**:deploy.bat 第113行是 `adb shell "...nohup agent.bin...&"` **走 shell 不走 su**,故免 root 也能拉;用雷电 adb 不打架;自动起服务端+多端点(127.0.0.1+LAN)。id 用序列号。
- **"激活一次,不重启就一直有效"**:开关持久(重启不丢)+ agent nohup 脱离(拔 USB 不死)+ 连接靠 B 方案学到的 LAN 端点(拔 reverse 实测仍连,[[agent-connection-robustness]])。**重启后 agent 进程没了要重跑 deploy.bat(开关不用再开)**;免 PC 自启仍需 P1(Shizuku/APK)或 root。
- **APK 免 root 装/激活**:装要手动(MIUI 拦 adb install,除非开「USB安装」;无 root 不能 `su pm install`);**APK 的「启动」键用 su,免 root 点了不起作用**——免 root 的 agent 一律走 deploy.bat(adb),不经 APK。开关给的是 shell 权限、给不了 APP。
- **结论**:开关开上后,这台免 root 已能 看+点+连 全套(input 注入即可),**不一定还要无障碍**;无障碍是"连开关都开不了"时的备胎。

**Why:** 之前以为「USB调试 shell + /dev/input 直写」普适免 root;实测新 MIUI/HyperOS 被 SELinux Enforcing 拦,老机型的经验不能外推。属 [[compat-first-requirement]] 的硬教训。

**「纯手机、无 adb、无 root、无无障碍」能否直接用(2026-07-19 结论):**
- **投屏可以**:做成 App 用 MediaProjection(授权一次)本地录屏出 H.264 → WS,免 root/PC/adb。
- **控制不行**:Android 安全模型禁止普通 App 给别的 App 注入触摸。要控制只有四条路——① root(直写 /dev/input 或 InputManager);② adb/USB调试 shell(要 PC 或至少激活一次);③ 无障碍(已否);④ Shizuku(首次仍需 adb/无线调试激活,重启需重激活,除非 root)。
- 所以真正「插电即用、纯手机自启、能控制」= **必须 root**(root-agent + Magisk 开机自启,WS+frp 出网,不要 PC)。不 root 就必须有激活入口(PC+adb 常驻,或 Shizuku 每次开机激活)。

**部署矩阵:**
- **adbagent(PC 侧 adb 桥,已跑通)**:投屏✅ 缩略图✅;点击要看 ROM——老机型直接可,HyperOS 需开「USB调试(安全设置)」。要 PC 常驻。
- **root-agent + Magisk**:纯手机自启 + 能控制,但要 root。
- 输入延迟:/dev/input 直写亚毫秒(仅 root 或老机型 shell 可用);`input` 命令 ~683ms。视频延迟 screenrecord ~1-2s,要低延迟上 scrcpy-server(MediaCodec,免root)。

**免 root 激活方案(activate.bat,2026-07-20 做+验证核心机制):**
- 原理澄清:**打包 shell 二进制不提权**——权限只由进程 UID 定(内核+SELinux)。免 root 拿 shell uid(2000)的唯一路 = **被 adb 启动一次**(= Shizuku 模式)。shell uid 已够跑 `uiautomator dump`(uiacc)/`input`/`screencap`/`am/pm/monkey`;只有 /dev/input 直写、改系统设置要 root。
- `activate.bat`(仓库根):插 PC 跑一次 → 按 ABI 推 agent+库+模型 → **detached 启动**、agent 走**网络 IP** 连服务端 → 拔 PC/断 adb 也继续跑,直到重启;重启后再跑一次。
- **detach 关键坑**:`adb shell "nohup ... &"` **会 hang 不返回**;`setsid` 也 hang。**可靠写法 = `nohup ... </dev/null >log 2>&1 & exit`**(`& exit` 让 adb 秒返回,nohup 令进程忽略 SIGHUP 存活)。实测雷电:0s 返回、agent 存活。
- 边界:免 root **无法开机自启**(重启后 shell-uid 进程没了)→ 重启必重激活(或 Shizuku 机上无线adb)。要"含重启永久自动"= 只能 root+Magisk(已做)。控制台看视频仍需 127.0.0.1/HTTPS([[video-static-idr-hold]] WebCodecs)。
- 相关:[[autogo-core-video-disabled]] [[adb-must-use-nox]] [[compat-first-requirement]] [[bat-must-be-ascii]]
