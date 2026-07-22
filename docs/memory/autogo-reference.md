---
name: autogo-reference
description: 参考框架 AutoGo 的源码位置 + 它的注入/提权真相;实现功能前必先读它
metadata: 
  node_type: memory
  type: reference
  modified: 2026-07-22T06:38:51.371Z
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
---

设备端 agent 参考的 AutoGo(Go 写的安卓自动化框架)。上游:**https://github.com/Dasongzi1366/AutoGo**

**⭐ 用户明确要求(2026-07-22,feedback):以后要实现任何功能,先阅读 AutoGo 看它怎么做——它比较成熟。** 别自己乱想乱实现;拿不准/实现错了要删掉重来,保持我们框架。**How to apply**:动手前先在下面三处本地源码里找 AutoGo 对应实现,读懂它的手段再动手([[prefer-mature-solutions]] 同理:成熟方案优先)。

**本地源码三处**:
- `android-agent/AutoGo/`(motion/uiacc/ime/images/opencv/rhino/…)—— **只是 API 桩**(函数体空),真实现编在闭源 `libAutoGo.so`(10MB Go+cgo,binder 用整数事务码,无明文方法名字符串,静态扒不出细节)。
- `AutoGo-APK/`(壳,**Java 开源**)—— ActivationManager / infra/shell/Shell / control/ControlServer / IME / overlay/FloatingBall / entry/BootReceiver;还有 `android/os/ServiceManager.java` 桩(为编译时拿隐藏系统服务 binder)。
- `AutoGo-APK/app/libs/privshell.aar`(第三方 `com.song.privshell`)—— 提权本体。

**AutoGo 注入/提权真相(2026-07-22 扒源码确认)**:
- **不用无障碍**(AutoGo-APK Manifest 没声明任何 AccessibilityService)。原因:无障碍会被 App/游戏反外挂检测、且锁屏受限。
- **Shizuku 式提权**:`ActivationManager` 三条路——root / adb-tcp / **安卓11 无线调试配对**(privshell 里 `AdbConnectionManager`+`WirelessDebugFlowController` 做 tcpip/pair,免 PC 免 root)。
- **核心手法**(privshell 的 `assets/run.sh`):`app_process -Djava.class.path=/data/local/tmp/shell.dex / com.activator.Main` 起一个 **shell uid(2000)** 助手,注册 Binder `IMyShellService` 经 `BinderContainer` 递回 App —— 和 Shizuku UserService 一模一样。App 调这 binder 就能以 shell 身份干活 + `ServiceManager.getService` 拿系统服务。
- **注入**:shell uid + 系统服务 binder → 隐藏 `IInputManager.injectInputEvent`(`input`/uiautomator 那条,跨 ROM 稳、快、多点)。

**对我们的启示(已验证)**:我们的 agent 本来就是 **shell uid(2000,在 input 组)**跑的(adb 部署),`input`/InputManager 注入在红米 HyperOS **实测可用**(`input keyevent 26` 真把屏灭了)。所以之前"HyperOS input 被封、要用无障碍"是**误判**,无障碍那套已删。要完全对齐 AutoGo(快/多点/丝滑),下一步是把慢的 `input` 命令换成**直接 binder injectInputEvent**。见 [[injection-no-root-needed]]、[[apk-shell-plan]]、[[motion-inject-c-32bit]]、[[agent-connection-robustness]]。中文输入=剪贴板+粘贴见上游(279 行,[[remote-clipboard-todo]])。
