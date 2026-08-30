# AutoGov SDK v5 —— 基于 AutoGo 源码分析重立的方案(2026-08-30,待拍板)

## 0. 我们从 AutoGo 学到的四条,直接定为原则
1. **单 Go 运行时**:SDK 真身是普通 Go 源码,和用户代码一起编成一个二进制;没有 .so 边界、没有 JSON。
2. **值钱的不在 Go 里**:系统 API 的"手"放在 Java 助手(dex,R8 混淆)、算法重活放在原生 .so(OpenCV/ncnn)、原语放在 C;Go 是胶水 + 纯 Go 算法,可见也无妨(-g garble 兜底)。
3. **命令走 socket,帧走共享内存**:脚本与 Java 助手之间只有这两条线;帧常驻内存,找色/找图零截屏。
4. **项目里只放空壳**:空壳由真身自动剥出(同路径同签名),build 时换真身;用户永远看不到真身。

比 AutoGo 多做一件事:**Java 助手是设备级共享单例**(多客户端),脚本与云控 agent 共用,不再抢 UiAutomation。

## 1. 分层(五层,每层一个职责)
```
L4  用户脚本 main.go                      import "autogov.dev/sdk/motion" …
L3  sdk/(真身,公开 API 面)              autogov.dev/sdk/{motion,uiacc,images,ocr,yolo,device,app,files,storages,https,system,ime,media,utils}
                                          像素坐标、*image.NRGBA 图像对象、实例式 ocr/yolo;纯 Go + 少量 cgo(match.cpp/-lyolo/-lppocr/inject.c)
    stub/(生成物)                         由 sdk/ 剥函数体得到,agov init 释放到用户项目 ./sdk
L2  core(能力核)                          现有 agent/{motion,uiacc,images,capture,device,app,files,storages,https,system,media,shell,ppocr,yolo}
                                          桥客户端(socket)、共享帧读端(mmap)、拟人曲线、选择器匹配、找色算法、shell 封装
                                          第一步直接 import agent 目录;第二步抽成中立模块 autogov.dev/core,agent 也 import 它
L1  Java 助手 utils.dex(com.autogov.utils) 注入 injectInputEvent / UiAutomation / 剪贴板 / 音量震动 / 持续截屏→共享内存 / Toast;设备级单例、多客户端、版本握手;R8 混淆
    原生 .so                               libopencv_java4 / libyolo / libppocr(ncnn)+ Go 侧 cgo:inject.c、match.cpp
L0  Android                               app_process(shell/root uid)、SurfaceControl 虚拟屏、InputManager、AccessibilityNodeInfo
```
**L3 与 L2 的关系**:L3 是"给人用的 API"(像素、图像对象、bool/零值风格、文档齐),L2 是"给程序用的内核"(归一化、error、agent 命令层也在用)。L3 函数体大多一行调 L2。第一阶段这样分两层可以**零改 agent**;第二阶段把 L2 抽成中立模块,L3/agent 都 import 它,两层仍保留(公开面 ≠ 内核面,便于以后改内核不动 API)。

## 2. 仓库形态(agent-sdk/)
```
agent-sdk/
├── sdk/            L3 真身:唯一 API 源(我们只维护这一份;文档写在这里,go doc 即用户手册)
├── stub/           生成物:tools/stubgen 从 sdk/ 剥函数体;//agov:shared 文件原样(纯 Go 真实现留给用户:Selector 链、utils、files.Path…)
├── helper/         L1:Utils.java / VideoEncoder.java(现 agent/utils)→ utils.dex;R8 规则;协议文档
├── native/         L1:inject.c、match.cpp 的 cgo 入口;libyolo/libppocr 构建脚本(现 agent/yolo/native、agent/ppocr/native)
├── tools/stubgen   sdk → stub(剥体 + 复制 shared)
├── tools/apicheck  stub 与 sdk 签名逐一比对;CI 用
├── agov/           L4 工具链 CLI(Go):init/build/run/stop/deploy/push/devices/connect/doctor/version/update;内嵌 stub 源、sdk 真身源(+core 源)、libs/<abi>、utils.dex、models
├── testdemoSDK/    用户样板(AutoGo 式 resources 布局)
└── docs/
```
删除:sokernel/、binding/(含 cabi)、libagov.so、tools/gen 的 JSON 模板。

