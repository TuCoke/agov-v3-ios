---
name: local-kernel-module
description: 单机版本地内核 local-kernel/ 已实现并雷电验通(agent/ 零改动);两个编译参数 + detach 写法 + 两个真机发现
metadata: 
  node_type: memory
  type: project
  originSessionId: 232be398-c773-4584-8ece-66177ce11974
  modified: 2026-09-04T09:14:55.363Z
---

**2026-09-04 落地**:`local-kernel/`(独立 Go 模块 `autogov1/localkernel`)—— 单机版内核,一台手机上跑完 `brain → MCP → hub → agent 能力 → 真机`,截图和模型请求手机直连厂商,不经我们服务器。

**关键发现:`agent/` 一个字节都不用改。** 能力靠 `agent/commands` 的 `init()` 自注册(`_ "autogov1/agent/commands"` 一行拿全部),主循环在 `core.Session.Run()` 里 —— 自己写 main 就行。用户明确要求"别动 agent 内核,新建文件夹引用它",这条路走通了。依赖单向:local-kernel → agent + server(hub/mcp/brain 全零改,注入点 `mcp.Authorize`/`TenantGuard`/`TenantFromCtx`/`hub.TenantResolver` 填全放行)。

**文件**:main.go(装配)/ kernel.go(hub+mcp)/ agentws.go(本地 /agent WS = server handleAgent 的单机孪生)/ api.go(`/status` `/task` `/task/pause` `/task/stop` `/events` SSE)/ events.go(brain 日志 → step/acting/state 事件)/ phrase.go(动作人话化)/ assets_dex.go(内嵌 utils.dex)。

**编译**(build.ps1,料同云控:NDK r27c + OpenCV SDK + agent/resources/libs/<abi>):两个参数缺了都难查 —— **`-checklinkname=0`**(anet 用 linkname 引 net.zoneCache)、**`-lppocr`**(ppocr 包总是 cgo 链它)。

**启动必须 `</dev/null`**:`nohup ./kernel.bin … </dev/null >log 2>&1 & exit`。省了 adb 会话不返回,而且那个会话一断就把内核带走(我这次就踩了,表现是"内核莫名消失",实际是 SIGHUP)。

**互斥**:单例锁故意用和 agent **同一个名字** `@autogov1-agent` —— 两个内核抢同一个 UiAutomation 槽位会让控件树/粘贴/滚动全废而点击投屏照常(最难查),共用锁名把它变成"第二个起不来 + 明确日志"。已验证。

**Key 不落盘**:内核是 shell 身份读不到 App 私有目录,写共享位置等于半公开 → 模型配置随 `POST /task` 下发,用完就扔,不落盘不写日志。API 只绑回环 + `-apitoken` 随机口令(挡同机其它 App)。

**雷电验通(x86_64/A9/无 root)**:「打开设置,进入 WLAN 页面」3 步完成(截图确认);SSE 三种事件全通;无口令 403。

**两个真机发现**:
① **任务能把自己的网掐断** —— 「打开飞行模式」第 5 步真点了开关 → 断网 → 后续决策 `no such host` → 失败。本地版固有风险(模型在云上),要给人话提示而不是甩 DNS 错误。
② **坐标模型说不出点了什么** —— autoglm-phone 给 `tap{x,y}` 无控件名,悬浮窗连着几条"点击屏幕";已缓解=按归一化坐标给方位(「点击屏幕右上」)。注意 MCP 的 swipe 参数是 `x,y,x2,y2` 不是 x1,y1(写错是静默失败)。

相关:[[local-offline-apk]] [[test-on-emulator-not-real-phone]] [[msys-adb-path-trap]]

**2026-09-04 下半场:一键打包 + APK 自激活 + 输入法**

