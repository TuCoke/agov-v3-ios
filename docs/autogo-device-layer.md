# 设备能力层实现蓝图（照抄 AutoGo，自建开源版）

> 本文是"设备端怎么自激活/动手/看控件/输入"的**实现蓝图**,全部基于**扒 AutoGo 源码**得到的已核实结论:
> `android-agent/AutoGo`(Go API 桩)、`AutoGo-APK`(Java 壳)、`AutoGo-APK/app/libs/privshell.aar`(**CFR 反编译**,源码在 scratchpad)、闭源 `libAutoGo.so`(字符串)。
>
> **两条铁律**
> 1. **设备能力层完全照抄 AutoGo(成熟、坑都趟过);产品拓扑层(云 server + LLM/MCP 编排 + React/Tauri 控制台)是我们自己的,绝不抄成手机脚本工具。**
> 2. **以 AutoGo 的"技术方案/行为"为准,绝不依赖它的闭源产物(`privshell.aar` / `libAutoGo.so`)。** 我们离开 AutoGo 就因它闭源核说关就关。好在——**AutoGo 自己也是站在开源库上的**(见下),所以"和 AutoGo 差不多"= 用它用的那些开源库,天然不碰它的闭源件。

---

## 0. 整体架构对比

**AutoGo = 手机为中心**:`app 启动器 → libAutoGo.so(Go 引擎:gin/rhino/imgui/motion/uiacc/images/yolo)` + `privshell` 自激活 + `shell.dex`(shell uid 助手,binder 回传)。用户在手机上写 JS / 连本机网页控这一台。

**我们 = 云为中心**:`中心 server(PC/VPS) ←WS→ agent.bin(Go, shell uid)` + `MCP/LLM 编排` + `React/Tauri 控制台`,多设备云控。手机是瘦 agent。

**分层照抄**:设备端"手/眼/控件/输入/自激活/兼容兜底"照抄 AutoGo;"谁指挥/在哪看/怎么编排"是我们的。

---

## 1. 自激活 / 提权（独立 `activator` 模块,APK 侧）

### 1.1 privshell 反编译真相(非猜)