## 3. 用户项目形态(照 AutoGo)
```
myscript/
├── go.mod          module myscript;replace autogov.dev/sdk => ./sdk
├── main.go
├── sdk/            空壳(stub 副本;agov init 释放、agov update 覆盖)
├── resources/
│   ├── META-INF/autogov.toml   appPackage / appName / 悬浮球等(打 APK 用)
│   ├── libs/<abi>/*.so          c++_shared / opencv / yolo / ppocr
│   ├── models/{ocr,yolo}        可选,缺省用 SDK 自带
│   └── assets/, ui/             模板图、脚本资源、(将来)WebView 页
└── build/<abi>/myscript
```

## 4. 流程

### 4.1 开发
```
agov init myscript  →  上面的目录;IDE 补全/go build/go vet 全对着空壳(纯 Go,秒过,不需要 NDK)
```

### 4.2 构建 `agov build -t arm64-v8a [-g]`
```
1 复制项目到临时目录(排除 sdk/ resources/ build/)
2 释放真身到用户机缓存 %LOCALAPPDATA%/agov/sdk-<ver>/{sdk,core}(首次或版本变化时)
3 临时 go.mod 两行 replace:autogov.dev/sdk => <缓存>/sdk    autogov1/agent(或 autogov.dev/core)=> <缓存>/core
4 CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC=ndk-clang;CGO 参数与 agent 完全一致(-I OpenCV;-lopencv_java4 -lyolo -lppocr -llog)
5 [-g] garble -literals -tiny
→ build/arm64-v8a/myscript(单二进制,一个 Go 运行时,内嵌 utils.dex)
```

### 4.3 部署与运行 `agov run`
```
推 /data/local/tmp/myscript/{myscript, libs/, resources/};起 cd … && LD_LIBRARY_PATH=libs AGOV_RES=resources ./myscript
跟 stdout;pid 落 /data/local/tmp/myscript/pid;日志同时落 /sdcard/logs/myscript.log;agov stop 杀 pid
```

### 4.4 运行期启动(SDK 内部自动)
```
core.bridge:  Dial @autogov-bridge → ping 版本匹配就用;连不上 → 释放内嵌 utils.dex → app_process 起 → 重连;版本旧且可杀 → 顶替
core.motion:  注入器就绪(桥 injectInputEvent → /dev/input → input 三级回退)
core.frames:  images 首次使用才 cap.start → 收 fd → mmap;之后帧常驻;无人用 N 秒助手自动停流
```

### 4.5 一次调用
```
motion.Tap(540, 960)                 L3 像素→归一化 → core.motion.Tap → 桥一条命令 → injectInputEvent          几十 µs
images.FindColor(0,0,0,0,"FF0000",.9) L3 → core.frames.Frame()(零拷贝)→ core.images.FindColor(纯 Go)            ms
images.Capture(x1,y1,x2,y2)          L3 切共享帧拷一份 *image.NRGBA 给用户                                         ms
images.FindImage(tpl, .8)            L3 → core.frames 灰度 → match.cpp(OpenCV,进程内 cgo)                         算法时间
ocr.Screen()                         L3 → core.frames RGB → libppocr(进程内)                                       算法时间
uiacc.New().Text("登录").Click()      L3 → core.uiacc.Dump(桥 ui.dump)→ 精确匹配 → performAction → 退点中心        ms
```
壳子层没有任何"通讯":L3→L2 是函数调用;通讯只发生在 L2→L1(socket 命令 + 共享内存帧)。

### 4.6 加一个能力
```
sdk/<pkg> 写真身函数(调 core)+ 文档  →  go run ./tools/stubgen(空壳自动更新)  →  apicheck 通过  →  完
```
只维护一份代码;不再有"三份签名要对齐"。

### 4.7 发版
```
sokernel 没了 → 发版 = 打 agov:内嵌 stub + sdk/core 源(可 garble 预处理)+ libs/<abi> + utils.dex + models;agov update 覆盖用户项目 ./sdk
```

