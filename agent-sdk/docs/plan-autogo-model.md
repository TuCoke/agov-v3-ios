# 照 AutoGo 内核重做的落地方案(2026-08-30,待拍板)

## 0. 目标形态(一张图)
```
用户 main.go ──┐
sdk 真身(Go,直调)│  单 Go 运行时,NDK 编成一个二进制(agov build 换身:空壳 → 真身)
  motion/uiacc/images/ocr/yolo/device/app/… = 现有 agent 能力包(零改或抽成 sdk-impl)
  cgo:inject.c · match.cpp(OpenCV)· -lyolo -lppocr(和 agent 完全一样的链接参数)
        │ 命令:@autogov-bridge(已有)      │ 帧:共享内存 mmap(新)
        ▼                                  ▼
Java 助手 utils.dex(共享单例,新:多客户端)  ── 注入 / UiAutomation / 剪贴板 / 持续截屏写共享内存 / Toast…
        ▲
云控 agent(同一台机上时也连这同一个助手;谁先起谁 spawn,大家共用)
```
和 AutoGo 逐项对齐:单运行时 ✅ · 脚本连/起 Java 助手 ✅ · 命令走 socket ✅ · 帧走共享内存 ✅ · 重活进程内 cgo ✅。
比 AutoGo 多一点:Java 助手**多客户端共享**(解决同机云控 agent 抢 UiAutomation 槽位——AutoGo 也有这毛病,只是靠 pkill 硬抢)。

## 1. 要拍板的 4 件事
| # | 问题 | 选项 | 建议 |
|---|---|---|---|
| ① | Go 真身可见性 | a. 照 AutoGo:真身源码随 agov 分发,构建时落临时目录,`-g` garble 混淆(AutoGo 干脆开源)b. 云编译(源码只在我们服务器)c. 维持 c-shared 双运行时(现状) | **a**;值钱的下沉到 utils.dex(R8 混淆)/ inject.c / match.cpp / libyolo / libppocr;b 留作以后"企业版"开关 |
| ② | 能力包归属 | a. 脚本直接 import `autogov1/agent/<pkg>`(replace 指 agent 目录,agent 零改)b. 抽中立模块 `sdk-impl`,agent 与脚本都 import | **先 a 起步**(今天就能编),稳定后再做 b(纯搬目录+改 import 路径,机械活) |
| ③ | 坐标口径 | motion 归一化(现状)/ 全像素(AutoGo) | **全像素**;归一化只留给云控协议(agent 命令层自己转) |
| ④ | Java 助手生命周期 | a. 单客户端随 agent 生死(现状)b. 多客户端共享,最后一个客户端断开后延迟 N 秒退出 | **b**;附版本握手(dex 版本旧了由新客户端顶替) |

## 2. 分期(每期独立可验,收益从大到小)

### P1 帧源:持续截屏 → 共享内存(收益最大,单独就把 100 倍差距抹掉)
**Java(utils/Utils.java + VideoEncoder.java 复用)**
- 新命令 `cap.start <w> <h> <fps>`:用 VideoEncoder 现成的 `createDisplay("autogov-screen")` 建虚拟屏,消费面从 MediaCodec 的 inputSurface 换成 **ImageReader(RGBA_8888, maxImages=3)** 的 Surface(两条流可并存:投屏一条、取帧一条,各自虚拟屏)。
- `onImageAvailable`:取 Image → 按行拷进 **`android.os.SharedMemory`(API 27+;更老用 MemoryFile 反射拿 fd)**;**双缓冲**:两个 slot 交替写,头部 `{magic, seq, w, h, stride, slot, tsNs}`,写完再更新 seq(读端读前读后各读一次 seq 相等才算一帧完整)。
- `cap.fd`:把共享内存 fd 用 `LocalSocket.setFileDescriptorsForSend` 随回执发给客户端(SCM_RIGHTS)。
- `cap.stop` / 没有订阅者 N 秒自动停(省电)。
- 回退链:虚拟屏建不起来(个别 ROM/A15+ 反射被禁)→ `UiAutomation.takeScreenshot` 轮询(慢一档,~50ms)→ Go 侧 exec screencap(现状)。

