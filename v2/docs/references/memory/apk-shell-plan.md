---
name: apk-shell-plan
description: 参考AutoGo设计做APK壳(自激活/框架注入/悬浮窗),挑着借不照搬;引擎仍agent.bin+中心云控
metadata:
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-22T09:55:48.930Z
---

**方向定档(用户 2026-07-21):参考 AutoGo 的设计做一个 APK 壳,但"挑着借、不照搬"。** 背景:扒了 AutoGo 真源码([[autogo-reference]]),它是三层——`app`(C++ 启动器)+ `libAutoGo.so`(Go+cgo 引擎,c-shared,`GoMain` 入口,内含 gin/rhino/imgui/uiacc/motion/images)+ `com.autogo.{server,binder}.Main`(Java 助手,app_process 拉起,补框架 API)。壳(APK)另见 `E:\Code\autogov1\AutoGo-APK`,有 `ControlServer`(本地 socket,二进制帧,命令 RUN_JS/SHOW_UI/TOAST 等)、`ActivationManager`(privshell 免PC拿shell + appops/pm grant 自授权)、FloatingBall(overlay)、IME(中文输入)、BootReceiver(自启)。

**借**:①**Java 助手补框架能力**(`InputManager.injectInputEvent` 跨机型稳定注入 / 剪贴板 / 中文 / 无障碍控件树)——我们 /dev/input 的天花板,规模化到杂牌真机会撞([[compat-first-requirement]]、[[motion-inject-c-32bit]]);②**自激活**(privshell/无线调试 免PC自拿shell + 自授权 + 开机自启)——解决我们"要PC/重启失效"([[injection-no-root-needed]]);③**悬浮窗**(用 Android 原生 overlay,不用 imgui);④能力对齐(OCR/无障碍逐步补)。

**不借**:①c-shared + C++ 启动器**三层**(那是它"引擎多宿主加载"的灵活性,我们独立可执行 agent.bin 更简单);②**rhino JS 脚本**(我们用 LLM+MCP 编排,是护城河);③imgui(用 APK overlay);④**它的拓扑=手机内跑 gin 被连**(我们是**中心 server+WS 云控多设备**,更适合我们定位);⑤联网授权。

**目标架构**:`[中心 server PC/VPS] ←WS→ [agent.bin Go+cgo:视觉/网络/编排,现有不动] ↕本地socket↔ [APK壳:自激活/自授权/自启 + 悬浮窗+手机端配置 + 框架注入/剪贴板/中文/无障碍]`。壳↔bin 走**本地 TCP socket + JSON**(比 AutoGo 二进制帧简单;壳当 server 听,bin 当 client 连,见 [[agent-connection-robustness]] 讨论)。

**分期**:P1 自激活+自授权+自启(privshell,免PC/扛重启);P2 悬浮窗+手机端配置UI;P3 框架注入(InputManager)+剪贴板/中文(IME)+无障碍。privshell 用现成库(Shizuku式,[[prefer-mature-solutions]])。构建多一条 Android SDK+gradle 线,agent.bin 的 Go 不动。

**已落地 P0~P2(2026-07-21,源码在 `E:\Code\autogov1\AutoAgent`)**:名字 **AutoAgent**,包名 `com.autoagent`,gradle 工程(AGP 8.8.1/gradle 8.11.1,minSdk24/targetSdk33/compileSdk34,纯原生控件无 appcompat)。已写:MainActivity(配置UI 地址/token/设备名/保活/自启+启停+状态)、Config(SharedPreferences)、Shell(su 执行+selfGrant appops自授权)、AgentDeployer(assets<abi>/agent.bin+libs+models→su cp 到 /data/local/tmp)、AgentLauncher(su nohup 起 agent 传 -server/-token/-keepalive、pkill 停、pgrep 状态、tail 日志)、AgentService(前台服务:自授权+部署+起+15s看护重拉)、BootReceiver(BOOT_COMPLETED自启)、overlay/OverlayService(悬浮球可拖+点开日志窗 tail agent.log)。assets 打了 arm64+x86(x86_64回退x86),108MB,gitignore,`sync-assets.bat` 从 ../agent 同步。**现阶段靠 root(su);未做:P1 免root无线调试激活、P3 本地socket桥+无障碍/IME/剪贴板。**

**⚠️ 无障碍(A11yService)做过又删除(2026-07-22)——别再加回去**:曾加 `A11yService` + 本地 TCP 桥 9099 + `Shell.enableA11y` 做免root注入,验证过桥能连、dispatchGesture 接受。**但用户决定弃用并删干净,和 AutoGo 保持一致**([[autogo-reference]]):①无障碍会被 App/游戏反外挂**检测**;②锁屏受限。**关键纠错**:之前"HyperOS `input` 被封才需无障碍"是**误判**——agent 是 shell uid(在 1004(input) 组),红米 HyperOS 上 `input`/InputManager **实测可用**(`input keyevent 26` 真把屏灭了、`input tap` exit=0)。所以无障碍多余,已删(A11yService.java / motion/a11y.go / res/xml/a11y_config / manifest 服务 / Shell.enableA11y / motion.go 的 a11y 层全删),motion 恢复 `/dev/input`(C)→ `input` 兜底两层。**下一步对齐 AutoGo:把慢的 `input` 命令换成直接 binder `injectInputEvent`(快/多点/丝滑)——动手前先读 [[autogo-reference]]。**

