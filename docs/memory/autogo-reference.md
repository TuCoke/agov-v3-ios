---
name: autogo-reference
description: 参考框架 AutoGo 的源码位置 + 它的注入/提权真相;实现功能前必先读它
metadata: 
  node_type: memory
  type: reference
  modified: 2026-07-23T06:46:58.451Z
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
---

设备端 agent 参考的 AutoGo(Go 写的安卓自动化框架)。上游:**https://github.com/Dasongzi1366/AutoGo**

**⭐ 用户明确要求(2026-07-22,feedback):以后要实现任何功能,先阅读 AutoGo 看它怎么做——它比较成熟。** 别自己乱想乱实现;拿不准/实现错了要删掉重来,保持我们框架。**How to apply**:动手前先在下面三处本地源码里找 AutoGo 对应实现,读懂它的手段再动手([[prefer-mature-solutions]] 同理:成熟方案优先)。

**⭐ 架构全解见 `docs/autogo-architecture.md`(2026-07-23,git clone 上游源码 + 4 子代理实证,标注实锤/推测)。要点:AutoGo = 独立 Go 二进制 + Java 助手 `com.ags.Main` + Unix 抽象 socket `@ags.socket` + ashmem + Rhino JS 框架桥;我们已对标做了内嵌 dex + socket 桥。**

**本地/上游源码**:
- **`AutoGo-src/`(git clone 的上游真源码,已 .gitignore)** —— **是能跑的真 Go 代码**(不是桩!):`utils/utils.go` `#cgo -lAutoGo` + `char* shell()`,分发 = 真 Go SDK + cgo 链接闭源 `libs/<abi>/libAutoGo.a`;device/ime/motion 真实现(shell/net/rhino.Eval/utils.Send)。**更正**:早先说的"android-agent/AutoGo 只是空桩"是因为那份是**本地 mock 副本**,上游不是。
- `AutoGo-APK/`(壳,**Java 开源**,包名 `com.auto.go`)—— ActivationManager / infra/shell/Shell / control/ControlServer(TCP 8989 长度前缀+HTTP)/ IME / overlay/FloatingBall / entry/BootReceiver + RhinoJavaScriptEngine。
- `AutoGo-APK/app/libs/privshell.aar`(第三方 `com.song.privshell`)—— 提权本体。
- `libAutoGo.so`(仓库根,x86,另一较老 JNI 版旁证:`com.autogo.GoJni` + 反调 Java + gin HTTP;`go tool nm` 可读)。
- `AutoGo-APK/`(壳,**Java 开源**)—— ActivationManager / infra/shell/Shell / control/ControlServer / IME / overlay/FloatingBall / entry/BootReceiver;还有 `android/os/ServiceManager.java` 桩(为编译时拿隐藏系统服务 binder)。
- `AutoGo-APK/app/libs/privshell.aar`(第三方 `com.song.privshell`)—— 提权本体。

**AutoGo 注入/提权真相(2026-07-22 扒源码确认)**:
- **不用无障碍**(AutoGo-APK Manifest 没声明任何 AccessibilityService)。原因:无障碍会被 App/游戏反外挂检测、且锁屏受限。
- **提权 privshell(2026-07-22 CFR 反编译实锤,非 Shizuku)**:privshell 是**薄编排 + 3 个成熟开源库**——`io.github.muntashirakon:libadb-android`(App 内自建 ADB 客户端:adb-tcp/无线调试配对 doPairing/shell:/tcpip:)+ `com.topjohnwu.superuser`(libsu,root)+ BouncyCastle(RSA+X.509 给 adb 认证)。三条路 root/adb-tcp/无线调试。**我们要"和 AutoGo 差不多"就用这几个库**(不引闭源 privshell.aar、也不是 Shizuku)。反编译源码在 scratchpad,细节见 `docs/autogo-device-layer.md`。
- **核心手法**(privshell 的 `assets/run.sh`):`app_process -Djava.class.path=/data/local/tmp/shell.dex / com.activator.Main` 起一个 **shell uid(2000)** 助手,注册 Binder `IMyShellService` 经 `BinderContainer` 递回 App —— 和 Shizuku UserService 一模一样。App 调这 binder 就能以 shell 身份干活 + `ServiceManager.getService` 拿系统服务。
- **注入**:shell uid + 系统服务 binder → 隐藏 `IInputManager.injectInputEvent`(`input`/uiautomator 那条,跨 ROM 稳、快、多点)。

**对我们的启示(已验证)**:我们的 agent 本来就是 **shell uid(2000,在 input 组)**跑的(adb 部署),`input`/InputManager 注入在红米 HyperOS **实测可用**(`input keyevent 26` 真把屏灭了)。所以之前"HyperOS input 被封、要用无障碍"是**误判**,无障碍那套已删。要完全对齐 AutoGo(快/多点/丝滑),下一步是把慢的 `input` 命令换成**直接 binder injectInputEvent**。见 [[injection-no-root-needed]]、[[apk-shell-plan]]、[[motion-inject-c-32bit]]、[[agent-connection-robustness]]。中文输入=剪贴板+粘贴见上游(279 行,[[remote-clipboard-todo]])。