## 5. 通讯(只有 L2↔L1 两条线,L3 无)
| 线 | 载体 | 协议 |
|---|---|---|
| 命令 | Unix 抽象 socket `@autogov-bridge`(现有) | `[4B 长度][UTF-8 文本]` 一问一答;多客户端每连接一线程;新增 ping/cap.start/cap.fd/cap.stop/quit;注入锁、UiAutomation 锁、截屏引用计数 |
| 帧 | SharedMemory fd 经 SCM_RIGHTS 传一次,各自 mmap | `[64B 头 magic/ver/seq/w/h/stride/slot/ts][slot0][slot1]` 双缓冲;读端读前后 seq 相等即完整帧;ver 变化重 mmap;Go 端 x/sys 纯 Go |
细节见 plan-autogo-model.md 第 6 节。

## 6. 闭源模型
| 部件 | 形态 | 用户能看到? |
|---|---|---|
| stub | 源码,在用户项目 | 能(只有签名) |
| sdk / core(Go 真身) | 源码内嵌 agov,build 时落缓存目录;可 garble 预处理 | 想看能看到(与 AutoGo 一样,AutoGo 干脆开源) |
| utils.dex | R8 混淆的 dex | 反编译难 |
| match.cpp/inject.c | 编进二进制的机器码 | 否 |
| libyolo/libppocr/opencv | .so | 否 |
若要求 Go 真身也不出门:`agov build --cloud`(服务端编译,以后做)。

## 7. API 面(v5 起点 = 现有 13 包 148 项 + 对标缺口里"几行能补"的 ~35 项)
- 坐标全像素;`images.Capture/ReadFile/Save/Encode/Clip/Resize/Rotate/Grayscale/Threshold` 图像对象模型;`FindImageAll`;`ocr/yolo` 区域 + 从图片;`uiacc` 补 8 个字符串选择器 + `ClickText`;`motion` KeyDown/Up/PowerDialog/QuickSettings/Camera;`device` getprop 系/SetBattery/命名音量;`files` IsEmptyDir/Create/AppendBytes。
- `Selector.Click` 统一语义:取树精确匹配 → performAction → 退点中心。
- 不做:vdisplay、rhino;APK 壳系(apkctl/console/hud/Alert)等脚本 APK 壳立项后再补。

## 8. 分期
| 期 | 内容 | 验收 | 估时 |
|---|---|---|---|
| P1 帧源 | helper 加 cap.*(虚拟屏+ImageReader+SharedMemory 双缓冲+fd 传递);core.frames 读端;core.capture 优先共享帧 | 帧龄 ≤30ms;FindColor 整屏 ≥30 次/s;agent 缩略图/OCR 同步提速 | 2–3 天 |
| P2 助手共享 | 多客户端、ping 版本握手、connect-or-spawn、延迟退出、三把锁 | agent 在跑时起脚本两边都正常 | 1 天 |
| P3 单运行时 + 剥壳 | sdk/ 真身(把 k_*.go 逻辑变成直调函数体,改像素/图像对象)、stubgen、apicheck、build 两行 replace、删 sokernel/cabi | testdemoSDK 零改动编译运行;无 JSON;一条日志 | 2 天 |
| P4 API 补齐 | 第 7 节 ~35 项 | 对标表 ❌→✅ | 1–2 天 |
| P5 agov CLI | Go 落地 + 内嵌分发 + garble + doctor/NDK 定位 | 一条命令 init→run | 3–5 天 |
| P6 抽 core | agent 能力包搬成 autogov.dev/core,agent 改 import | agent 零行为变化 | 1 天 |
| 之后 | IDE 壳、快速调试(yaegi)、脚本 APK 壳、文档站 | — | — |

## 9. 待拍板
1. Go 真身随 agov 分发 + garble(建议)/ 云编译 / 留 .so 双运行时。
2. L2 第一步直接用 agent 目录(零改 agent),P6 再抽 core。
3. 坐标全像素。
4. 助手改多客户端共享 + 加 cap.*(动 agent 的 Utils.java / utilsbridge.go / capture,云控同受益)。

## 10. 通讯交互流程对照:AutoGo(源码实锤)vs v5(2026-08-30 补)

