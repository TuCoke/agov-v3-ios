# AutoGo 架构全解 + 我们如何对标(源码实证版）

> 目的：把 AutoGo 的真实架构彻底摸清（**每条标注 实锤/推测 + 证据**），再逐层对比我们现状、给出对标路线。
> 取证来源：
> - `AutoGo-src/`（`git clone github.com/Dasongzi1366/AutoGo`，**当前权威开源**，真 Go 源码）
> - `AutoGo-APK/`（用户提供的 APK 壳，包名 `com.auto.go`）
> - `libAutoGo.so`（仓库根，x86 的一颗 Go c-shared，`go tool nm` 可读符号）
> - `android-agent/`（本项目早期实验 + 打包了一份 AutoGo 真身 app-release）
>
> ⚠️ 重要澄清：仓库里有**两代/两套** AutoGo 痕迹，别混：
> - **当前版（权威，本文主线）**：独立 Go 二进制 + Java 助手 `com.ags.Main` + **Unix socket `@ags.socket`** + ashmem + Rhino。源码在 `AutoGo-src/`，实锤。
> - **旧版（另一套）**：`libAutoGo.so` 走 **JNI**（`com.autogo.GoJni` + 反调 Java + gin HTTP）。仅作旁证，不是当前主线。

---

## 0. 一句话总览

AutoGo = **一个独立的 Go 二进制（大脑/编排 + OpenCV 找图）** ⇄ **一个 Java 助手进程 `com.ags.Main`（框架访问 + Rhino JS 引擎）**，二者用 **Unix 抽象 socket + ashmem 共享内存**通信；外面再套一个 **Android App（`com.auto.go`）负责激活提权 + 对外控制 + 悬浮窗 UI**。**核心逻辑在 Go 二进制，框架能力在 Java 侧靠 Rhino 跑 JS，护城河（找图 OpenCV / imgui / 编码器）在闭源 native。**

这和我们**同构**（我们 = agent.bin + utils.dex + 管道），差距只在**桥的工程质量**。

---

## 1. 分发模型：真 Go SDK + cgo 链接闭源静态库 `libAutoGo.a`（实锤）

**证据**：`AutoGo-src/utils/utils.go:3-22`
```go
/*
#cgo arm64 LDFLAGS: -L../libs/arm64-v8a -lAutoGo
#cgo amd64 LDFLAGS: -L../libs/x86_64 -lAutoGo
#cgo 386  LDFLAGS: -L../libs/x86 -lAutoGo
char* shell(const char* cmd);          // 实现在闭源 libAutoGo.a
*/
import "C"
func Shell(cmd string) string { ... C.shell(cCmd) ... }
```
- 开源 SDK 是**能跑的真 Go 代码**，通过 `#cgo LDFLAGS -lAutoGo` **静态链接 `libs/<abi>/libAutoGo.a`**（闭源）。
- `libAutoGo.a` 很薄：只提供 `shell()`（`utils.go`）+ `shmem_init/read/write`（`utils/java.go`）等底层原语。重活不在这。
- ⚠️ **纠正我早先的错判**：我之前说"AutoGo=纯空壳+构建时 replace"——那是基于**本地 `android-agent/AutoGo` 那份被掏空的 mock 副本**（`go.mod` 注释自认"含 core 桩，真实实现由 com.auto.go 运行时提供"）。**真正的 GitHub 源码不是空壳，是真实现 + cgo 闭源 .a。**
- 对我们的意义：**"公开 API + 闭源核心"在 Go 里可行的正解 = cgo 包装 + 预编译 `.a` 静态库**（不是发 .so，也不是 replace 把戏）。见 [[closed-sdk-stub-model]] 需据此更新。

---

## 2. 运行时架构（当前权威版，实锤）

### 2.1 Go↔Java 桥：Unix 抽象 socket `@ags.socket`
**证据**：`AutoGo-src/utils/java.go`
```go
addr := net.UnixAddr{Name: "@ags.socket", Net: "unix"}   // 抽象命名空间 socket
conn, err = net.DialUnix("unix", nil, &addr)
// 连不上就自己拉起 Java 助手：
//   app_process -Djava.class.path=<dir>/ags.dex / com.ags.Main
// (ags.dex 由 //go:embed utils.dex 打进 Go 二进制)
```
- **Go 核心是独立二进制**（不是 .so，不靠 JNI），**懒启动** Java 助手 `com.ags.Main`（`ags.dex` 内嵌在 Go 二进制里，运行时释放）。
- 传输是 **Unix 抽象 socket**（`@` 前缀），不是我们的 stdin/stdout 管道。