- **一键出 APK**:`locaAgent/build-apk.ps1`(编内核→铺 assets→打包→可选装机)。x86_64 实测 **61.5MB**;默认只打一个架构(全架构 170MB 而每台机只用一份)。坑=`build.ps1` 里 `go build` 必须 `Push-Location $PSScriptRoot`(被别的脚本调用时 cwd 是调用方的,报 cannot find main module);assets 里的 .so 要加 `.bin` 后缀(aapt 会把 .so 当原生库处理)。
- **APK 自激活**:搬 AutoAgent 的 activator(libadb-android/libsu/bouncycastle,jitpack 已在缓存)+ 新写 `Deploy.java`(APK 写外部私有目录→生成 start-kernel.sh→shell 执行:cp 到 /data/local/tmp+chmod+nohup)。三级阶梯 root→adb-tcp→无线调试。**assets 目录拷贝必须递归**(models/ocr、models/yolo 是两层,不递归就静默缺模型)。
- **输入法**:agent 的 `assets_apk.go` 原样搬进内核(内嵌 ADBKeyboard.apk + pm install + ime enable,顺带并发点掉 MIUI 安装确认框)。中文只能走 commitText,粘贴在搜索框不触发联想 → 这条路必须有。
- **「全部停止」**:内核加 `POST /shutdown`(APK 是普通应用杀不了 shell 进程,只能请它自己退);APK 侧 `KernelService.stopAll` 一次做四件事(停任务+停内核+关悬浮窗+**落持久闸**)。不落闸的话看护 15 秒后又把内核拉起来。
- **两个必踩的坑**:①**Android 9+ 默认禁明文 HTTP,连 127.0.0.1 也拦** → App 显示"内核未连接"而内核明明在跑(修法:network_security_config 只给回环开,别用 usesCleartextTraffic 全开);②**API 口令要在每个入口都 setToken**(只在看护服务设 → 主界面探活 403 → 误报未连接)。
- **雷电验证结果**:打包/铺资源/带口令起内核/403 拦/App 两个胶囊变绿/从界面点预设跑真任务/退出 App 悬浮窗自动出现带进度和停止/「全部停止」真停掉 —— 全通。**adb-tcp 那档在雷电握手失败(Stream closed,雷电 adbd 不接 libadb)**;无线调试(A11+)只能真机验;任务跑到第4步后模拟器 offline,原因无证据不下结论。
- **文案坑**:模型发的是安卓键码数字(实测 `press_key key=4`),原样拼成「按 4 键」用户看不懂 → keyName 要认 3/4/66/187 等数字。

**IME 会话(用时切/用完切回)—— 修了一个"部分 ROM 上永远开不起来"的真 bug**

机制本来就有(brain/orchestrator.go 在任务首尾自动 `ime_on`/`ime_off`,`ime_off` 用**独立 ctx** 所以任务被停也一定切回;内核启动 `IMERestoreIfInterrupted()` 兜崩溃;装机只 `ime enable` 不设默认)。

**但 `motion.IMEBegin` 的验证方式在有些 ROM 上失效**:它切完读 `settings get secure default_input_method` 确认,而雷电 A9 实测该值**4.8 秒都不更新**(`ime set` 明确回 "selected"、`dumpsys input_method` 的 `mCurMethodId` 已经是 adbkeyboard)→ 判成"切换后未就绪" → 会话不开 → 中文输入静默退回粘贴(而粘贴在搜索框不触发联想、评论框会被切输入法的动作收起)。日志只有一句"IME 会话未开(可能没装 ADBKeyBoard)",极其误导。

**修法(不动 agent/)**:`local-kernel/ime_fix.go` 里 `init()` **覆盖注册 `ime_on`** —— `core.Register` 是后注册覆盖(只打一行"命令重复注册"),而 package main 的 init 在 agent/commands 的 init 之后跑。实现是**仍先调 `motion.IMEBegin()`**(它记原输入法/写标记文件/enable/set 这三件不能重写 —— 标记文件是切回去的唯一依据),只在它报错时**用 dumpsys 再问一次**;真切过去了就当成功。已验:ime_on → mCurMethodId=adbkeyboard;ime_off → 切回 pinyin。

⚠️ **云控版 agent 仍带着这个 bug**(同一个验证方式),改动很小(验证多问一次 dumpsys),值得单独提一次。

**另外**:brain 的日志原来只接到 SSE,设备上一点痕迹都没有 → 加了 `kernel.brainLog` 同时落内核日志(截断 300 字,act 那类里可能塞着截图 base64/整棵控件树)。IME 到底开没开这种问题,之前只能靠猜。

**App 执行卡不再显示模型想法**(用户要求):想法一步三四行,十几步就把真正有用的那行动作埋掉;数据仍留在 Step.thinking 里给诊断包,渲染由 `Steps.SHOW_THINKING=false` 控制。

**2026-09-04 完整跑通一遍(雷电,从 App 界面发起)+ 三个必修的坑**

链路:装 APK → APK 铺资源+生成带口令的启动脚本 → shell 执行脚本起内核 → App 两胶囊变绿 → 界面点预设 → **App 自己回桌面** → 模型看真屏幕 → 桌面→设置→已连接的设备→连接偏好设置→蓝牙页(5 步路径合理)→ IME 会话开/关 → 悬浮窗一行显示进度+停止。

**① 任务开始必须让 App 自己走开,而且必须"回桌面"不能 moveTaskToBack。** 不走开:模型操作我们自己的界面(实测它点了输入框、还用 commitText 往里打了"打开设置",自述"当前屏幕显示的是 Gomaton 应用")。用 `moveTaskToBack`:我们后面【什么都没有】→ **整屏全黑**,模型唯一看得见的就是我们的悬浮条,于是把「点击屏幕右上/第1步/停止」当成被操作的界面原地打转,最后还去点我们的"停止"。改成 `startActivity(ACTION_MAIN+CATEGORY_HOME)` 后模型第一步就正常 `launch_app 系统设置`。