### 10.1 AutoGo(AutoGo-src/utils/java.go、images.go、motion.go、uiacc.go、ime.go)
```
A0 启动握手(脚本进程 utils.init,自动)
   Go ──DialUnix("@ags.socket")──▶ 失败
   Go ──Shell("pkill -f com.ags.Main")
   Go ──写 <exe目录>/ags.dex、libashmem.so(go:embed 释放)
   Go ──C.system("nohup sh -c 'export LD_LIBRARY_PATH=…; app_process -Djava.class.path=ags.dex / com.ags.Main' &")
   Go ──每 50ms 重连,最多 151 次(7.5s),仍失败 → handleError → os.Exit(1)
   Go ──起读线程:循环读 12B 头(6 位 msgId + 6 位长度)+ body → 按 msgId 投递 channel
   Go ──CallJavaMethod("js", "_utils|" + utils.js)  ──▶ Java Rhino 执行(ServiceManager.getService("display") → IDisplayManager.getDisplayInfo(0))
      ◀── "1080x1920"
   Go ──shmem_init((w+40)*(h+40)*4)(libAutoGo.a/libashmem 映射 ashmem)
A1 协议
   Go→Java 请求-响应:  "<model>|<msgId 6位>|<payload>" + 0x1E(RS)   等待 channel,12s 超时返回 ""(打印 Timeout)
   Go→Java 即发即忘:  "<payload>" + 0x1E                          不等回执
   Java→Go:           [6B msgId][6B 长度][body]
A2 注入(即发即忘,无 ack)
   Click(x,y,f)   → Send("d|x|y|f")、Send("u|x|y|f")
   Swipe/Swipe2   → Send("s1|x1|y1|x2|y2|dur") / Send("s2|…")(贝塞尔)
   KeyAction      → Send("k|code")
   PowerDialog / QuickSettings → C.system("input keyevent --longpress KEYCODE_POWER") / C.system("cmd statusbar expand-settings")
A3 控件树(请求-响应,全 JS)
   uiacc.init     → Shell("am broadcast -a com.autogo --es message refreshNode") + Shell("pkill -f assistdir") + Eval("_node", uiacc.js)
                    Java Rhino:new UiAutomation(looper, new UiAutomationConnection()).connect();挂 TYPE_WINDOW_CONTENT_CHANGED 监听刷新 rootNode
   FindOnce       → Eval("_node", "find(idx,'text@@登录&&clickable@@true&&')")  ◀── 命中下标/属性串(JS 侧 nodeCache 持节点)
   UiObject.Click → Eval("_node", "nodeCache[i].performAction(AccessibilityNodeInfo.ACTION_CLICK);") ◀── "true"
A4 帧(共享内存,无逐帧 IPC)
   images.init    → Send("screenShotInit")  → Java 持续抓屏写 ashmem([4B w][4B h][RGBA])
   goroutine      → 每 10ms shmem_read(先问长度再拷贝)→ capimg 只换 Pix 指针;Pixel/FindColor 读内存;CaptureScreen 拷子图
A5 剪贴板 / 输入
   GetClipText    → Eval("_ime", "getClipboardText()");SetClipText → Eval("_ime", "setClipboardText('…')")
   InputText      → ASCII:Shell("input text …");非 ASCII:剪贴板 + Shell("am broadcast -a com.autogo --es message keyaction --es data 279")(粘贴键经 APK)
A6 Shell         → cgo C.shell()(libAutoGo.a)
A7 APK 模式      → APK ControlServer:8989 ↔ Go 二进制(RUN_JS/TOAST/ALERT/暂停停止;冷启动 http 传参)
```

