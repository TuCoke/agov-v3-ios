---
name: autogo-reference
description: 参考框架 AutoGo 的源码位置 + 它的注入/提权真相;实现功能前必先读它
metadata: 
  node_type: memory
  type: reference
  modified: 2026-08-14T04:05:26.643Z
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

## 2026-08-14 反编译实锤:AutoGo 的屏幕层怎么做的(以及它没做什么)

扒 `libimgui.so`(arm64,3.0M)的符号,结论:

**① 它不建虚拟屏,走"自建图层 + 镜像主屏"。**
公开面是 `android::ANativeWindowCreator::{Create,Destroy,SetVisibility,UpdateWindowInfo,
GetComposerInstance,ProcessMirrorDisplay,m_cachedSurfaceControl}`,内部用
`SurfaceComposerClient::mirrorSurface`(2 个重载)+ `detail::CalcMirrorLayerTransform(f,f,f,f,f)`
+ `SurfaceControl::{getSurface,getParentingLayer,setLayer,disconnect}`。
**`createDisplay`/`setDisplaySurface`/`setDisplayProjection` 一个都没有** —— 服务的是悬浮窗/hud/预览窗,
不是投屏。⚠️ 所以【投屏这条路 AutoGo 没趟过,抄不到】,而且它也没有任何编码器代码。

**② 兼容层 = 运行时符号解析表(值得抄的就是这个)。** 不是 `if (sdk>=29)`:
- `detail::apis::libgui::{SurfaceComposerClient, SurfaceComposerClient::Transaction, Surface,
  SurfaceControl, LayerMetadata, WindowInfoHandle}::Api` + `libutils::{RefBase,String8}::Api`
- `detail::types::apis::ApiDescriptor<44>`(44 个描述符)、`detail::ApiResolver::Resolve()`(解析一次缓存)
- `detail::compat::SystemVersion`(版本枚举,兜"符号在但语义变了")
- **同一功能的历史变体全列**:token 三套(`getBuiltInDisplay`/`getInternalDisplayToken`/`getPhysicalDisplayIds`)、
  info 两套(`getDisplayInfo`/`getDisplayState`)、事务两套(`open/closeGlobalTransaction` 与 `Transaction::*`+`apply(b)`/`apply(b,b)`)、
  签名漂移各两版(`setLayerStack` j vs ui::LayerStack、`setInputWindowInfo`、`mirrorSurface`、`SurfaceControl::setLayer` i/j)
- **Transaction 的构造**:把 `TransactionC2Ev`(默认构造)和 `TransactionC2ERKS1_`(拷贝构造)都列进表,
  再用 `GetDefaultTransaction` 维护单例复用 —— 这正是我们卡住的那个坎的解法
- **最后兜底:解析 dumpsys 文本**(`DumpDisplayInfo`/`ParseDumpDisplayInfo`/`MakeFromRawDumpInfo`/`ParseInt32`/`Trim`
  + 二进制里的 `dumpsys` 字符串),符号全废时从文本里抠屏幕参数
- 输入侧同构:`InputChannel`/`InputConsumer`/`InputWindowInfo::addTouchableRegion`/`WindowInfoHandle`
  + 另一个 `..._dispatcher::detail::compat::SystemVersion`

**③ 扎心的一条**:雷电 Android 9 x86_64 的 libgui **没导出 `TransactionC2Ev`**(只有拷贝构造)——
说明 AutoGo 这套在那个镜像上也会掉兜底路。**不只是版本之间不同,同版本的不同构建(模拟器 vs 厂商 ROM)
导出符号也不同** → 这条路的性质是"持续对付各版本各 ROM",不是"写一次就完"。见 [[video-capture-todo]]。

## 2026-08-14(二)重大更正:虚拟屏和取帧【都在 AutoGo 自己的 Java 桥里】

上一节我按 `libimgui.so` 的符号推断"AutoGo 不建虚拟屏、取帧没证据"——**两条都错了**。
证据不在 so 里,在 `AutoGo-src/utils/`(**是源码,不是反编译**)和它的桥 dex 里。

**`AutoGo-src/utils/java.go`(源码)白纸黑字**:`//go:embed utils.dex` + `//go:embed libashmem_arm64.so`
(该 so 导出 `Java_com_Ashmem_init/write`,是 JNI 库);init 里 `net.DialUnix("@ags.socket")`,
连不上就 `pkill -f com.ags.Main` 然后
`nohup sh -c 'export LD_LIBRARY_PATH=...; app_process -Djava.class.path=<dir>/ags.dex / com.ags.Main' &`;
再 `ashmemSize=(w+40)*(h+40)*4` → `C.shmem_init()`;`GetBitMapData()` = `shmemRead()`(Go 侧 mmap 读活帧)。
协议:发 `model|msgId(6位)|payload`,回 `msgId(6)+len(6)+body`;连分辨率都问 Java 要
(`WmSize()` → `CallJavaMethod("js","_utils|wmSize()")`)。
**和我们的 agent.bin + utils.dex + `@autogov-bridge` 完全同构**(我们注释里本就写着"对标 AutoGo @ags.socket")。

**桥 dex 里的实锤** —— ⚠️ `utils.dex` 其实是个 **ZIP**(`PK\x03\x04` 里装着压缩的 classes.dex),
直接 grep 一无所获,**必须先解压**(我第一次就栽在这,误判成"什么都没有"):
`Landroid/hardware/display/VirtualDisplay;` / `createVirtualDisplay` / `recreateVirtualDisplay`、
`Landroid/view/SurfaceControl;` / `createDisplay`(公开 API 和隐藏 API 两条路都备着)、
`Lcom/Ashmem;`(取帧)、`InputManager`×3 + `injectInputEvent`(注入)、`Rhino`×6(JS);
**`MediaCodec` 0 次** —— 这版没有编码器,和「1.16.2 关掉 H.264」一致。

**APK 壳子确认无关**:39 个 java 文件里 MediaCodec/SurfaceControl/createDisplay/MediaProjection/
screenrecord/capture **全部零命中**;manifest 只有 `FOREGROUND_SERVICE_DATA_SYNC`,
**连 MediaProjection 权限都没有**。壳子只干激活/悬浮球/脚本UI/WebUI/IME/开机自启/本地控制服务(8989)。
另:`libAutoGo.a` 只有 76KB、里面只有 log 符号 —— 是胶水不是引擎,印证 [[closed-sdk-stub-model]]。

### 结论(会改变决策的那条)
AutoGo 的真实分工:**Java 桥 = 虚拟屏 + 取帧 + 注入 + JS;原生 C++(libimgui)= 覆盖窗 + 镜像 + 输入通道**。
"实现在内核层"没错,**但它的内核层本来就带着一个 Java 桥**,屏幕这块的脏活恰恰是 Java 干的 ——
**我们参照的对象自己就没有"纯原生"这回事**。投屏走桥 = 走 AutoGo 的路,而我们的桥架构已经和它同构。