### 2.2 桥协议（实锤，`java.go`）
- **Go→Java**：`conn.Write(model + "|" + msgId + "|" + payload + "")`，``(RS) 分隔；`model` 如 `"js"`；`msgId` 6 位。
- **Java→Go**：12 字节定长头（6 位 msgId + 6 位 body 长度）+ body，按 **msgId 关联**回对应请求的 channel（`msgChanMap`）。
- 两类调用：
  - `CallJavaMethod(model, str)` = **请求-响应**（等回执，12s 超时）。
  - `Send(str)` = **即发即忘**（注入等，不等回执）。

### 2.3 传帧：ashmem 共享内存(实锤)
**证据**：`java.go` cgo `shmem_init/shmem_read` + `//go:embed libashmem_{arm64,amd}.so` + `GetBitMapData()`。
- `ashmemSize=(w+40)*(h+40)*4`（RGBA）。
- **Java 抓屏 → 写 ashmem 共享内存 → Go `shmem_read` 读当前帧**做找图。零拷贝、快。
- `images.go:init` 里 `utils.Send("screenShotInit")` + `go readImage()` 循环读帧（实锤 `AutoGo-src/images/images.go`）。

### 2.4 框架访问 = Rhino JS(实锤)
**证据**：`AutoGo-src/rhino/rhino.go`
```go
func Eval(contextId, script string) string {
    return utils.CallJavaMethod("js", contextId+"|"+script)   // 发 JS 给 Java 侧 Rhino 执行
}
```
- Go 把 **JS 脚本**经 socket 发给 Java 助手，Java 侧 **Rhino** 执行（JS 能 `importClass(Packages.android...)` 直连**任意** Android 框架类）。
- 还内嵌 **`utils.js`**（`//go:embed utils.js`），init 时 `CallJavaMethod("js","_utils|"+_utils_js)` 注入为 JS "标准库"（含 `wmSize()`、控件树、剪贴板等 JS 实现）。
- **精髓**：加框架能力 = **写 JS**，不用改 Java——极其灵活。

---

## 3. 各能力的真实实现（逐条，实锤源码）

| 能力 | AutoGo 真做法（源码证据） |
|---|---|
| **触控注入** | `motion.go`:`utils.Send("d\|x\|y\|fid")`/`"m\|"`/`"u\|"`/`"s1\|..."`(swipe)/`"s2\|..."`(贝塞尔)/`"k\|code"`(按键) → socket 即发即忘,Java/native 侧执行 |
| **导航键** | `Home/Back/Recents`=`KeyAction(KEYCODE_*)`;`PowerDialog`=cgo `C.system("input keyevent --longpress KEYCODE_POWER")`;`QuickSettings`=`C.system("cmd statusbar expand-settings")` (`motion.go:73-83,110-117`) |
| **控件树/UiAutomation** | 全走 **Rhino JS**:`rhino.Eval("_node", "findOnce('sel')")`、`nodeCache[i].performAction(ACTION_CLICK)`,JS 侧持 `nodeCache` + UiAutomation 拿节点(WebFetch 佐证 + `libAutoGo.so` 里 `uiacc.*` 全 `CALL core.RhingEval` 实锤) |
| **剪贴板** | `ime.go`:`rhino.Eval("_ime","getClipboardText()")` / `setClipboardText(...)`;中文输入=SetClipText+粘贴键,英文=`utils.Shell("input text ...")` |
| **找图/找色** | `images.go` **纯 Go 真实现**(读 ashmem 帧 + OpenCV cgo MatchTemplate);`libAutoGo.a` 提供 OpenCV 绑定 |
| **设备信息** | `device.go` shell `getprop` 解析(parseProp)+ net 标准库 + rhino.Eval 兜框架(WebFetch+nm 实锤) |
| **Shell** | `utils.Shell()` = cgo `C.shell()`(闭源 .a);`motion.shell()` = cgo `C.system()` |
| **日志** | `utils.LogI/LogE` = cgo `__android_log_print`(实锤 `utils.go:12-18`) |

