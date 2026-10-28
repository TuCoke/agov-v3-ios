---
name: closed-sdk-stub-model
description: 我们自研的空壳SDK分发模型(空壳公开包+闭源真身同import路径+go-mod-replace重编,纯Go PoC已验证)。⚠️AutoGo本身【不用空壳】——公开仓是完整真cgo+闭源libAutoGo(2026-07-23二次git clone公开仓与AutoGo-src逐字一致复核)
metadata:
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-23T12:00:54.632Z
---

**决定(用户 2026-07-23):后期要"把能力给别人用/开发者写自己的自动化逻辑"时,走这套「空壳 + 闭源真身 + 独占构建」模型。现在只记录,不拆分。**

**⚠️ 重大更正(2026-07-23,git clone GitHub 真源码后)**:早先"纯空壳+构建时 replace"的判断**错了**——那是基于本地 `android-agent/AutoGo` 那份**被掏空的 mock 副本**。**GitHub 上游 `github.com/Dasongzi1366/AutoGo` 是能跑的真 Go 代码**:
- `utils/utils.go` 顶部有 `#cgo LDFLAGS -lAutoGo` + `char* shell(...)`——**真实分发模型 = 真 Go SDK + cgo 静态链接闭源 `libs/<abi>/libAutoGo.a`**(闭源静态库,含 shell/shmem/OpenCV 等原语)。
- device/motion/ime 等**函数体是真的**(shell 解析 / net / `rhino.Eval` JS 桥 / `utils.Send` socket)。
- 详见 [[autogo-architecture]](docs/autogo-architecture.md,源码实证全解)。
- **所以 Go 做"公开API+闭源核心"的正解 = cgo 包装 + 预编译 `.a`**(不是发 .so、也不是 replace 把戏)。下面旧记录(基于 mock 的"空壳+replace")保留作历史,但以本更正为准。

---
（以下为早先基于本地 mock 副本的记录,已被上方更正,仅存档）
- `android-agent/AutoGo/`(本地 mock 副本)的能力包 **device/motion/uiacc/app… 全是纯空壳**——函数体空 / 返回零值(`device.GetDisplayInfo` 直接 `return 0,0,0,0`;`motion.TouchDown` 空;`core` 打印假"✓成功")。**没有 cgo、没有 linkname、没有解释器**在这些能力包里(cgo 只在第三方 imgui 绑定)。
- **空壳唯一作用 = 让用户写代码不报 undefined、能 IDE 补全、能 `go build` 过**;零真实行为、零 IP。
- 真身怎么接上:开发者自建工程(如 `android-agent/`,`module app` + 自己的 main.go 调 `AutoGo/device`)用 **`go mod replace github.com/Dasongzi1366/AutoGo => ./AutoGo`** 内置空壳本地开发;**真正上真机由 AutoGo 用同 import 路径、换成闭源真身重编**(其 go.mod 注释原话:"AutoGo SDK 随工程内置(含 core 桩),真实实现由 com.auto.go 运行时提供")。

**我们的落地方案**(= 抄这套):
- `sdk-public` = 空壳包(agent/device、motion、uiacc… 的空实现,签名+注释齐),可公开 / go get。
- `sdk-private` = 现在的 `agent/device`、`agent/motion`… **真实现,闭源只在我们仓库/构建机**。
- **同 import 路径 + 同签名**;构建时 `go mod replace 空壳 => 真身` 重编;用户 main.go **零改动**。
- **闸门/护城河 = 我们独占真身 + 独占那步重编**:别人能编译(空壳)但**编不出能真跑的** → 必须过我们(授权/收费点)。
- **不碰 Go 闭源库死结**(1.12 后无 binary-only package):我们从不发真身,只发空壳,所以死结不成立。

**PoC 已验证**(本会话,纯 Go,`scratchpad/sdk-demo/`:sdk-public/sdk-private/userscript 三工程):同一份 main.go,`replace=>空壳` → `ScreenSize()=0x0`、`Tap` 静默;`replace=>真身` → `1080x1920`、`Tap` 注入真像素 (540,960)。链成立。

**Why**:这是最干净的闭源模型——公开 API 零泄漏,全部价值留在私有真身 + 独占构建;正好卡住授权闸门,又绕开 Go 无法发闭源库的死结。和 MCP 边界互补(MCP=远程调能力已闭源;这套=开发者写设备端 Go 逻辑我们编译)。
**How to apply**:要对外开发者轨时,把 `agent/` 拆成「空壳公开包 + 真身私有包(同路径)」+ 建构建入口(`go mod replace`+`go build`,注意仍需 NDK/cgo/OpenCV 交叉编译工具链,门槛见 [[user-programmability]])。现在别拆,agent 保持一整块。

关系:解决了 [[user-programmability]] 的"Go SDK 开发者轨"分发机制;[[framework-business-separation]](MCP=另一轨,冻结能力边界);[[architecture-scope]]、[[autogo-reference]]、[[prefer-mature-solutions]]。

## 2026-08-26 续:可编译骨架落成 + 四轨暴露模型

**落成真能 `go build` 的最小骨架**(scratchpad/autoagent/,11 文件):`Device` 句柄 + **6 域 25 方法**(输入 Tap/Swipe/Key/Text/Screencap · 视觉 FindImage/WaitImage/OCR/Yolo · 控件 Find/Click/Exists/Scroll+ByText/ByID/ByDesc · App Launch/Stop/Clear/Current · 系统 Brightness/Vibrate/Clipboard/SetClipboard/OpenURL · 流程 RunFlow)+ `native/` 唯一 cgo 咽喉。
- **本次用 build-tag 变体**:`//go:build !aa_real` 空壳(纯 Go,本机秒过)/ `//go:build aa_real` cgo→`libautoagent.so`。和早先 sdk-demo 的 **go-mod-replace 变体等价**——replace 换整个 module、build-tag 换包内文件,**二选一**;两个 PoC 都验证过。
- **实测三验**:`go build ./...`(空壳)过 · `go run ./example`("用户代码"对着空壳)过 · `go doc . Device` 打出整张 25 方法清单 = **用户发现面**(解决"用户不知道调什么")。**stub 与 real 签名一字不差 → 用户代码两边零改动**(冻结边界的本质)。native_real.go 默认被 tag 排除,本机无 NDK/.so 不受影响。