### 10.2 v5(现有 @autogov-bridge 协议 + 新增 cap.*/ping)
```
B0 启动握手(core.bridge,首次调用任何能力时自动)
   Go ──DialUnix("@autogov-bridge")──▶ 成功 → "ping" ◀── "ok <dexVer> <pid> <uid> <clients>"
        版本一致 → 直接用(agent 起的、root 起的都行)
        版本旧 && 可杀(同 uid/root)→ pkill + 走下面 spawn;不可杀 → 带警告用
   Go ──失败:清理已知残留(白名单)→ 写 /data/local/tmp/utils.dex(内嵌)→ sh -c "app_process -Djava.class.path=utils.dex / com.autogov.utils.Utils"
   Go ──每 50ms 重连,最多 100 次(5s);仍失败 → 不退出,降级(注入走 /dev/input→input;控件树走 uiautomator dump;帧走 screencap)
   Go ──motion.Init:探 /dev/input 注入器(备用)
   帧流不在启动时起,images 首次使用才起(B4)
B1 协议
   双向同一格式:[4B 大端长度][UTF-8 body];一连接内严格一问一答,无 msgId
   请求 = "cmd arg1 arg2 …"(字串参数 base64);回执 = "ok …" / "err <原因>";允许二进制回执(如 cap.grab)
   多客户端:助手每连接一线程;脚本内并发 goroutine 共用一连接时由 Go 侧互斥串行(需要并行可开多连接)
B2 注入(短 ack,几十 µs)
   motion.Tap(px)   → L3 像素→归一化 → core.motion.Tap → "t x y" ◀── "ok"
   TouchDown/Move/Up → "d x y f" / "m x y f" / "u x y f";Swipe → "s x1 y1 x2 y2 dur";Key → "k code";KeyDown/Up → "kd/ku code"
   回退:桥不可用 → inject.c 写 /dev/input → `input` 命令
   助手内注入锁:同一客户端 d→u 期间独占,防两方手势交错
B3 控件树(请求-响应,JSON 直传)
   Dump           → "ui.dump" ◀── "ok <JSON 节点数组>"(长度帧,无 base64,32MB 上限)→ Go 侧 Selector 精确匹配
   Click          → 命中节点 → "ui.click id <b64>"(performAction,自动上溯可点祖先)◀── "ok";退点中心 Tap
   SetText/Scroll/LongClick/Collapse/Expand/Copy/Cut/Paste/SetSelection → 对应 ui.* 命令
   回退:桥不可用 → uiautomator dump XML + 点中心
   助手内 UiAutomation 锁:dump / performAction 串行
B4 帧(共享内存,零拷贝,纯 Go)
   images 首次使用 → "cap.start w h fps" ◀── "ok"(助手:SurfaceControl 虚拟屏 + ImageReader → 每帧写 SharedMemory 双缓冲;引用计数+1)
                  → "cap.fd" ◀── "ok <size> <ver>" + SCM_RIGHTS 带 fd  → Go ReadMsgUnix → ParseUnixRights → unix.Mmap
   之后每次取帧    → 读头 seq₁ → 取 slot seq₁%2 → 读 seq₂ 相等即完整帧(无 IPC);Frame() 零拷贝 / Snapshot() 拷 *image.NRGBA
   ver 变化(旋转/分辨率)→ 重发 "cap.fd" 重 mmap
   客户端断开或 "cap.stop" → 引用计数-1;归零 N 秒助手停流
   回退:虚拟屏失败 → 助手改 UiAutomation.takeScreenshot 轮询写同一块共享内存;再失败 → Go exec screencap(现状)
B5 剪贴板 / 输入
   ime.GetClipText → "dev.clipget" ◀── "ok <b64>";SetClipText → "dev.clipset <b64>"
   ime.InputText   → "ui.input <b64>"(UiAutomation ACTION_SET_TEXT 写焦点框,中文可用)◀── "ok";回退 ADBKeyboard 广播 / input text
   PasteText       → clipset + "ui.paste"
B6 Shell         → Go os/exec sh -c(无 C)
B7 PC 控制       → adb stdio + /data/local/tmp/<name>/pid;日志同落 /sdcard/logs/<name>.log
B8 云控          → server ↔ agent WS 不变;agent 与脚本连同一个助手
```

### 10.3 差异一句话表
| 项 | AutoGo | v5 |
|---|---|---|
| 帧分隔 | 文本 + 0x1E,回包 12B 定长头 | 双向 4B 长度前缀帧 |
| msgId | 有(混用即发即忘与请求-响应) | 无(一连接一问一答;注入回短 ack) |
| 助手侧逻辑 | Rhino 执行下发的 JS(灵活,可热改) | Java 固定命令表(快、可控、R8 混淆) |
| 控件节点 | JS 侧 nodeCache 持节点,Go 只拿下标 | 整棵树 JSON 回 Go 匹配,动作按 id/text/desc 回找 performAction |
| 帧传输 | ashmem(C 库映射),Go 每 10ms 拷一份 | SharedMemory fd + mmap 零拷贝,读头即知新帧,纯 Go |
| 助手实例 | 每脚本一个,启动 pkill 旧的 | 设备级共享单例,多客户端,connect-or-spawn,版本握手 |
| 失败策略 | 握手失败 os.Exit(1) | 三级回退不退出 |
| Shell | C shell()(.a) | Go exec |
| 云控共存 | 靠 pkill 硬抢 | 共用助手,锁串行 |