---

## 4. Android App(`com.auto.go`，即 AutoGo-APK)的角色（实锤,Agent C）

APK **本身无 JNI/无 .so/无 Go**,只做外围:
- **激活提权**:`ActivationManager` 轮询,依次 **root / adb-tcp / 无线调试**;全封装在 `app/libs/privshell.aar`(`com.song.privshell`)。
- **Shizuku 式特权 shell**:`app_process ... com.activator.Main`(shell.dex)拿 shell/root uid,binder 回传 App(`Shell.exec` 经此特权执行)。
- **部署+拉起 Go 核心**:`ScriptController.start()` → `Shell.exec("<dir>/app -pid=<apkpid>")`(把 APK 的 pid 传给 Go 看护)。
- **控制协议 `ControlServer`**(端口 **8989**,单端口 **二进制长度前缀** `[msgId][len][cmd][payload]` + HTTP 复用):命令 RUN_JS/SHOW_UI/MOVE_BALL/SET_PID/ALERT/TOAST 等。
- **Rhino JS 宿主 + 悬浮窗 UI**(FloatingBallService)+ 开机自启(BootReceiver)。
- **无线激活**:ADB-TLS 自配对(NSD/mDNS 发现 + 通知 RemoteInput 输配对码),conscrypt+BouncyCastle。见 [[wireless-activation-notif]]。

> 注:APK 视角里 Go 核心是"独立进程 + socket";截屏由 Go 核心自己做(有 shell/root 权限直接 screencap),APK 无 MediaProjection(实锤:grep 零命中)。

---

## 5. 旧版旁证：`libAutoGo.so`（JNI 架构，非当前主线）

`go tool nm libAutoGo.so`(x86,实锤,Agent B):
- JNI:`Java_com_autogo_GoJni_{GoMain,ProcessBitmap,ProcessImageReader}` + `JNI_OnLoad`;Go **反调 Java** 16 个 `CallJava*`(TouchDown/RhinoEval/AppLaunch/...);数据流 Java 抓帧→`ProcessBitmap`→`WriteBitmap`。
- 内嵌 **gin HTTP 服务** + OpenCV/imgui cgo + `_uiacc_js`。
- 这是**更老/另一套**(JNI in-process),与当前 socket 版不同。**当前对标以 §2 socket 版为准。**

---

## 6. 视频流：已从开源移除、完全闭源（实锤 + 可见替代）

- **当前开源无视频**(实锤):`AutoGo-src` 无 `core` 包,全仓无 `h264/screenrecord/mediacodec`,git squash 单提交。**编码器实现看不到了。**
- **旧 API 形状**(本地 mock `android-agent/AutoGo/core/core.go` 保留):
  ```go
  type H264StreamCallback func(displayId int, data []byte)   // 1.16.2 起带 displayId
  H264StreamSetCallback(cb); SetEncoderParams(分辨率,码率,帧率)
  StartEncoding(displayId); StopEncoding(displayId)
  ```
  **带 `displayId` ⟹ 强指向 scrcpy 式 VirtualDisplay + MediaCodec 编屏 Surface**(非 screenrecord),H264 经回调给 Go。**闭源,不可见。**
- **手上的 `libAutoGo.so` 是精简构建,不含视频**(实锤:无任何编码符号)。
- **唯一可见/可抄的替代 = 本项目 `android-agent/video.go`**(实锤,完整可读):`screenrecord --output-format=h264` 裸流 → 按 NAL 边界切 → WS 二进制帧发。注释直说"core H.264 被作者关闭,改 screenrecord"。
- **结论**:想要 AutoGo 同款视频只能**自研**(MediaCodec+VirtualDisplay,scrcpy 式,支持多屏)或用 **screenrecord**(简单可见,我们已在用)。见 [[autogo-core-video-disabled]]、[[video-static-idr-hold]]。

---

## 7. 我们 vs AutoGo 逐层对比