**四轨暴露模型**(评审 artifact:https://claude.ai/code/artifact/971b3b96-a660-45b8-bf81-fa0af4f3f9e9):一个闭源底座 → 冻结 API 边界 → 按"开发者是谁"分四轨——① **MCP 工具**(可行性极高/基本已有)② **客户端 SDK**(高/主力,纯 Go/Py/HTTP **无 cgo**,套现有 WS 协议)③ **Flow 可视化**(高/部分已有)④ **.so+Go 空壳**(可行/NDK 窄门,即本模型)。护城河纪律 = **schema 公开、实现闭源、token 能力域鉴权**。落地节奏 P0 MCP→P1 客户端SDK(主力)→P2 Flow→P3 .so 轨(按客户)。
- **.so 轨定位**:窄门(NDK/cgo),给**底层开发者**;大众走 ①②③。lamda 也印证——它把 Python 客户端开源、引擎闭源,价值/用户都在"客户端 SDK + MCP"层(见 [[lamda-teardown]])。
- **待拍板(未决)**:开给谁(内部/合作方/公开)· 开到哪层 · .so 轨现在做吗。定了才从探讨稿变排期。
关系补:[[mcp-partner-extension]](第三方扩展四层)、[[lamda-teardown]](最全开源对标)。

## 2026-08-30 续:读 autogo.cc + autogo-mcp 后的可行性再评(探讨,未拍板)
- **AutoGo 的"对外"= 开发者 SDK 产品(JetBrains 插件 + ag 编译器 + 端上解释器 + APK 外壳),受众是脚本作者,卖给艾琳云控的终端用户**;那是多年工具链,不是我们的赛道,**别抄插件/编译器链**。
- **我们的"对外"现成品 = `/mcp`**:79 工具、`?tools=` 分组、perm 三档 default-deny、Bearer token 多租户 —— 比 autogo-mcp 那 8 个 dev 工具的设备能力面强一个量级。差的只是产品化壳:partner 预设 + 独立 API token 发放/作用域 + 并发/限流 + schema 文档页 + 版本号。
- 开发者轨若开:**优先 yaegi 解释器轨**(见 [[user-programmability]] 8-30 更正),.so+空壳轨降级为"按客户才做"。
- 建议节奏:P0 MCP 产品化(周级)→ P1 薄客户端 SDK(TS/Py,从 tools/list schema 生成,无 cgo)→ P2 解释器轨(看有没有开发者需求)。待拍板仍是三问:开给谁 / 收不收费 / 开发者轨做不做。
- **2026-08-30 骨架落地**:`E:\Code\autogov1\agent-sdk\`(99 文件/43 目录,全占位无实现):`sdk/`(①空壳 10 包 stub/real 双文件 + internal/gen + examples + docs)、`agov/`(④CLI 内核=server /mcp?tools=dev 的 MCP 客户端,cmd 12 动词对齐 AutoGo 插件菜单;`agov/template/`=⑤用户项目 go:embed)、`agov-vscode/` `agov-jetbrains/`(零逻辑壳)、`integration/agent|server/`(②③ 要移进真实目录的新文件 + *.diff.md 增补点)。根 README.md = 方案总览(数据流/分期/风险/4 个待拍板)。生成脚本 scratchpad/mk-agent-sdk.sh 可重跑。
- **2026-08-30 分发定案(用户拍板"内核放进插件、初始化时释放")**:agov 内核几 MB 直接打进 JetBrains 插件 / VS Code 扩展,启动时按平台释放到 C:\Users\Public / /Users/Shared 并比版本覆盖(照 AutoGo 释放 ag 的路子,但它 242MB 只能下载、我们内嵌零下载);**SDK 空壳 go:embed 在 agov 里,`agov init` 释放为项目 ./sdk + go.mod `replace => ./sdk`**(照 AutoGo SDK 副本做法)→ 不发公网模块、module 路径无需托管、`agov update` 覆盖即更新;原待拍板①"module 路径"因此降级。骨架已同步(agov-jetbrains/resources/bin/<platform>、src/Bootstrap.kt、agov/internal/sdkstub、template/go.mod.tmpl 带 replace)。

## 2026-08-30 晚 · 方向纠正(用户三次纠正后定):**能力库 + NDK 编译,照 AutoGo**
- 用户原话:"我们只是封装了操作安卓手机这些,其他的用户自己写脚本控制;需要 NDK,然后写入 so"。→ **产品 = 操作手机的 Go 能力库(sdk/12 包)+ 闭源原生层 libagov.so + 空壳副本 + `agov` CLI(照 `ag` 命令面)+ IDE 壳**;用户 import、业务随便写、NDK 编独立二进制推手机跑。**agent 只是这套能力库的第一个用户(云控),不是运行时前提**。
- **作废**两条我提的方向:①"脚本当 agent 的 IPC 客户端"(用户不要);②"yaegi 解释器为主"(降为 P2 的 F6 快速调试,可选)。
- **技术事实(必须记住)**:AutoGo 的闭源 libAutoGo.a 是 **C**,Go 层在 GitHub 公开;我们真身是 Go → 要 Go 层闭源只有「云编译独占重编」(单 runtime)或「Go c-shared .so + 用户 cgo 链」(**双 Go runtime,官方不支持,需真机 PoC**);推荐照 AutoGo:Go 层可见,值钱原语(注入/取帧/Java 桥拉起/提权 shell/**授权校验**/拟人)下沉到 C 的 libagov.so。**待用户拍板**。
- 空壳机制保留但角色变了:空壳只为 IDE 补全 + PC 编译过,`agov build` 时换真身(照 AutoGo「项目放空壳、ag build 换真身」;AutoGo-src 的 cgo 文件无任何构建标签,靠这一招让 IDE 舒服)。
- 骨架 v2 已重铺 agent-sdk/(sdk、native-kernel、sdk-stub、tools/gen、agov、agov-jetbrains、agov-vscode、integration);生成脚本 scratchpad/mk-agent-sdk-v2.sh;根 README 含 5 个待拍板(Go 层可见?/libagov 首批原语/与 agent 同机交接规则/DeviceDev 权限点/授权方式)。
- 同机冲突:编译脚本与常驻 agent 抢 UiAutomation 单槽位 → 设计为 `script_run` 交接(agent 让出、脚本退出后收回);无 agent 设备直接跑。
- 本机 NDK r27c 在 C:\Users\Public(AutoGo 装的),run.bat 已用;agov 的 NDK 下载/定位照 ag。

## 2026-08-30 晚·当场读码更正(⚠️推翻 2026-07-23 的"AutoGo不用空壳")
用户纠正"go层不开源,autogo也是cgo写的一部分cpp"后当场验 AutoGo-src(=公开 GitHub origin 已确认)+ 插件初始化项目 android-agent/AutoGo:
- **libAutoGo.a 只有 76KB(arm64)**:符号仅 shmem_create/socket_server_thread/send_fd/ashmem/shell/Java_com_Ashmem_* = **纯 C 桥接原语**(共享内存取帧+socket+提权shell+拉Java)。重活(OpenCV/ncnn/yolo/ppocr)在各自独立 .so;找节点在 embedded uiacc.js + com.auto.go 运行时。
- **uiacc.go 683 行是薄编排**:`utils.Shell(am broadcast com.autogo refreshNode)` + `rhino.Eval(_uiacc_js)`,真逻辑在 JS+运行时,不在 Go。
- **开发者项目里的 SDK = 空壳**:android-agent/AutoGo/uiacc `New() *Uiacc{return nil}`(503行全零值);GitHub 那份 683 行真身,`ag build` 靠 `replace ...AutoGo => ./AutoGo`(该字符串在 ag.exe 里)换真身;`ag build -g`=garble 混淆产物。
- **结论修正**:AutoGo **对开发者确实发空壳**(2026-07-23 记"不用空壳"错了——那次只看了公开 GitHub 的真 Go,没意识到发给开发者的是 stub)。它的闭源=**libAutoGo.a(C)+com.auto.go运行时+rhino JS**,Go 只是胶水,所以"Go 公开在 GitHub"不泄露 IP。
- **对我们的正解**:要"Go 层不开源",不是藏 Go 源码,而是**让价值不在 Go 里**——把有价值的算法/原语下沉到 libagov.so(C/C++,NDK 编,已是编译产物,分发.so 不泄源),Go SDK 退成薄 cgo 绑定 + 发空壳给开发者。这样 Go 天然可闭。诚实限制:①用户本地 NDK 编译 → 无论 Go 以什么形态都会在临时目录短暂落盘,想"Go 源码永不离开我们"只能云编译;②但若价值在 .so,本地链接 .so 就是真闭源(.so 本就是拿来分发的)。→ native-kernel 从"6个原语"升级为"承载主要价值",Go 尽量薄。见 [[autogo-cc-docs-and-mcp-npm]]。

## 2026-08-30 · "agent 编成 .so 给用户 Go 链接" PoC(用户提"直接把 agent bin 改成 so")
- **PoC(scratchpad/goso-poc,Go1.25.1 + NDK r27c)**:①我们的 Go 代码 `-buildmode=c-shared` 编成 android/arm64 的 libagovlib.so(2.4MB)+ 自动生成 .h;②"用户"Go 程序 cgo `#include .h` + `-lagovlib` 交叉编 android/arm64 → **链接成功**(2.4MB,DT_NEEDED=libagovlib.so/libc/libdl)。→ **构建期可行,且用户只拿到 .so+.h、看不到我们源码**(符合"不发源码")。
- **未决的硬风险=运行时双 Go runtime**:c-shared 自带完整 Go runtime,用户 Go 二进制又一个,一进程两 runtime(信号处理/GC/调度器各一套)**官方不支持**,链得过≠跑得过。AutoGo 的 libAutoGo.a 用 **C**(76KB,无 runtime)正是为绕开它。**本机无设备/模拟器实例,运行时未验**(LDPlayer 服务在跑但无实例)。→ 待真机/模拟器跑 goso-poc 的 userapp 才能定。
- **三难(本质,躲不掉)**:要同时满足〔单 runtime〕〔复用 agent 的 Go〕〔不给用户源码〕——三者不可兼得:
  1. 单runtime+复用Go+用户写Go ⇒ **必须源码一起编**(源码只在构建机/临时目录,= temp+garble,不进用户项目;这是最稳、复用最多、零重写)
  2. 只发编译好的 .so(无源码)+用户写Go ⇒ **双runtime**(本 PoC,链接过、运行时存疑,须真机验)
  3. 只发 C 的 .so(无源码)+用户写Go ⇒ **单runtime但价值得用C写**(= native-kernel 重写,最闭源、最费力,AutoGo 就是这条)
- **建议**:先真机验方案2的运行时;跑通=最省(agent 直接编 .so,零重写、不发源码);跑不通=退方案1(temp+garble,同样不发源码给用户,只是构建瞬间源码在我们控制的临时目录)。方案3只对必须硬闭源的原语按需做。

## 2026-08-30 · 真机验穿:双 Go 运行时可行(方案②成立!)
小米 5X(arm64-v8a)真机跑 scratchpad/goso-poc,三轮全过:
1. **链接**:用户 Go 二进制 cgo 链我们 Go `-buildmode=c-shared` 的 libagov.so,NDK 交叉编 android/arm64 ✅(用户只得 .so+.h,零源码)
2. **压力**:8 worker×500=4000 次跨边界调用,.so 内每次起 16 goroutine,两边都 goroutine+GC+cgo,含 Go1.14 抢占信号 SIGURG → 2.18s 干净退出 0 ✅
3. **信号**:.so 内 200 次 nil 解引用 SIGSEGV→panic→recover 全成(200/200)+ app 侧 nil-deref recover 正常 ✅
→ **"我们的 Go 编成 c-shared .so、用户 Go 二进制链接"在真机稳定**,连双运行时最怕的信号都各自 OK。**方案②(agent 直接编 .so,零重写、不发源码)可行,不必走方案③(C++重写 native-kernel)。**
- 唯一新增工程量=**flat C-ABI 导出层**:c-shared 只能导出 C 函数(double/int/char*/handle),Go 富类型(Selector 链/[]Node/图像字节)不能直接过 C 边界,须在 .so 内加一层 //export 包装(Go 富→C 扁,marshal)+ SDK 侧 cgo 绑定(C 扁→Go 富);两侧都可由 tools/gen 从签名表生成。agent 现有能力 Go 代码原样复用,不改。
- **skeleton 影响**:native-kernel/ 从"C++ 重写价值"降级为"只放本就该是 C 的原语(inject/capture 已是 cgo)+ c-shared 构建";价值主体留在复用的 agent Go 里。待重排骨架。

## 2026-08-30 · P0 端到端真机跑通(MI 5X arm64,方案 v4 实证)
**用户脚本 `motion.Tap` → sdk 壳子(cgo)→ libagov.so(复用 agent/motion,零重写)→ 内核级 /dev/input 真注入 → 真机点开「设置」App**(dumpsys 确认前台 com.android.settings/.MainSettings + 截图设置页)。链路每一环都是方案 v4 设计的样子,能力代码原样复用未改。产物在 agent-sdk/(sokernel/export.go、sdk/motion/{motion_android.go,motion_stub.go,agov.h}、sdk/libs/arm64-v8a/libagov.so)+ scratchpad/userscript(用户项目)。
- **libagov.so 3.75MB**;`go build -buildmode=c-shared` 复用 `autogov1/agent/motion`(replace 本地),无第三方依赖。
- **必修坑①(c-shared 环境为空)**:c-shared 的 .so 无 main 入口,Go 运行时**拿不到宿主进程环境**——`os.Getenv("PATH")==""`(已实测打印证实),导致复用的 agent 里所有 `exec("sh"/"input"/"wm"/app_process)` 全 not found、/dev/input 也探测不到。**修法=在 .so 的导出初始化里 `os.Setenv("PATH", "/sbin:/system/sbin:/system/bin:/system/xbin:/vendor/bin:/vendor/xbin")`**。凡是靠 env 的复用代码,都要在 .so 入口补齐环境(PATH,及将来可能的 HOME/TMPDIR 等)。设 PATH 后 /dev/input 注入器即就绪(findTouchDevice 要 shell 读设备表)。
- **必修坑②(运行环境)**:跑二进制要 `LD_LIBRARY_PATH=<so目录>`;MSYS 下 adb 推送/命令必须走 PowerShell(/data/local/tmp 被 Git-Bash 路径翻译坑,见 [[msys-adb-path-trap]])。
- **回退链验证**:utils.dex 桥未部署 → 自动回退 /dev/input(无桥不影响);shell uid 时 /dev/input 不可用会回退 `input tap`(需 PATH)。root 非必需(设 PATH 后 shell 身份即可 /dev/input)。
- **结论**:方案 v4「复用 agent 编 c-shared .so + 壳子 cgo + NDK 编用户脚本链接」**真机可行且是真注入**,不需要 C++ 重写。下一步 P1=补 env 到 agov run/.so 入口固化、12 包全量过 gen、富类型编组(uiacc/images)。

## 2026-08-30 · P0 扩展:4 包多能力真机验证(富类型编组全过)
在 P0 Tap 基础上扩到 **motion(Tap/Swipe/Key/Back/Home)+ device(Size/Model/Battery/Serial)+ app(Launch)+ images(Screencap)**,全部【只读复用】agent(import app/capture/device/motion,零改 agent)。真机(MI 5X)一个演示脚本跑通,**验证了 C-ABI 各种编组形态**:
- 简单入参(Tap/Swipe/Key)✅
- 字符串入(app.Launch("com.android.settings")→设置打开)✅
- 整数出(Battery=49)/字符串出(Model="MI 5X"/Serial)/多返回出参(Size→1080x1920)✅
- **字节出(images.Screencap→42979B JPEG,脚本自存文件、拉回字节一致、是有效图)** ✅ ← 富类型过 C ABI 的关键验证,用 malloc+memcpy 出、Go 侧 C.GoBytes+free
- 滑动是 agent 的拟人 21 点曲线(复用未改)✅ /dev/input 真注入 ✅
产物:agent-sdk/sokernel/export.go(10 导出)、agent-sdk/sdk/{motion,device,app,images}/(各 pkg.go+_android.go+_stub.go+agov.h)、libagov.so 3.75MB;演示脚本 scratchpad/userscript。
**结论**:方案 v4 的能力面可按此模式无限扩(每能力=export.go 加一个 //export + sdk 加绑定/空壳),将来由 tools/gen 从签名表自动生成这两侧。**agent 全程零改动(只读 import)**——用户强调过 agent 不能动。

## 2026-08-30 · 架构纠正(用户强调):SDK 壳子必须纯 Go,零 C
用户原话:"我们架子 sdk 内为什么会有 c 语言…要的是直接 sdk 里面 go 壳子,不掺和任何 c"。→ **纠正我 P0 把 cgo 放进 sdk 的错**。正确 = **完全照 AutoGo**:
- **sdk/(发给用户)= 纯 Go 空壳**:只有函数签名/类型/常量/文档,函数体空(返回零值),**零 import "C"、零 .so、零 .h**。用户桌面 `go build`/IDE 补全对着它,不需 NDK、不碰 C。
- **binding/(我们这边,不发用户)= cgo 绑定**:同 module 路径 autogov.dev/sdk、签名一字不差,函数体是 cgo 调 libagov.so;`libs/<abi>/libagov.so` 也放这。
- **agov build**:把用户 go.mod 的 `replace autogov.dev/sdk => ./sdk` 改指到 binding(临时目录),NDK 编译链 .so。用户项目里的 sdk/ 永远纯 Go。cgo 只在编译瞬间、在我们控制的临时目录出现。
- **真机验证(MI 5X)**:① 用户桌面 `go build`(纯 Go 壳子)通过=空操作二进制;② 换身 binding + NDK 链 .so 编译通过;③ 真机跑=`model=MI 5X`/`/dev/input 真注入`/点击执行 EXIT=0。scratchpad/userscript2(纯Go编译)+ agovbuild(换身编译)。
- **纠错要点**:build tag(_android/_stub 放同一 sdk 目录)不是用户要的——那样 cgo 文件还是在 sdk 里被用户看到。正解是两个独立目录(sdk 纯Go / binding 带cgo)+ build 时 replace 切换。tools/gen 产出三份:sdk 纯Go壳、binding cgo、sokernel export。

## 2026-08-30 晚 · P1 落地:13 包 148 API 壳子 + 内核端到端真机通
- **机制定案(实现层,用户不可见)**:C 边界只留 3 个导出 `agov_init / agov_call(name, argsJSON) / agov_free`,参数结果全 JSON(`[]byte` 走 JSON 原生 base64)。
  → binding 里 cgo 只剩 `binding/internal/cabi/` 一个包,其余 binding/<pkg> **全部由 tools/gen 从 sdk 壳子生成**(签名一致由构造保证);内核每个能力 = `on("pkg.Fn", handler)` 一行注册;apinames_gen.go 让"漏实现"在 gen 时退出码 1、运行时打 WARN。
- **壳子 = 唯一签名源**:`//agov:shared` 首行的文件是纯 Go 真实现(uiacc 类型+Selector 链 43 条件、utils、files.Path、motion 快捷键),原样复制进 binding;其余导出函数全是远端调用(参数必须命名/不能可变参数/方法接收者当第 0 个参数 `pkg.Type.Method`)。
- **能力面**:motion(13)/images(14)/ocr(7)/yolo(3,句柄表)/uiacc(18)/device(30)/app(21)/files(19)/storages(6)/https(4)/system(5)/ime(7)/media(1)。坐标:motion 归一化、images/uiacc 像素。ocr.Load("") 默认 resDir/models/ocr。
- **真机(MI 5X)两轮 EXIT=0**:设备信息 / app.Launch 设置 / `uiacc.New().TextContains("蓝牙").WaitFor(5000)` 命中并 Click 进 SubSettings / Screencap 56KB 落盘拉回是有效图 / Pixel+FindColor / OCR 28 行含"锁屏""更多连接方式" / storages 计数跨次累加 / Shell。第一轮桥被 root 旧桥孤儿挡住自动回退 uiautomator dump 也全通;`su -c pkill -f com.autogov.utils.Utils` 后第二轮桥路径通。
- **libagov.so 6.88MB(三 ABI 都编过)**:比 P0 大是进了 images(OpenCV match.cpp)/ppocr/yolo/uiacc;build.ps1 的 CGO 参数与 run.bat 一致(-lopencv_java4 -lyolo -lppocr -llog)。
- **工具**:`sokernel/build.ps1 [-Abi|-All]`、`tools/agov-build.ps1 -Project <dir> -Abi -Deploy -Run`(临时目录换身 replace→binding、NDK 编、推 libs/resources/utils.dex、LD_LIBRARY_PATH+AGOV_RES 起进程)。agov CLI 仍是 README。
- **用户项目布局定了照 AutoGo**(testdemoSDK):resources/META-INF/autogov.toml(appPackage/appName)+ resources/libs/<abi> + resources/ui + resources/models(可选)。testdemoSDK 的 libs/models/build 已 gitignore。
- **新坑**:①kernel 侧 selIn 这类含 slice 的结构体不能 `==` 比较(编译期);②Utils.java 用 split(" ",-1) 分词,ui.setsel 焦点框要发两个连续空格 `ui.setsel -  0 5`;③运行日志两套前缀:`[agov]` 是 .so 内核、无前缀是用户脚本的 log。
- **待办**:agov CLI 落 Go(把两个 .ps1 搬进 cmd/*)、同机交接规则(root 旧桥 shell 杀不掉)、横屏坐标、resources/ui、license、garble、IDE 壳。

## 2026-08-30 深夜 · 对标 autogo.cc 24 模块的差距清单(只记录,用户明确"先不实现")
- 清单落在 `agent-sdk/docs/autogo-gap.md`(模块级三栏:有/缺/补法 + 产品层表 + 建议顺序);原理文档 `agent-sdk/docs/how-it-works.md`(三份同名代码 / 换身 / 部署布局 / 一次调用全路径 / 编组约定)。testdemoSDK 已搬进 agent-sdk/。
- 结论:我们 13 包覆盖 AutoGo 13 个模块主体;**壳子/内核几行可补 ~35 个**(motion KeyDown/Up/PowerDialog/QuickSettings/Camera、images 图像对象模型 13 个可纯 Go 写在壳子、FindImageAll 抹黑循环、ocr/yolo 从图片识别、uiacc 8 个字符串选择器+ClickText、device getprop 系/SetBattery、files 3 个);**要动 agent 的**:多指 fingerID、uiacc 5 状态选择器(ui.dump 不输出)、Toast/PlayMP3/SendSMS(桥加命令)、FindColor dir、透明模板;**依赖脚本 APK 壳**:apkctl/imgui/console/hud/Alert/脚本输入法;**不做**:vdisplay/rhino。
- 产品层缺:Go 版 agov CLI、IDE 插件、快速调试解释器(yaegi)、脚本 APK 壳、手机自助激活、garble、nodeserve、日志落盘、文档站、iOS。

## 2026-08-30 深夜 · 与 AutoGo 原理对照(用户问"autogo 是这个原理吗,我们追求高性能")
- **形似**:项目放空壳 + build 时 replace 换真身 + 值钱的在原生库 + CLI/项目布局 —— 一样。
- **神不似(两处)**:①AutoGo 单 Go 运行时:真 Go SDK 源码(GitHub 公开)直接编进用户二进制,cgo 静态链 76KB 的 libAutoGo.a(C 原语),函数调用零编组;我们双运行时 + JSON 过 C 边界。②**帧源**:AutoGo `images` 包 init 时 `utils.Send("screenShotInit")`,goroutine 每 10ms 从 **ashmem 共享内存零拷贝**拿最新帧常驻 `capimg`,Pixel/FindColor 是内存读(ns~ms);我们每个 images 调用 exec 一次 `screencap` + PNG 解码(真机日志:Pixel、FindColor 各 ~0.5-1s)。
- **性能真相**:JSON+cgo 每调 µs 级、不是瓶颈;瓶颈 = 每调一次截屏。要追平 AutoGo:P0 常驻帧源(桥 UtilsGrabFrame / 虚拟屏+SharedMemory+ImageReader,见 video-capture-todo)+ 内核帧缓存(N ms 内多次调用共用一帧);P1 大块数据(原始 RGBA 8MB)不走 JSON base64,加 raw 字节通道或共享内存;P2(可选)单运行时=源码进临时目录+garble 一起编(去掉双运行时,但 Go 源码会在用户机短暂落盘)。注入/控件树两家都是 socket 到 Java 侧,量级相当(AutoGo uiacc 还多一层 am broadcast+rhino JS)。

## 2026-08-30 深夜 · 用户质疑"设计有点问题",做了源码级评审(agent-sdk/docs/design-review-vs-autogo.md)
- **AutoGo 真身实锤(utils/java.go)**:脚本 init 时 DialUnix("@ags.socket"),连不上就 pkill com.ags.Main → 释放内嵌 ags.dex → app_process 自起 Java 助手(= 我们 utils.dex 桥同款);motion/uiacc/截屏**全部走 socket 文本命令**("d|x|y|f"、CallJavaMethod("js",…));images.init 发 screenShotInit 后 goroutine 每 10ms shmem_read ashmem 帧常驻 capimg;OpenCV/ncnn 在脚本进程内 cgo;libAutoGo.a 只有 shell/shmem。**→ AutoGo 本质就是"IPC 客户端 + 共享内存帧 + 进程内重活",之前"用户不要 IPC 客户端"的判断建立在错误前提上,需重新拍板。**
- 我们 v4 的硬伤:①.so 复制整套运行时却无常驻帧(每调 exec screencap 0.5–1s)②JSON 边界堵死富类型③归一化/像素混用④每脚本一套桥/注入器/模型,与 agent 抢槽位⑤两运行时两套日志。
- 三条路:A 止血(v4 + 常驻帧 + raw 通道)/ B 照 AutoGo(单运行时,Go 源构建期落盘 + garble)/ **C 常驻运行时(agent --local)+ 纯 Go 客户端 + 共享内存帧:免 NDK、Go 真身不出门、单运行时、多脚本共享 UiAutomation、云控共存**。建议 C;帧源是第一刀。待用户拍板。

## 2026-08-30 深夜 · 落地方案 agent-sdk/docs/plan-autogo-model.md(待拍板 4 项)
- 目标形态=AutoGo 内核:单 Go 运行时真身直调(脚本 import agent 能力包,NDK 编)+ 共享 Java 助手 utils.dex(改多客户端,connect-or-spawn 不盲杀)+ 帧走共享内存(Java 虚拟屏 ImageReader→SharedMemory 双缓冲,fd 经 LocalSocket SCM_RIGHTS 传,Go 端 ReadMsgUnix+unix.Mmap 纯 Go)+ 重活进程内 cgo。
- 分期:P1 帧源(2-3 天,最大收益,agent 云控白拿提速)→ P2 助手共享(1 天,解同机抢槽)→ P3 单运行时(k_*.go 逻辑搬进 binding 直调体,删 sokernel/cabi/libagov.so)→ P4 API 修正(全像素/图像对象/35 个缺项)→ P5 agov CLI 落 Go。
- 待拍板:①Go 真身可见性(建议照 AutoGo 源随 agov+garble;云编译留企业版)②能力包归属(先直接 import agent,后抽 sdk-impl)③坐标全像素④助手多客户端生命周期。前提核实:桥现单客户端 EOF 即退(要改)、虚拟屏 SurfaceControl.createDisplay 可再挂 ImageReader、x/sys 已在依赖、能力包不依赖 core/transport。

## 2026-08-30 深夜 · SDK v5 方案(agent-sdk/docs/sdk-v5-design.md,重立而非补丁;待拍板)
- 用户澄清"要基于 AutoGo 分析重新构建方案"。v5 五层:L4 用户脚本 / **L3 sdk 真身=唯一 API 源(像素、*image.NRGBA、实例式),stub 由 stubgen 从它剥体生成** / L2 core=agent 能力包(先直接 import,P6 抽 autogov.dev/core)/ L1 Java 助手 utils.dex(设备级共享单例、R8)+ 原生 .so + cgo 原语 / L0 Android。
- 与 v4 的本质区别:**一份真身代码,空壳是生成物**(v4 是 sdk/binding/sokernel 三份靠 gen 对齐);单运行时直调,L3↔L2 无通讯,通讯只在 L2↔L1(socket 命令 + 共享内存帧);删 sokernel/cabi/libagov.so。
- 流程:init 释放 stub → 桌面对着 stub 编 → build 临时目录两行 replace 指向缓存里释放的真身源(可 garble)+ NDK → run 推送起进程 → 运行期懒初始化(connect-or-spawn 助手、按需起帧流)。加能力=在 sdk 真身写函数 → stubgen → apicheck。
- 分期 P1 帧源 → P2 助手共享 → P3 单运行时+剥壳 → P4 API 补齐 ~35 → P5 agov CLI → P6 抽 core。待拍板 4 项同前(真身分发方式/先用 agent 目录/全像素/动 agent 的 helper)。

## 2026-08-30 深夜 · v5 落地实现(删 v4 双运行时,重铺 agent-sdk;单二进制真机换身编译通过)
- **删**:sokernel/、binding/(cabi)、libagov.so、tools/gen(JSON 那套)、旧 sdk/。**去掉第二个 Go 运行时与 JSON 边界**。
- **建**:`sdk/`=真身(13 包直调 agent 能力包,像素坐标,images 加 *image.NRGBA Capture,内部 internal/core 懒初始化+内嵌 utils.dex)+ `stub/`=空壳(tools/stubgen 从 sdk 剥函数体、复制 //agov:shared 文件、按剩余引用重算 import、丢弃非导出 helper 与 agent import)+ `tools/agov-build.ps1` v5(临时目录两行 replace:autogov.dev/sdk=>sdk真身、autogov1/agent=>agent + go mod tidy + NDK,CGO 参数同 run.bat)。
- **验证**:①stub 桌面 `go build ./...` 纯 Go 通过(零 agent/零 C 残留)②testdemoSDK 对着 stub 桌面编译通过 ③换身 NDK 编出**单二进制 3.5MB,llvm-readelf DT_NEEDED = libopencv_java4/libyolo/libppocr/libc++/liblog,无 libagov.so** = 单运行时直链坐实。真机实跑差设备(本会话 MI 5X 中途 USB 掉线,重连后 -Run 即可)。
- **回答"直接调 agent 会不会有问题"**:①shell 执行同 agent 机制、且比 v4 .so 更对(正常进程继承 PATH/uid,无空 PATH 坑)②go list 确认能力包只依赖 motion/curve/screen/shell 叶子包+stdlib+cgo,**不拖 core/transport/keepalive/webrtc/gorilla**,零 init() 副作用,import 惰性③唯一真问题=同机与 agent 抢 utils.dex 桥/UiAutomation 单槽位 → P2 桥共享单例解决(AutoGo 靠 pkill 硬抢)④耦合 → P6 抽 core。
- 文档:agent-sdk/README.md(v5)、docs/sdk-v5-design.md(§10 通讯流程 AutoGo vs v5)、plan-autogo-model.md、how-it-works.md、autogo-gap.md。

## 2026-08-30 深夜 · AutoGo 开/闭边界修正(用户:"他没公开源码,我们只拿到部分逻辑")
- **AutoGo 公开的 Go 只是胶水/委托层**;实体闭源:ags.dex(Java 注入/UiAutomation/截屏→ashmem 的服务端)、libAutoGo.a(C:shell/shmem/socket)、libgoeval.so(解释器)。我们 grep AutoGo-src 只覆盖开源部分;"点击走 unix socket"仍成立(锚在开源的 Go 客户端 DialUnix,传输由客户端定),但 dex 内部注入实体看不到、只能行为反推。
- **我们不缺这些实体**:agent/utils/Utils.java(47KB)、VideoEncoder.java(30KB)、inject.c、match.cpp 全是我们自己的源码——AutoGo 闭源那几块我们有等价源码在手,不是"只拿到部分"。
- **隐患(v5 分发要正视)**:AutoGo 全部实体在闭源 dex/C,暴露 Go 零损失;**我们的真算法有一部分在 Go**(images/color.go 找色、uiacc 选择器匹配、motion/curve 拟人曲线、capture 编排),v5 若 build 时下发 Go 源会连算法一起漏,比 AutoGo 漏得多。→ 应对细化待拍板①:a garble(省)/ b 云编译(硬闭)/ c 把高价值 Go 算子下沉 native/dex(最像 AutoGo 最费力)。建议 a 起步、硬闭客户给 b、c 按需。价值地图另立。

## 2026-08-30 深夜 · 自包含 Go 胶水 SDK 真机跑通(用户端测试通过)
**定案落地(用户要求:agent 一行不改、Java 只以 dex 用、Go 当胶水、无上限扩展、一步到位):**
- **sdk 自包含,不引用 agent**:`tools/vendorsync` 把 agent 能力层机械复制进 sdk/internal/impl 的路子【放弃】,改为 **sdk 自写胶水 + 值钱算法下沉到自编 native**:
  - `sdk/native/libagovkit.so`(40KB,C/C++,NDK 编,随 SDK 发二进制):**找色像素循环 kit_color.c(从 color.go 移写)+ 模板找图 match.cpp + /dev/input inject.c**。=我们自己的 libAutoGo.a。build-kit.ps1 编三 ABI。
  - `sdk/internal/{dev(shell+screencap),bridge(连/拉起 utils.dex 桥),kit(唯一 cgo,调 libagovkit)}`=胶水。
  - 公开包全胶水:motion/uiacc→桥命令(dex injectInputEvent);images 找色→抓帧+kit;images 找图→kit cv_match;ocr/yolo→cgo libppocr/libyolo;device/app/files/storages/https/system/media→shell/stdlib。
- **注入/控件树/采集/拟人滑动**复用 agent 的 **utils.dex(编译好的二进制,不改 agent 源)**;bridge 连不上就释放内嵌 dex + app_process 拉起。
- **暴露面**:build 时用户盘只有 sdk 自己的胶水 Go(低价值)+ libagovkit/opencv/yolo/ppocr(.so 二进制)+ utils.dex(二进制);**云控 agent 永不出现**。要连胶水 Go 也藏→云编译(未做)。
- **uiacc 对标 AutoGo 写法**:`New() *Uiacc`→选择器链→`FindOnce()/Find()/WaitFor() *UiObject`(活句柄,带 Click/SetText/GetText/GetBounds/GetParent/GetChildren…)。
- **真机(MI 5X)用户端测试 EXIT=0 全绿**:injector(桥)=true;app.Launch 打开设置;uiacc.New().TextContains("蓝牙").WaitFor→UiObject,GetText="蓝牙"/GetId=android:id/title/GetBounds.CenterX=253/Click()=true→前台变化;找色经 libagovkit;OCR 经 libppocr 识别 19 条中文;net/http+goroutine 混写同二进制跑通(证"无上限扩展")。
- **必修坑**:①inject.c 要 `#include "agovkit.h"` 否则 clang++ 把 C 函数 name-mangle 致链接 undefined。②**LD_LIBRARY_PATH 污染**:SDK 二进制带 LD_LIBRARY_PATH=libs 启动,exec 的 monkey/am/pm(app_process)继承后加载我们的 libc++ 崩→`app.Launch=false`;修=internal/dev init() `os.Unsetenv("LD_LIBRARY_PATH")`(对齐 agent,见 [[ldlibrarypath-appprocess-trap]])。
- **P2 实锤**:同机 root agent.bin 在跑时占着 @autogov-bridge/UiAutomation,SDK 桥起不来(injector=false);停掉 agent 后 SDK 自起桥 injector=true。→ P2「桥共享单例」必要性坐实。**⚠️为测试用 su pkill 停了云控 agent.bin,看护(命令行含 agent.bin 被一并 pkill)未自愈,需用户用 aa.bat/deploy-phone 一键安装.bat(带其 server+token)重启。**
- 产物:agent-sdk/{sdk(自包含),stub(生成),native/libagovkit,tools/{vendorsync(未采用),stubgen,agov-build.ps1},testdemoSDK};agov-build 单 replace(仅 sdk)+ CGO 链 libagovkit/opencv/yolo/ppocr。设计文档 docs/sdk-selfcontained-plan.md、sdk-v5-design.md。

## 2026-08-30 · 记录:agov CLI + IDE 插件路线(暂不实现)+ imgui 交互探讨
- **agov/插件路线(记录未做)**:次序=先 agov CLI(Go,把 agov-build.ps1 搬进去 + go:embed 内嵌真身/libagovkit/dex/模型 + NDK 定位;init/build/run/stop/deploy/doctor)→ 再 agov-jetbrains(Kotlin 零逻辑壳,ProcessBuilder 调 agov,F7/F8/ToolWindow,内嵌 agov 释放,照 AutoGo 插件→ag)→ 再 VS Code。用户最终=GoLand F7 一键真机;桌面对 stub 补全不需 NDK。详见 agent-sdk/docs/sdk-v5-design.md §12。
- **imgui 交互(探讨,详见 agent-sdk/docs/imgui-interaction.md)**:澄清 AutoGo 脚本 UI=**原生 Dear ImGui(libimgui.so)不是 HTML**(ui/index.html 只是 APK 配置页);用户判断"HTML 不合理"成立→照原生 imgui。分两档:A 输出型 console/hud(SurfaceControl 主屏叠加层 + Canvas 文本,无 GL/无触摸路由,最省,建议先做);B 交互型 imgui(Dear ImGui + EGL/GL + **触摸路由**是最难,窗内吃触摸/窗外透传优先设 input region)。落我们分层=native 编 libagovui.so(Dear ImGui C++,重活)+ sdk/imgui 薄 cgo 胶水(Init/Run(draw)/Button/Text…即时模式)。悬浮层走 SurfaceControl 主屏叠加(shell/root 免 APK 悬浮窗权限;我们 VideoEncoder 用过 SurfaceControl 离屏虚拟屏,主屏叠加是新活)。不做 WebView。待拍板:A 够不够/直接 B;Dear ImGui vs 自绘;Surface 走 SurfaceControl 还是兼容 APK 悬浮窗。

## 2026-08-31 · agov CLI + JetBrains 插件落地(编译引擎 + 零逻辑壳)
- **agov CLI(agent-sdk/agov,Go 单文件,已命令行验证)**:init/build/run/stop/deploy/devices/doctor/version;把 agov-build.ps1 逻辑搬进 Go(临时目录换身单 replace→自包含 sdk、NDK 交叉编、CGO_LDFLAGS 链 libagovkit+opencv/yolo/ppocr、推 libs/resources/utils.dex/bin、LD_LIBRARY_PATH+AGOV_RES 起进程跟日志)。路径 env 覆盖 AGOV_HOME/AGOV_GO/AGOV_NDK/AGOV_ADB;findHome 上溯找含 sdk/+stub/ 的 agent-sdk。验证:doctor 全绿、build testdemoSDK 3.02MB、init 生成项目桌面编译过。cmdInit 内联生成(不再用 template/,已删)。
- **JetBrains 插件(agent-sdk/agov-jetbrains,Kotlin+gradle-intellij-plugin,零逻辑)**:动作 Run(F7)/Stop(F8)/Build/Deploy/Init/Devices/Doctor → AgovRunner 拼 `agov <verb>`(带设置的 abi/serial/garble)GeneralCommandLine+OSProcessHandler → 输出进 "AutoGov" ToolWindow(AgovConsole);AgovSettings 存 agov 路径/abi/serial/garble;AgovConfigurable 设置页。对标 AutoGo 插件→ag。**源码完整但未在本机 gradle 构建**(无 IntelliJ SDK/GUI);README 有 `gradle buildPlugin` + 从磁盘装步骤。分发时 TODO:内嵌 agov 到 resources/bin/<平台> 启动释放(现要求用户自备 agov/PATH)。
- 次序=先 CLI(能验证)后插件(套壳),与 sdk-v5-design §12 一致。