**② 默认预设不能用 WLAN。** 「打开设置把 WLAN 打开」会让任务把网关掉 → 模型在云上,后续决策 `no such host` 直接失败;模拟器更狠:adb 也走网络 → 整机 offline(两次掉线都是它)。已改成**蓝牙**(同样三步活,断了不影响任何东西)。

**③ 悬浮窗的停止在缩小态也要留**(用户要求):要停的时候不该先点开再点停,那两下之间自动化还在动手机。

**发现的真问题(不是框架 bug)**:模型**导航对了但没点开关就报"执行完成"** —— 蓝牙页停在"关闭",而 outcome=finished。典型的 false success,对应 [[ui-click-false-success]] 和 harness 里"程序化 reward = 0"那条缺口。**另外:我们的悬浮条会进模型的截图**(它描述过"底部显示第1步和停止按钮"),黑屏时尤其致命;正解是采集前让 App 把条隐掉(SSE 发 capturing 信号,同 ACT_PASSTHROUGH 那套),待做。

**测试教训**:雷电被反复 force-stop/掉线折腾后会出现"桌面 resumed 但屏幕全黑"(launcher 进程活着也不渲染),`am force-stop com.android.launcher3` 重开可恢复;判黑屏可以用截图字节数(黑屏 ~80KB,正常渲染 250KB+~1.3MB)省一次读图。

**2026-09-04 又跑一遍(x86/Android 7.1 模拟器,root)—— 六个新坑**

这次跑的是另一台模拟器(自称 vivo V1936A,实为 x86 32 位/SDK 25/1920x1080 横屏),于是把 x86 也补上了。

1. **打包脚本的变量名踩了 PowerShell 大小写不敏感**:`$BIN`(架构→产物名的表)被循环里的 `$bin = ...` 覆盖成字符串 → 第一个架构正常、第二个架构报"内核不存在"且路径只剩目录。已改名 `$KERNEL_BIN`。**表现极阴险,而且第一次拷错还会在 assets 里留下一个名为 kernel.bin 的空目录**(Copy-Item 拷目录不带 -Recurse),之后每次拷贝都把文件塞进那个目录 → APK 里永远没有 kernel.bin。已加"目标若是目录先删 + 拷完校验是文件且 >1MB"。
2. **AGP 增量资源合并会被"文件↔目录"变更搞坏**:`mergeDebugAssets` 报 `Cannot invoke DataFile.getItems() because dataFile is null`。删 `app/build/intermediates/assets` + `*Assets*` 增量目录即可。
3. **`-File` 方式传数组参数不解析**:`-Abi x86_64,x86` 到脚本里是一个字符串,要自己 split。
4. **内核跑起来后 `uiautomator dump` 用不了**(它自己崩在 registerUiTestAutomationService —— 内核占着 UiAutomation 唯一槽位),`cat u.xml` 会读到**旧文件**,于是我误判"胶囊没变绿"查了半天。**验 UI 一律用截图,别用 uiautomator dump。**
5. **App 探活 500ms 太短**:慢设备(A7 x86)首次连接就超时 → 界面报"内核未连接"而内核明明在听。已改 2s + 重试一次,并且**不再吞异常**(原来 catch 里什么都不打,失败原因凭空消失)。
6. **root 激活要用户点「允许」超级用户**,而且看护和手点会同时进 su → 第二条卡在锁上 30 秒(日志 "Long monitor contention ... Shell.su ... 30.418s")。已加 AtomicBoolean 防重入。

**本轮验证结论**:一键打包(双架构 98.6MB)→ 清装 → 点「激活内核」→ **root 一键激活成功**(内核以 root 跑、API 带口令监听)→ 模型设置里点「测试连接」**真发请求回「通了:autoglm-phone 可用」**→ 点预设 + 开始执行 → App 自动回桌面 → 模型打开系统设置 → **悬浮条显示「打开「系统设置」 第1步 停止」**(人话动作 + 步号 + 刹车)→ IME 会话开/关正常。

**任务本身失败**(outcome=max_steps 16 步):模型在这台 Android 7 的设置页里反复点屏幕正中、误进"周一至周五夜间"、按返回,而**蓝牙那一行就在屏幕上**。框架该做的都做了(截图/点击/返回/滑动都执行了),这是模型在老版本布局 + 横屏归一化坐标下的能力问题。再次印证:**需要程序化验收**(读 `settings get global bluetooth_on`),别信模型自评。