**Go(agent/capture 新文件 shared.go,纯 Go)**
- `capture.Shared`:发 `cap.start`,`conn.(*net.UnixConn).ReadMsgUnix` 收 fd → `unix.Mmap`;`Frame() (rgba []byte, w, h, stride, seq)` 零拷贝返回当前 slot;`WaitNext(seq)`。
- `ScreencapRGB/Gray()` 改成:共享帧可用就切一份(或直接给切片)→ 不可用才 exec screencap。**agent 自身(缩略图/OCR/找图)也随之提速,云控白拿收益。**
- 验收(MI 5X):帧龄 ≤ 30ms;`FindColor` 整屏循环 ≥ 30 次/秒;`Pixel` µs 级;CPU 占用可接受;同一帧上多次找色一致。

### P2 Java 助手共享化(解决同机抢槽位,顺手让脚本与 agent 共存)
- Utils.java:`accept()` 循环起线程,每客户端一个读写循环;UiAutomation/注入器/截屏是进程级单例,客户端间串行化;最后一个客户端 EOF 后 3s 无人再连才 `System.exit`。
- Go utilsbridge.go:`utilsStart` 改成 **先 Dial → 能连且 `ping` 回版本号匹配 → 直接用;连不上才 pkill+spawn**(AutoGo 同款 connect-or-spawn,但不盲杀)。
- root 起的助手 shell 也能连(抽象 socket 无文件权限;SELinux 允许则通),不再需要 su 杀。
- 验收:agent 在跑的同时起脚本,两边控件树/点击都正常;脚本退出 agent 不受影响。

### P3 SDK 真身改单运行时(去掉 .so + JSON)
- `binding/<pkg>` 从 `cabi.Call(...)` 改为**直接 import agent 包调用**——把 `sokernel/k_*.go` 里每个 handler 的映射逻辑搬进对应绑定函数体(逻辑已写好,只是换个位置);删 sokernel、cabi、libagov.so。
- `agov build`:临时目录 go.mod 加两行 `replace autogov.dev/sdk => <binding>` + `replace autogov1/agent => <agent>`,CGO 参数与 run.bat 完全一致(-I OpenCV -lopencv_java4 -lyolo -lppocr -llog);产物单二进制 ~8–10MB(含 OpenCV 绑定与两个 Go 包的模型加载代码)。
- `sdk/`(用户空壳)不变;gen 继续保证签名一致(生成物从"cabi 调用"变"直调包装",gen 只需换模板)。
- `-g`:接 garble。
- 验收:testdemoSDK 同一份 main.go 零改动编译运行;二进制里无 JSON 分发;日志只剩一条流。

### P4 API 修正(三条路都要,可与 P3 同做)
- 坐标全像素(motion.Tap(x,y int));`images.Capture(x1,y1,x2,y2) *image.NRGBA` 直接切共享帧;图像对象模型 13 个函数(纯 Go,壳子 shared 文件);`FindImageAll`;ocr/yolo 区域 + 从图片;uiacc 8 个字符串选择器 + ClickText;motion KeyDown/Up/PowerDialog/QuickSettings;device getprop 系;files 3 个。(清单见 autogo-gap.md 第一节"几行能补"的 ~35 个)
- `Selector.Click` 统一语义:一律取树精确匹配 → 命中节点 performAction(按 id/text/desc)→ 退点中心;不再按条件数分叉。

### P5 工具链(开发者体验)
- `agov` CLI 落 Go:init(释放空壳 + resources 布局)/ build(-t abi,-g)/ deploy / run(跟日志,落 /sdcard/logs)/ stop / push / devices / connect / doctor / version / update;内嵌:空壳源、真身源(garble 后或明文)、libs、utils.dex、模型。
- 之后:JetBrains/VS Code 壳(F7/F8 调 agov)、节点助手、快速调试(yaegi,P6)、文档站(go doc 生成)。

## 3. 工作量与顺序
| 期 | 估时 | 依赖 |
|---|---|---|
| P1 帧源 | 2–3 天(Java 1.5 + Go 0.5 + 真机调 1) | 无;**先做** |
| P2 助手共享 | 1 天 | 无 |
| P3 单运行时 | 1–2 天(逻辑现成,主要是搬 + 构建脚本) | 拍板① |
| P4 API 修正 | 1–2 天 | P3(直调后很多都是几行) |
| P5 CLI | 3–5 天 | P3 |