**privshell = 薄编排 + 3 个成熟开源库**:
| 库 | 作者 | 作用 |
|---|---|---|
| `io.github.muntashirakon:libadb-android` | MuntashirAkon(App Manager) | **App 内自建 ADB 客户端**:`AbsAdbConnectionManager`/`AdbStream`;`connect`/`shell:`/`tcpip:`/**无线配对 doPairing** |
| `com.topjohnwu.superuser`(libsu) | topjohnwu(Magisk) | root shell |
| BouncyCastle(`bcprov`+`bcpkix`) | — | adb 认证的 RSA-2048 密钥 + 自签 X.509 证书 |

privshell 自己只写了这些(都已反编译可读):
- `AdbConnectionManager extends AbsAdbConnectionManager`:`generateKeyPairAndCertificate`(BouncyCastle,CN=PrivShell)→ 存 `filesDir/adb_key`+`adb.crt`;`executeCommand(host,port,"shell:"+cmd)`、`enableTcpip(...,"tcpip:"+p)`、`doPairing(host,port,code)`。**非常薄**。
- `AssetRuntime`:把 `shell.dex`+`run.sh` 从 assets 拷到 `/sdcard/Android/data/<pkg>/files/`(**外部存储,shell 用户可读**),chmod 755/644;按 app 更新时间决定是否重拷。
- `RootActivator`(libsu:`sh run.sh`、`getprop service.adb.tcp.port`)。
- `WirelessPairingManager`(见 1.3)、`WirelessDebugFlowController`(编排配对 UI 流)、`PairingCodeInputActivity`/`WirelessDebugPromptActivity`(配对码输入 UI)。
- `BinderShellClient` + `BinderReceiverProvider`(ContentProvider):shell.dex 把 `IMyShellService` binder 经它回传;`exec()`/`id -u` 判权限。

### 1.2 三条拿 shell 的路(PrivShellManager)

```
getPermissionStatus() = 经 binder 跑 "id -u",拿到 uid=2000 → 已激活,-1 → 未激活
requestPermissionByRoot     : AssetRuntime.ensureCoreAssets → libsu 跑 "sh run.sh" → waitForShellReady
requestPermissionByAdbTcp   : 读 service.adb.tcp.port → libadb 连 127.0.0.1:port → 跑 "sh run.sh"
requestPermissionByWirelessDebug : 配对流程(1.3)→ 连上 → 跑 "sh run.sh"
```
`run.sh`(实测原文):
```sh
pkill -f com.activator.Main
cp shell.dex /data/local/tmp/shell.dex
nohup app_process -Djava.class.path=/data/local/tmp/shell.dex / com.activator.Main >/dev/null 2>&1 &
```

### 1.3 无线调试配对(免电脑核心,`NsdManager` + libadb)

安卓自带 `NsdManager`(mDNS/DNS-SD)发现两个服务:
- `_adb-tls-pairing._tcp` —— 用户在"开发者选项→无线调试→**使用配对码配对设备**"时出现的配对服务(host+port);
- `_adb-tls-connect._tcp` —— 配对成功后 adbd 的 TLS 连接端口。

流程:
1. `startPairingDiscovery` → 发现并 resolve `_adb-tls-pairing._tcp` → 得 host+port(带 5s 超时 + 3 次重试,处理 `ALREADY_ACTIVE`)。
2. 用户在手机无线调试页看到**配对码**,输入 App。
3. `AdbConnectionManager.doPairing(host, pairPort, code)`(libadb 内部做 SPAKE2/TLS 握手,存 RSA key)。
4. `awaitConnectEndpoint` → 发现 resolve `_adb-tls-connect._tcp` → 得连接 host+port。
5. `connect(host, connectPort)` + `executeCommand(..., "shell:...")` → 以 shell uid 跑命令。
6. **首次**要用户开无线调试 + 输一次配对码 + 系统弹"允许调试"点一次;之后 App 存了 RSA key 长期免电脑(重启后端口会变,需重新发现/可能重开无线调试)。

### 1.4 我们的 activator(比 AutoGo 更简单)

AutoGo 要 `shell.dex` + binder 回传,是因它主体是普通 App、要反复 `exec`。**我们的 agent 本身就是要常驻的 shell 进程**,所以:
- activator(APK 侧,普通 uid)只需:**拿到 shell 会话 → 部署并 `nohup agent.bin -server ... &` 起 agent** → 完事。**不需要 shell.dex / IMyShellService / BinderReceiverProvider 那套。**
- 三条路同 AutoGo:root(libsu)/ adb-tcp(libadb)/ 无线调试(libadb + NsdManager)。
- agent 起来后是 shell uid → 再由它拉起 `utils.dex`(第 2~4 节)。

**依赖**:`io.github.muntashirakon:libadb-android`(查最新版)+ `com.github.topjohnwu.libsu:core`(+`:service` 若需)+ BouncyCastle(`bcprov-jdk15on`/`bcpkix-jdk15on` 的 android 兼容版)。
**现状 vs 缺**:已有 root 自激活(`AutoAgent/Shell.selfGrant`)+ PC adb;**缺免root免PC的无线调试自激活**(治"放一夜/重启/没PC打不开")。

---

## 2. 注入（`utils.dex`,injectInputEvent）

AutoGo 走 `InputManager.injectInputEvent`(**不是** /dev/input、**不是**无障碍)。要点:
- 拿实例:先 `android.hardware.input.InputManager.getInstance()`;**安卓14+ 用 `InputManagerGlobal.getInstance()`**(反射兼容)。
- `injectInputEvent(InputEvent, int mode)`,mode=0(ASYNC);@hide → 反射 + `setAccessible(true)`(app_process shell 不吃隐藏 API 黑名单)。
- 触摸:`MotionEvent.obtain(downTime, now, action, pointerCount, PointerProperties[], PointerCoords[], ...)`,source=`SOURCE_TOUCHSCREEN`;多指 `ACTION_POINTER_DOWN/UP | (index<<ACTION_POINTER_INDEX_SHIFT)`,一 gesture 共用 downTime。
- 按键:`KeyEvent(...)`,source=`SOURCE_KEYBOARD`。
- 比 `input` 命令快(不每次起 JVM)、多指、跨 ROM 稳。
- **✅ 已实现并验证(2026-07-22)**:`agent/utils/Utils.java`(com.autogov.utils.Utils,多指 MotionEvent + 版本安全反射)→ `build.bat` 编 `utils.dex`;agent 侧 `agent/motion/utilsbridge.go` 常驻 app_process 拉起、管道发命令;`motion.go` 的 Tap/Swipe/Touch/Key **优先 utils(injectInputEvent)→ /dev/input → input 兜底**。**红米(无root HyperOS)实测:经公网 server→agent→utils.dex→injectInputEvent 发 POWER 键,屏幕真灭(mWakefulness Awake→Asleep)。**

---

## 3. 控件树（`utils.dex`,UiAutomation —— 最该补）

**AutoGo 用进程内 `android.app.UiAutomation`,不是 sh `uiautomator dump`。** libAutoGo.so 实锤字符串:`android.app.UiAutomation` / `UiAutomationConnection` / `mUiAutomation.connect/getWindows/setOnAccessibilityEventListener/getServiceInfo/setServiceInfo`。

标准写法(shell 身份才连得上):
```java
UiAutomationConnection conn = new UiAutomationConnection();
UiAutomation ua = new UiAutomation(handlerThread.getLooper(), conn);
ua.connect();                                   // 需 shell/system uid
ua.setServiceInfo(...);                          // flagRetrieveInteractiveWindows 等
ua.getWindows() / ua.getRootInActiveWindow();    // 读 AccessibilityNodeInfo 树
node.performAction(ACTION_CLICK/ACTION_SET_TEXT/ACTION_SCROLL_FORWARD/...); // 直接操作节点
ua.setOnAccessibilityEventListener(e -> ...);    // 收 UI 事件(弹窗/窗口变化)
ua.waitForIdle(idleMs, timeoutMs);               // 等界面稳定
```
优点(对比我们现在的 sh dump):**毫秒级 + 可 performAction + 可 waitForIdle + 事件驱动**。
⚠️ **冲突**:`uiautomator dump` 命令与进程内 `UiAutomation` 底层同一服务,**同时只能一个连接**。上了进程内 UiAutomation 就要**砍掉 `agent/uiacc` 的 sh dump**,别并用。FLAG_SECURE 窗口两法都读不到。

---

## 4. 剪贴板 / 中文输入（`utils.dex`,ime）

- 剪贴板:`ServiceManager.getService("clipboard")` → `IClipboard`,`getPrimaryClip/setPrimaryClip`(带调用包名如 `com.android.shell`;安卓12+ 需 AttributionSource)。
- 中文/任意文本:`injectInputEvent` **打不了字**(只能 keycode)。两条路(照 AutoGo/ADBKeyboard 兜底):① 设剪贴板 + 注入粘贴;② 切 IME(ADBKeyboard 式)`commitText`。不同 ROM 行为不一,照趟过的坑(8.1 设不了剪贴板等)。

---

## 5. 能力全景 + 分层归属

| 能力 | AutoGo 包 | 靠什么 | 归属 |
|---|---|---|---|
| 触摸/按键注入 | motion | injectInputEvent | **utils.dex** |
| 控件树(找+performAction+事件+idle) | uiacc | UiAutomation | **utils.dex** |
| 剪贴板 / 中文输入 | ime | IClipboard/IME | **utils.dex** |
| 通知读取 / SMS / 震动 | device/media | 框架服务 | **utils.dex**(按需) |
| 自激活(root/adb-tcp/无线调试) | privshell | libadb+libsu | **activator(APK)** |
| 装/卸/清/停/启用、拉起App、Intent | app | pm/am/cmd | **Go agent**(exec) |
| 分辨率/亮度/音量/电量/网络信息 | device/system | settings/dumpsys/getprop | **Go agent** |
| 找图/找色/OCR/YOLO/截屏/投屏 | images/ppocr/yolo | native+截屏 | **Go agent**(已有大半) |
| 文件/HTTP/KV | files/https/storages | 标准库 | **Go agent** |
| 虚拟屏 / 手机上 JS / 手机上 imgui/console | vdisplay/rhino/imgui | — | **不做**(拓扑不同) |

---

## 6. 缺口 + 落地顺序

**已有**:注入(input/dev-input,慢)、找图(多尺度)、YOLO、控件树(sh dump,慢/只读/点中心)、截图、投屏、App launch/前台、device 基本、连接健壮性。
**缺**:免PC无线调试自激活、中文输入、剪贴板、injectInputEvent(升级)、UiAutomation(升级控件树,含 waitForIdle/事件)、找色/多点找色、通知读取、device/app 命令补全。
**顺序建议**(价值/依赖):① injectInputEvent → ② 中文输入+剪贴板 → ③ UiAutomation 控件树 → ④ 找色 → ⑤ device/app 补全 → ⑥ OCR(有 LLM 视觉兜着,最后)。自激活(activator)可作并行独立线;不阻塞上面(现用 PC adb 起 agent 即可开发能力层)。

**进度**:①②③④ 已通;**⑤ device/app 命令补全 + uiacc 选择器/滚动 已实现**(见 §9);剪贴板、通知读取、OCR 待做。

---

## 9. 已实现:app/device 批量命令 + uiacc 选择器/滚动(2026-07)

对标 AutoGo `app`/`device` 包的**函数名/语义**,底层用 shell(agent 为 shell uid,pm/am/settings/media/cmd 免 root 可跑)。AutoGo 源是空实现(API 契约),真实现在其闭源二进制——我们照契约用 shell 自建(护城河)。

**新增能力(agent 侧)**
- `agent/app/app.go`:`List`(pm list)、`Info`(dumpsys 版本)、`Uninstall`/`Install`/`Clear`/`ForceStop`/`Enable`/`Disable`(disable-user)/`OpenSetting`。
- `agent/device/device.go`:亮度 `GetBrightness`/`SetBrightness`/模式(settings);音量 `GetVolume`/`SetVolume`、`Vibrate`、`IsScreenOn` **优先走 utils.dex 框架(scrcpy 式 FakeContext),shell 回退**(见下"两条通用路线比较");`Reboot`/`SetDisplayPower`/`GetIp`/`GetWifiMac`/`GetAndroidId`。
- `agent/uiacc`:选择器补 `textStartsWith`/`textMatches`(正则)/`descContains`/`idContains`;`utils.dex` 加 `ui.scroll`(UiAutomation `ACTION_SCROLL_FORWARD/BACKWARD`,回退整屏滑动)。

**命令名(server→agent,proto.Cmd)**:`app_list`/`app_info`/`app_uninstall`/`app_clear`/`app_stop`/`app_enable`/`app_disable`/`app_setting`/`app_install`;`set_brightness`/`set_volume`/`set_screen`/`reboot`/`vibrate`/`device_info`;`ui_scroll`。

**查询往返**:查询类命令(app_list/app_info/device_info)走 `hub.Query`——按 `cmd.id` 下发、agent 把 id 原样回填到 `op_result{id,data}`、server 按 id 精确配对(仿 uiWaiters 但按 id 不 FIFO,避免和 fire-and-forget 的 op_result 串味)。动作类命令 fire-and-forget(SendCmd)。

**MCP 工具(LLM/brain,= 冻结 API 边界)**:`list_apps`/`app_info`/`uninstall_app`/`clear_app`/`stop_app`/`set_app_enabled`/`install_app`;`device_info`/`set_brightness`/`set_volume`/`set_screen`/`vibrate`/`reboot_device`;`ui_scroll`;`ui_tap` 选择器描述已扩展。

### 两条"通用"路线的比较(实锤,别猜)

**AutoGo 走 shell**:反编译显示 `device`/`app` = shell 命令——`Shell.exec()` → `com.song.privshell.PrivShellManager.exec(cmd)`,以 shell/root 身份跑(libAutoGo.so 有 `dumpsys window | grep mCurrentFocus`/`getprop` 等明文命令串 + os/exec;无 AudioManager/getStreamVolume 框架符号)。它的 `ServiceManager.java` 只是编译期影子类,device 没用。AutoGo `Vibrate` 文档标注"需要 root"。缺点:命令名各 ROM/版本会变、MIUI 无 root 改音量被 AppOps 拦。

**scrcpy 走框架(更通用,我们采用)**:scrcpy 在裸 app_process 里 `Workarounds.getSystemContext()`(反射 `ActivityThread` newInstance + `getSystemContext`)拿系统 Context,包成 `FakeContext` 把包名伪装成 `com.android.shell`(= shell uid 2000 的包名,A12+ 另带 `AttributionSource(SHELL_UID)`),再用标准框架 manager。框架 API 签名跨版本稳定,且 com.android.shell 身份通过 AppOps 校验——**MIUI 也能改音量**。

**我们的选择**:device 的"写"能力走 scrcpy 式框架(见 `agent/utils/Utils.java` 的 `ctx()`/`dev.*`),shell 作回退。**这比 AutoGo 的纯 shell 更通用**(HyperOS/A14 实测:shell 改音量被拦,框架成功 15→95)。

**已实现(HyperOS/A14 实测通过)**:
- 音量 `dev.volget/volset`(AudioManager)、震动 `dev.vibrate`(Vibrator/VibratorManager)、屏幕态 `dev.screen`(PowerManager.isInteractive)—— 走框架;回退 shell(`cmd media_session volume` / `cmd vibrator_manager` / `dumpsys deviceidle mScreenOn`)。
- 亮度:`settings put/get system screen_brightness`(AOSP 通用命令,各 ROM 一致、可读可写,无需框架)。
- pm/am(装卸清停启禁)、getprop、`ip addr`:AOSP 平台命令,各 ROM 一致。
- **关键坑**:`getSystemContext()` 内部 `new Handler` 需本线程有 Looper,裸 app_process 主线程没有 → 先 `Looper.prepareMainLooper()`(否则 `ctx()` 抛 "Can't create handler ... Looper.prepare()")。`dev.diag` 命令可查 ctx 状态/失败原因。

**仍受限**:WifiMac 被隐私锁(空);`reboot` 需 root/REBOOT;`disable` 只能 `disable-user`(对当前用户)。

---

## 7. 我们的模块映射 + 依赖

| 模块 | 位置 | 内容 | 依赖 |
|---|---|---|---|
| **activator** | `AutoAgent/app/.../activator/` | 自激活:root/adb-tcp/无线调试 → 起 agent | libadb-android + libsu + BouncyCastle + NsdManager |
| **utils(框架桥)** | `agent/utils/`(→ `utils.dex`) | injectInputEvent / UiAutomation / 剪贴板 / 中文 | 反射隐藏 API;javac+d8 编 dex |
| Go agent | `agent/*`(现有) | 编排 + exec(pm/am/settings) + native(找图/找色/OCR/YOLO/截屏/投屏) + 连接 | 现有 |

**agent ↔ utils.dex**:agent(shell)`app_process` 起 utils.dex,管道发命令(一行一条,binary/文本 base64),回 ok/payload。

---

## 8. 工程注意(坑)

- **不依赖 AutoGo 闭源件**(privshell.aar/.so)——用其同款开源库自建。
- utils.dex 生命周期:agent 探活重拉、随 agent 起停;隐藏 API 跨版本反射(安卓14 InputManagerGlobal 等)。
- 旋转/多分辨率:注入坐标与控件 bounds 都按当前 rotation 换算。
- 构建:`agent/utils/build.bat`(javac+jar+d8,d8 需 JDK11+;`.bat` 纯 ASCII,别加中文注释)。
- 无线调试:首次要用户开无线调试 + 输配对码 + 系统弹"允许"点一次;重启端口变要重发现。
- `uiautomator dump` 与进程内 UiAutomation 不能并存。