| 层 | AutoGo（当前版） | 我们现在 | 差距/对标点 |
|---|---|---|---|
| **Go 核心** | 独立二进制(cgo 链 libAutoGo.a) | **独立 agent.bin(cgo OpenCV/YOLO)** | ✅ **同构**,不需改 .so/JNI |
| **Java 助手** | `com.ags.Main`(ags.dex,内嵌) | **utils.dex(app_process 起)** | ✅ 同思路 |
| **桥传输** | **Unix 抽象 socket `@ags.socket`** | **stdin/stdout 管道**(已加长度前缀分帧) | ⚠️ 可升级为 socket(双向更干净、天然 id 关联) |
| **桥协议** | `model\|msgId\|payload` + msgId 关联 | 我们:按行/长度前缀,op/ui 已按 id 关联 | 大体相当 |
| **传帧** | **ashmem 共享内存**(零拷贝快) | screencap/base64 | ⚠️ 可上 ashmem 提速 |
| **框架能力** | **Rhino JS 通用 eval**(加能力=写 JS) | **utils.dex 逐能力写 Java** | ⚠️ 可考虑 Rhino 通用桥(灵活但引 Rhino 依赖) |
| **找图** | Go+OpenCV(读 ashmem 帧) | ✅ Go+OpenCV(FindImage/Scaled/MultiScale) | ✅ 我们甚至更全 |
| **激活/提权** | privshell(root/adb-tcp/无线 ADB-TLS)+Shizuku 式 | activator(部分)+APK 壳 | ⚠️ 补齐无线/Shizuku |
| **视频** | 闭源 MediaCodec+VirtualDisplay(不可见) | screenrecord/capture | 自研或 screenrecord |
| **对外控制** | ControlServer 8989(TCP+HTTP)+ gin | 我们:Go server + WS + MCP | 各有侧重(我们多了 MCP/LLM) |
| **用户可编程** | **Rhino JS 脚本**(apkctl.Eval)+ Go SDK(cgo .a) | LLM+MCP(现);Go SDK/脚本待定 | 见 [[user-programmability]] |

---

## 8. 对标路线建议（结论）

**核心结论:我们架构方向对了(独立 Go 二进制 + Java 助手),不用折腾 c-shared .so + JNI。** 真正值得对标 AutoGo 的是**桥的工程质量**,按性价比排:

1. **桥 管道→Unix 抽象 socket**(对标 `@ags.socket`):双向、天然多路复用、id 关联干净;顺手解决我们管道那些历史病。**中等改动。**
2. **传帧上 ashmem 共享内存**(对标 shmem):找图/投屏取帧零拷贝提速。**中等改动,收益大。**
3. **(可选)Rhino 通用 JS 桥**:一个 `eval(js)` 端点让"加框架能力=写 JS 不改 Java"。灵活性巨大,但引入 Rhino 依赖 + 写 JS 标准库。**大改动,战略选择。**
4. **激活补齐**:无线 ADB-TLS + Shizuku 后端(privshell 思路)。见 [[wireless-activation-notif]]。
5. **视频**:自研 MediaCodec+VirtualDisplay(scrcpy 式)或维持 screenrecord。
6. **分发模型**:若做开发者轨,用 **cgo 包装 + 闭源 `.a`**(AutoGo 实证可行),更新 [[closed-sdk-stub-model]]。

**不建议**:把 agent 改成 c-shared .so + JNI(那是 AutoGo **旧版**;当前版就是独立二进制,我们已对齐)。

---

## 附:关键证据文件
- 桥真身:`AutoGo-src/utils/java.go`(@ags.socket + CallJavaMethod/Send + ashmem)、`utils/utils.go`(cgo -lAutoGo + shell)、`utils/{utils.dex,utils.js,libashmem_*.so}`
- 能力真实现:`AutoGo-src/{motion,ime,device,images,rhino}/*.go`
- 分发:`AutoGo-src/libs/<abi>/libAutoGo.a`(闭源静态库)、`go.mod`(module github.com/Dasongzi1366/AutoGo)
- APK 壳:`AutoGo-APK/app/src/main/java/com/auto/go/*`、`app/libs/privshell.aar`
- 旧版旁证:`libAutoGo.so`(`go tool nm`)
- 视频:`android-agent/AutoGo/core/core.go`(旧 API)、`android-agent/video.go`(screenrecord 可见替代)