**✅ 设备能力层对标 AutoGo 已落地(2026-07-22,全开源自写、不碰 AutoGo 闭源件)**:
- **utils.dex**(`agent/utils/Utils.java` = `com.autogov.utils.Utils`,agent 用 app_process 常驻拉起+管道驱动,= 我们版 shell.dex):①**injectInputEvent 注入**(多指+版本安全反射;红米 POWER 键真机验证)②**UiAutomation 控件树**(ui.dump/ui.click(performAction)/ui.settext/**ui.input 中文**/ui.global;Android9+14 双验证,毫秒级、不用无障碍)。agent `motion.go` Tap/Swipe/Touch/Key/Text **优先 utils→/dev/input→input 兜底**;`uiacc.Dump` 优先 utils(base64 JSON)→ sh dump 兜底。
- **找色**(`agent/images/color.go`):对齐 AutoGo images 完整 API+格式(Pixel/CmpColor/FindColor(dir)/GetColorCount/DetectsMultiColors/FindMultiColors,色串"RRGGBB-偏色|候选")。命令 find_color/find_multi_colors。
- **activator 免电脑激活**(`AutoAgent/.../activator/`,对标 AutoGo privshell,用开源 **libadb-android(内置adb)+libsu+bcpkix-jdk15to18** via JitPack;APK 已构建 117MB):三路 root/adb-tcp/无线调试(NsdManager 找 `_adb-tls-pairing`→pair→`tcpip:5555`→连5555 跑 `start-agent.sh` 起 agent)。**AgentService 无root时自动 tryAuto(零点击);仅无root新机首次无线配对需人**(安卓强制配对码)。主界面 permBox 显示 adb-tcp端口/无线调试可用。**坑**:bcpkix 要用 `jdk15to18:1.81`(与 libadb 传递的 bcprov 同线,`jdk15on:1.70` 会 Duplicate class)。
  **待真机验**:红米(Android14)无线配对跑通(需手机交互:开无线调试+输配对码);Android9 模拟器无此功能(需11+)。

**红米锁屏图案盲解失败(2026-07-22)**:dispatchGesture 提交=true、手势完成,但没解开——因为**图案是安全屏,截图返回 0KB,点位只能盲估**,划偏了不对(也可能 keyguard 对 a11y 手势有限制)。看不见就没法调准。**结论:锁屏盲解不可靠,云控设备应直接去掉锁屏**([[injection-no-root-needed]])。

**构建环境已搭好(2026-07-21,本机 win)**:JDK17 在 `C:\Users\Public\jdk17`(Temurin 17.0.19),Android SDK 在 `C:\Users\Public\android-sdk`(cmdline-tools/latest + platform-tools + platforms;android-34 + build-tools 34/35,许可已接受),`AutoAgent/local.properties` 写了 `sdk.dir=C:\\Users\\Public\\android-sdk`。**构建命令**:`$env:JAVA_HOME='C:\Users\Public\jdk17'; $env:ANDROID_HOME='C:\Users\Public\android-sdk'; .\gradlew.bat assembleDebug`(gradle 8.11.1 首次自下发行包,~40s)。产物 `app/build/outputs/apk/debug/app-debug.apk`(~109MB,含 assets)。

**已编译并真机(雷电 x86 Android7.1 root,emulator-5554)端到端验证通过**:装上→UI 正常→root selfGrant(appops 悬浮窗=allow)→部署 agent+libs+模型到 /data/local/tmp→拉起 agent→`已连接并注册`→**看护:杀 agent 后 15s 内以新 pid 自动重拉,app 进程不变**→悬浮球+日志窗实时 tail agent.log 全 OK。**修了一个真 bug**:AgentLauncher 原用 `pkill -f agent.bin`/`pgrep -f agent.bin`,因 `su -c "…agent.bin"` 命令行本身含 "agent.bin",`-f` 全匹配会自杀 su / pgrep 永远误报存活→改成按进程名 `pkill -x agent.bin`/`pgrep -x agent.bin`(comm 精确匹配)。配置可 root 直接写 `/data/data/com.autoagent/shared_prefs/autoagent.xml`(chown 到 app uid)免手点。

**真机验证也过了(2026-07-21,小米5X tiffany / arm64-v8a / Android8.1 / MIUI / Magisk root,serial 286a593b9805)**:装→UI(竖屏正常)→Magisk 弹"已授予超级用户权限"→部署 arm64→拉起→`已连接并注册: mi5x`→看护(杀 agent 18s 内新 pid 重拉、app 服务进程不变)全 OK。**踩的坑(真机/MIUI 专属,以后必看)**:①**assets 里 arm64 agent.bin 曾是旧版**(7/20,缺 -keepalive/-token,只 x86 是新的)→ 报 `flag provided but not defined: -keepalive`;**改 agent 后两个 abi 都要重编再 sync-assets**(arm64 用 run.bat 74-87 配方:NDK r27c + OpenCV arm64 + libyolo,`GOOS=android GOARCH=arm64` cgo,go1.25.1,约1min)。②**MIUI 禁 adb 装**(`INSTALL_FAILED_USER_RESTRICTED`)→有 root 就 `push 到 /data/local/tmp + su -c 'pm install -r -g'` 绕过。③**Android8+(API26+)起服务必须 `am start-foreground-service`**,`am startservice` 对后台 app 报 `app is in background uid`。④**root 直接写 SharedPreferences xml,MIUI(SELinux enforcing)下 app 读不到**(root 写的 context 缺 app 沙箱 MLS 分类 `:c512,c768`)→ 表现为全取默认(server 空/无 -id/keepAlive=true)→ 修法 `su -c 'restorecon <xml>'` 重打标签;真实走 UI 点启动经 SharedPreferences API 写则标签自动对,无此问题。网络:真机手机 WiFi 与 PC 常不同段→测试走 USB 的 `adb reverse tcp:9091` + `ws://127.0.0.1:9091/agent`,生产填 LAN/VPS。
