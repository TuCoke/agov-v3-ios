---
name: local-offline-apk
description: 脱机版单机APK(locaAgent):不经服务器、手机直连模型;UI已完成雷电验证;不做无障碍走shell激活
metadata: 
  node_type: memory
  type: project
  originSessionId: 232be398-c773-4584-8ece-66177ce11974
  modified: 2026-09-04T07:26:08.447Z
---

**2026-09-04 起做 `locaAgent/`** —— 脱机版单机自动化 APK,包名 `com.gomaton.local`。目标:一台手机装一个 APK,自己说话自己看屏自己点,**不需要我们的服务端**;模型配置在 App 里填,截图和任务**手机直连模型厂商**,我们的服务器完全不在链路上。`AutoAgent/` 不动。

## 已定的三条(用户拍板)

1. **不做无障碍**(推翻了我给的 a11y 主路建议)。走 shell 身份:root / Shizuku / 我们内置 libadb 无线配对。好处是内核仍以 shell 从 `/data/local/tmp` 跑,不受 App 的 W^X 限制,Go 侧不用改 JNI。
2. **模型配置在 APK 内**,用户自己的 Key,不要后台参与。
3. 架构 = 单二进制 `agent.bin -local`(hub+mcp+brain 装配,server 包零改,靠已有注入点)+ 本地环回 API 给 UI。见 `locaAgent/docs/design.md`。

## 激活的关键结论(讨论,未验证)

- **内置的 adb 能连不能开**:5555 是 adbd 那侧的开关,要开它得先有一条 adb 连接 → 鸡生蛋。没电脑时唯一入口是 **Android 11+ 无线调试配对**(`Activator.java` 已实现 root→adb-tcp→配对 三级阶梯)。
- **差一步没做的闭环**:`WRITE_SECURE_SETTINGS` 的保护级带 `development`,**adb shell 的 `pm grant` 就能授,不需要 root**。授到后 App 自己 `settings put global adb_wifi_enabled 1` → `discoverConnect`(已实现)→ 已授权密钥直连 → 起内核,**重启后零操作**。现 `Shell.selfGrant` 走的是 `su`,只有 root 机吃得到。
- **Android ≤10 没电脑无解**(Shizuku 官方同样要求电脑)。唯一值得赌的:一次电脑时试 `setprop persist.adb.tcp.port 5555`,若 shell 可写则"一辈子一次电脑"。

## UI 已完成(雷电 emulator-5554 实测)

主界面(一句话输入 + chips + 三胶囊 + 步骤流 + 暂停/停止)、设置页(服务商模板→只粘 Key、真发请求的测试连接)、悬浮窗(球⇄面板)。

**悬浮窗定稿 = 方案 A 底部单行条**(用户三轮纠正:先嫌不常驻/不透视 → 嫌按钮多 → **嫌整体太复杂**,最后照 `locaAgent/docs/overlay-sketch.html` 那份四方案草图选了 A)。

设计前提:用户在别人 App 里只需要两件事——**现在在干什么**、**怎么停**。

**最终形态(v4)**:屏幕上**只有一条,它自己就是全部** —— 展开=`⣿ ● 动作 [第N步] [停止]`(一行,≈7%屏)、点一下缩成 `● 第N步` 小药丸(≈1.4%,顶替了原来那颗球);**按住拖**到任意位置+松手吸边,位置和缩/展都记住;有任务才出现、收尾停6秒后撤、**待命时屏幕上什么都没有**;通知栏另有暂停/停止(每步刷新文案+setOnlyAlertOnce)。演化=v1 整块步骤流面板(太复杂/挡半屏)→ v2 底条+侧边球(球多余)→ v3 只剩一条但不可点(不能拖也不能收)→ v4 一条可拖可缩。想法/坐标/时间戳只在 App 内执行卡。常驻靠前台服务。草图 `docs/overlay-sketch.html`(四方案)+ `overlay-sketch2.html`(可拖可缩+能实测吃点击率)。

**⚠️ 悬浮窗会吃掉注入的点击(核心权衡)**:注入(`input tap`//dev/input)走系统输入派发,那个坐标最顶层的窗口吃掉它 = 我们的条。展开≈7%、缩小≈1.4% 的概率被吃,表现为自动化"莫名点不动"而日志全正常——最难查、还会被误判成模型给错坐标。v3 曾用 NOT_TOUCHABLE 彻底规避,但那样不能拖不能收,用户要可拖可缩 → 改回 touchable + **留好 `OverlayService.ACT_PASSTHROUGH`(extra ms,默认400)**:接内核时让内核每次注入前打一下,这几百毫秒置为 NOT_TOUCHABLE,吃掉率归零。**接内核必须记得接这一句。**

**测试坑**:悬浮件有生命周期(6秒后自动撤),两条 adb 命令之间隔几十秒会看到"拖动没反应"——不是 bug。验证必须把"起任务→操作→截图"放同一批命令里。

真机踩出来的四条:①**条要偏实(默认 94%)**——安卓悬浮窗没有系统级毛玻璃(blurBehind 要 API31),半透明深色压白底 App 会让两组字叠着谁都读不了;单行条不需要透视。⚠️改默认值后旧机器 SharedPreferences 存着旧值不生效,要 `pm clear` 才能验;②**action 必须是人话**,"点击 (938,176)" 读起来像报错——内核回的 action 也守这规矩;③**自动收回的定时器必须能重排**(一次性 postDelayed 遇上"用户正展开着"就空跑掉,条永远挂着);④条只允许上下拖。

删掉的:整块步骤流面板、↗/—/✕、`overlay_panel.xml`、设置里的「窗口大小」滑块(留一根拖了没反应的滑块比没有更糟)。

构建:`$env:JAVA_HOME='C:\Users\Public\jdk17'; locaAgent\gradlew.bat -p locaAgent assembleDebug`,零第三方依赖。雷电用 `E:\leidian\LDPlayer9\adb.exe -s emulator-5554`(本机同时挂着真机 63dfa249,**必须带 -s**)。

相关:[[apk-shell-plan]] [[injection-no-root-needed]] [[wireless-activation-notif]] [[brain-agent-loop]] [[mcp-framework-for-users]]