## 11. AutoGo 开/闭源边界 + 对我们分发的影响(2026-08-30 补:用户提"他没公开源码,我们只拿到部分逻辑")
**AutoGo 公开的只是胶水;实体逻辑闭源。** 我们 grep 的 AutoGo-src 是它的 Go 层,而 Go 层是【委托层】:
- 开(GitHub AutoGo-src):各能力 .go(motion→utils.Send(socket) / uiacc→rhino.Eval(JS) / images→shmem 读 + OpenCV cgo)、内嵌 utils.js/uiacc.js。
- **闭(不在仓库)**:`ags.dex`(com.ags.Main:LocalServerSocket 服务端、injectInputEvent 实现、UiAutomation 连接、截屏写 ashmem)、`libAutoGo.a`(C:shell/shmem/socket)、`libgoeval.so`(解释器)、ncnn/opencv/.so。
- 所以"点击走 unix socket"这个结论仍成立——它锚定在**开源的 Go 客户端**(java.go 的 DialUnix @ags.socket),传输由客户端决定;但 dex 服务端【怎么注入】的实体在闭源 dex 里,我们看不到,只能从行为反推。

**对我们的关键差别:我们不缺这些实体——我们自己写了全套源码**(不是只看 AutoGo):
- agent/utils/Utils.java(47KB:injectInputEvent + UiAutomation + LocalServerSocket + 剪贴板)、VideoEncoder.java(30KB:虚拟屏+MediaCodec)、inject.c、match.cpp(OpenCV 模板匹配)、libyolo/libppocr 构建。→ AutoGo 闭源的那几块,我们有自己的等价实现且是源码在手。

**但反过来的隐患(v5 要正视):我们的"实体逻辑"有一部分在 Go 里,AutoGo 全在闭源 dex/C。**
我们 Go 里的真算法(非胶水):images/color.go(找色/多点找色 303 行)、uiacc/uiacc.go(选择器匹配 418 行)、motion/curve(拟人曲线)、capture(采集编排)。
- AutoGo 暴露 Go = 只漏胶水(值几乎为零);**我们 v5 若 build 时下发 Go 源 = 会连这些算法一起漏**(比 AutoGo 漏得多)。
- 三条应对(= 待拍板①的细化):
  a. **garble 混淆**下发(最省;算法在,但混淆);
  b. **云编译**(源码只在我们服务器,用户传脚本取二进制,`agov build --cloud`);
  c. **把值钱的 Go 算法下沉到 native/dex**,让 Go 退成纯胶水(最像 AutoGo,最费力):找色/找图核心本就有 match.cpp,可把 color.go 的热点也移进 C;选择器匹配可留 Go(值不高)。
- 建议:P 阶段先 a(garble),对"必须硬闭"的客户给 b(云编译);c 只对个别高价值算子按需做。价值地图(哪些算法值得保护)另立清单再定。

## 12. agov CLI + IDE 插件路线(2026-08-30 记录,暂不实现)
**次序不可反:插件是零逻辑壳,先有 agov CLI(编译引擎),插件只在按钮上调它(对标 AutoGo 插件→ag)。**
- 第1步 `agov` CLI(Go,把 tools/agov-build.ps1 搬进去):init / build[-t abi][-g] / run[-s dev] / stop / deploy / push / devices / doctor(go+NDK+adb 自检)/ version / update;go:embed 内嵌【stub 源 + 真身 sdk 源 + libagovkit + utils.dex + 模型 + 第三方 .so】,首次释放到缓存;NDK 自动定位/下载。CLI 能命令行验证。
- 第2步 `agov-jetbrains`(Kotlin 零逻辑):gradle-intellij-plugin + 依赖 Go 插件;动作=初始化/运行F7/停止F8/检查更新/设置(adb/设备/ABI/garble)→ 拼 `agov <verb>` ProcessBuilder 执行 → 输出进 "Agov Console" ToolWindow;per-project ConfigService;插件内嵌 agov 可执行,启动释放(照 AutoGo 内嵌 ag)。
- 第3步 VS Code 扩展,同样调 agov。
- 用户编译体验最终=GoLand 里 F7 一键真机;桌面对 stub 空壳补全/编译不需 NDK,真机编译走 agov(带 NDK+真身+libagovkit)。