## 4. 风险与对策
- **虚拟屏在 A15+/个别 ROM 反射失败** → 回退 UiAutomation.takeScreenshot 轮询(慢但通)→ 再回退 screencap。
- **共享内存 fd 传递**:LocalSocket 的 SCM_RIGHTS 是公开 API;Go 侧 `ReadMsgUnix` + `unix.ParseUnixRights` 标准做法;SharedMemory API 27+,A8.0 以下用 MemoryFile 反射 `getFileDescriptor`(MI 5X 是 8.1 直接用 SharedMemory)。
- **FLAG_SECURE 窗口**虚拟屏是黑的(screencap 同样),行为不变。
- **多客户端串行化**:注入/UiAutomation 加锁即可;截屏共享一份,不需要串行。
- **Go 真身可见**:接受(AutoGo 同款),garble 兜底;若客户要求"源码不出门",开 `agov build --cloud`。
- **agent 零改动原则**:P1/P2 必须改 agent 的 Utils.java 与 utilsbridge.go/capture ——这是"给 agent 加能力"而非改业务,且云控自己也受益;需要你点头。

## 5. 现有资产去向
| 现有 | 去向 |
|---|---|
| sdk/(纯 Go 空壳 13 包) | 保留;坐标改像素、加图像对象模型 |
| binding/(cabi + 生成物) | 生成物改直调模板;cabi 删除 |
| sokernel/(k_*.go 148 个映射) | 逻辑搬进 binding 直调体后删除;libagov.so 不再需要 |
| tools/gen | 保留,换生成模板 + 继续核对覆盖率 |
| tools/agov-build.ps1 | 加第二个 replace 与 CGO 参数;之后被 Go CLI 取代 |
| Utils.java / VideoEncoder.java | 加 cap.* 命令、多客户端、版本握手 |
| agent/capture | 加 shared.go,ScreencapRGB/Gray 优先共享帧 |

## 6. 通讯设计(2026-08-30 补)
设备上四条线,各走各的,互不混用:

| 线 | 双方 | 载体 | 内容 | 频率/量级 |
|---|---|---|---|---|
| ① 命令线 | 脚本(及 agent)↔ Java 助手 | Unix 抽象 socket `@autogov-bridge`(现有) | 文本命令一问一答,`[4B 大端长度][UTF-8 body]` 帧,参数 base64;回执 `ok …` / `err …` | 每命令 1 往返,~50–100µs |
| ② 帧线 | Java 助手 → 各订阅者 | `SharedMemory`(ashmem)fd 经 ① 用 SCM_RIGHTS 发一次,之后各自 mmap | RGBA 双缓冲 + 头 {magic,ver,seq,w,h,stride,slot,ts} | 写端 15–30fps;读端读头 8 字节即知有无新帧,零拷贝 |
| ③ 控制线 | PC agov ↔ 脚本 | adb shell stdio + pid 文件 `/data/local/tmp/<name>/pid`;日志同时落 `/sdcard/logs/<name>.log` | run 跟日志 / stop 杀 pid | 开发期 |
| ④ 云控线 | server ↔ agent(现有 WS) | 不变;脚本不接云,只与 agent 共用助手 | — | — |

**① 命令线细节**
- 现协议不改(4B 长度帧 + 文本),多客户端后每连接一线程,连接内仍一问一答,**不需要 msgId**(AutoGo 要 msgId 是因为它混用了即发即忘 Send 与请求-响应;我们注入命令直接回一个短 ack,同样几十 µs)。
- 新增命令:`ping` → `ok <dexVer> <pid> <uid> <clients>`;`cap.start w h fps` / `cap.fd`(回执随 SCM_RIGHTS 带 fd)/ `cap.stop`;`quit`。
- 助手内三把锁:注入锁(TouchDown→Up 期间由同一客户端持有,防两方手势交错)、UiAutomation 锁(dump/performAction 串行)、截屏引用计数(首个 cap.start 起流,计数归零 N 秒停)。
- 现有 `cap.grab`(整帧 8MB 走 socket 拷一次、每次真截一张)保留做回退,新路径是 ②。
- 版本握手:客户端内嵌 dex 版本 ≠ ping 回的版本 → 同 uid 或 root 时 pkill+重起;否则带警告继续用(功能子集)。
- 生命周期:最后一个客户端 EOF 后 3s 无新连接 → `System.exit`;任何客户端 `quit` 可强制。

**② 帧线细节**
- 布局:`[64B 头][slot0 w*h*4][slot1 w*h*4]`;写端:写 slot (seq+1)%2 → 写完 `ts` → 最后原子写 `seq`;读端:读 seq1 → 读 slot seq1%2 → 再读 seq2,相等即完整帧,否则重来。
- 分辨率/旋转变化:写端重建共享内存并在头里升 `ver`,读端见 ver 变化重新 `cap.fd` + mmap。
- 读端 API:`Frame()`(零拷贝切片,仅在持有期间有效)、`Snapshot()`(拷一份 *image.NRGBA 给用户)、`WaitNext(seq, timeout)`(2ms 轮询 seq)。
- 兼容:API<27 无 SharedMemory → `MemoryFile` 反射拿 fd;fd 传递用 `LocalSocket.setFileDescriptorsForSend`(公开 API);Go 端 `UnixConn.ReadMsgUnix` + `unix.ParseUnixRights` + `unix.Mmap`(x/sys,已在依赖,纯 Go)。
- 回退链:虚拟屏失败 → 助手用 `UiAutomation.takeScreenshot` 轮询写同一块共享内存(协议不变,只是慢)→ 再不行 Go 侧 exec screencap(现状)。

**③ 控制线细节**:脚本启动写 pid 文件;`agov run` = 起进程 + tail stdout;`agov stop` = 读 pid → kill;SDK 内 log 钩子同时写 /sdcard/logs/<name>.log(对齐 AutoGo APK 模式)。将来 APK 壳/远程调试再加一条 `@autogov-script-<name>` 控制 socket(暂停/恢复/停止事件,对标 apkctl.RegEvent),现在不做。

**安全**:抽象 socket 无文件权限,同机任意 uid 可连(SELinux 允许时);设备本地、仅 shell/root 环境,暂不加 token;要加时在 ping 后做一次握手即可。

## 7. 用户壳子(agent-sdk)这一层的方案与流程(2026-08-30 补,回答"壳子逻辑/通讯")
**结构(三层两目录,少一层)**
    sdk/       用户空壳:纯 Go,签名+类型+文档,远端函数体零值;//agov:shared 文件为纯 Go 真实现   ← 用户拿到
    binding/   真身绑定:同 module 路径同签名,函数体【直接 import autogov1/agent/<pkg> 调用】(把 sokernel/k_*.go 的映射逻辑搬进来) ← 我们拿着,agov build 时才出现
    (删除)     sokernel / cabi / libagov.so —— 不再有第二个运行时和 JSON 边界
**壳子 ↔ 真身的"通讯" = 没有通讯**:同一进程同一运行时,普通 Go 函数调用;富类型(*image.NRGBA、[]Node)直接传指针。真身 ↔ 设备才有通讯(桥 socket + 共享帧,见第 6 节),那是 agent 能力包内部的事,壳子层不感知。
**一致性**:gen 退化为 apicheck —— 解析 sdk 与 binding 两边导出签名逐一比对(名/参数/返回),shared 文件按字节比对,差一处退出码 1;加能力从"三步"变"两步"(sdk 加签名 → binding 写函数体)。
**真身分发**:binding + agent 能力包源码打成 zip 内嵌在 agov 里,build 时释放到用户机缓存目录(%LOCALAPPDATA%\agov\sdk-<ver>\),临时项目的 go.mod 用两行 replace 指过去;可 -g garble;用户项目目录永远只有空壳。
**流程**:init(释放空壳+resources 布局)→ 桌面 go build(空壳,只为编译过/补全)→ agov build(临时目录换身两行 replace + NDK + CGO 参数同 run.bat)→ agov deploy/run(推二进制+libs+resources+utils.dex,LD_LIBRARY_PATH 起)→ 运行期首次调用触发 sdk 内部 init(连/起 Java 助手、注入器、按需起帧流)。
