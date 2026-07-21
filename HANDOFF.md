# AutoGo 云控 —— 项目上下文与交接(HANDOFF)

> 换电脑继续时,先读这份。它是整个项目的目标、决策、架构、构建运行、以及踩过的坑的总纲。
> 最后更新:2026-07-19。

---

## 1. 一句话目标

自研 Android **群控 + 投屏 + 找图点击 + LLM 决策** 系统。手机端一个 Go 二进制(仿 AutoGo 按能力分包),
服务端做中转/编排 + 网页控制台。**参考 AutoGo 但不绑它的闭源核心**,全代码自己可控。

## 2. 锁定的关键决策(不要再反复)

- **不要虚拟屏(一机多开)** → 形态 = N 台物理手机、每台一个实例(经典农场群控)。这去掉了 AutoGo 唯一难复刻的护城河。
- **自研薄栈,不绑 AutoGo 闭源运行时** → 因为 AutoGo 1.16.2 把 H.264 core 说关就关,闭源不可控,商用授权不明。
- **识别混合**:高频"找图→点击"放**手机端**(OpenCV,已实现);语义/没见过的界面交**服务端 LLM**(Qwen-VL 适配器,待接)。
- **找图用 OpenCV**(不用纯 Go 手写,不可靠);OpenCV 也不用 AutoGo 的,自己 cgo 链开源 OpenCV。
- **只自研差异化**:编排服务端 + 控制台 + LLM + 多设备管理;投屏/注入/CV/穿透尽量用成熟件(OpenCV/scrcpy/frp/Caddy)。

## 3. 目录结构(现在)

```
autogov1/
├── HANDOFF.md              ← 本文件
├── run.bat                 一键启动(可移植:自带 adb,能编则编、不能编用预编译)
├── agent/                  ★设备端框架(手机上跑,cgo+OpenCV+ncnn)。分层见 §3.1
│   ├── main.go             入口:只做装配(解析参数→Init→起会话);本地 -find 测试模式(88行)
│   ├── core/               薄核心:会话(WS连/注册/心跳/缩略图/读循环)+ 命令注册表 + 分发 + Ctx
│   ├── commands/           桥接层:命令名→能力调用,各文件 init() 里 Register(motion/device/capture/app/vision)
│   ├── motion/             注入:Tap/Swipe/Touch/Key/Text。inject.c=C注入(struct大小随架构对),injector.go=找设备
│   ├── images/             找图:FindImage/FindImageScaled —— match.cpp = OpenCV(cgo)
│   ├── capture/            采集:ScreencapGray(找图)/ScreencapRGB(YOLO)/Thumbnail/H264Stream(投屏)
│   ├── device/             Size/Model/Battery/Wake/Sleep/Foreground
│   ├── app/                拉起 App:Open(monkey) / Foreground / Installed
│   ├── yolo/               目标检测:yolo.go(cgo -lyolo)+ native/(yolo.cpp+ncnn+build.bat)
│   ├── transport/          WS 线程安全写 + 二进制分帧
│   ├── shell/              统一 sh -c 执行
│   └── resources/          运行时:libs/<abi>/*.so(libyolo/libopencv/libc++)+ models/yolo/*.param,*.bin
├── server/                 ★编排服务端 + 网页控制台。Go 包分层见 §3.2:proto/hub/automation/router + main
│   └── web/index.html      控制台(投屏/群控/找图/YOLO叠框/AI执行/日志)
├── locate-adapter/         LLM 视觉定位适配器(Python /locate,默认 Qwen-VL,待 key)
├── magisk-module/          开机自启模块(bundle:新 agent + 两个 .so + service.sh)
├── adbagent/               无 root 时的 PC 侧 adb 桥接(纯 Go)
├── tools/adb/              ★内置 adb(Nox v1.0.36 + 两个 DLL)—— 别的电脑没装也能用
├── docs/                   AutoGo 官方文档(参考)
├── mock/                   测试客户端(verify/thumb/sendcmd/findtap/task)
└── android-agent/          AutoGo SDK 副本(已决定不用,可删,294M)
```
> `root-agent/`(旧纯 Go agent)已被 `agent/` 取代,可删。

### 3.1 agent 分层(P1 已落地,仿 AutoGo 薄核心)

四层解耦,**加新能力只加文件、不改核心**:

```
main.go        装配:解析参数→Init→core.NewSession().Run()(断线重连)
  │ 副作用 import _ "commands"(各 init() 把命令注册进 core)
core/          薄核心:Session(连/注册/心跳/缩略图/读循环)+ registry(map[命令]Handler)+ Dispatch + Ctx{Conn,ID,W,H,Video}
  ▲ 只管连接与分发,不认识任何具体命令
commands/      桥接:core.Register("tap", func(ctx,c){ motion.Tap(...) }) —— 命令名→能力调用
  motion_cmds / device_cmds / capture_cmds / app_cmds / vision_cmds(findtap+yolo)
能力包         纯净、不依赖 core:motion images capture device app yolo(真执行在 C/.so)
```

- **加命令**:在 `commands/xxx_cmds.go` 里 `core.Register(名, handler)`,core 和 main 一行都不动。
- **约定**:handler 里耗时操作(找图/检测/拉起/滑动/截图)自行 `go`;快操作(点击/按键)直接执行。
### 3.2 server 分层(P2 已落地,Go 包 DAG)

```
main.go        装配:hub.New() → router.New(h) → HTTP + 两个 WS 端点(/agent /client)
proto/         纯消息类型(Cmd/AgentMsg/ClientMsg/ServerMsg/DeviceInfo/LogEntry + Bin常量 + KeyName),无依赖
hub/           状态中枢:hub(注册表/broadcast)· conn(SafeConn)· log · video · shot · reaper · forward
automation/    识别器(stub/llm)+ RunTask/RunAgent(收 *hub.Hub 的函数)+ apps(ResolvePackage)
router/        控制端命令路由表:Router{h}.Dispatch;registerAll 注册各命令(加命令只加一条 route)
```
依赖方向:proto ← hub ← automation ← router ← main(无环)。DRY:hub.broadcast 统一"取全部客户端→发"。

### 3.3 native 布局(P3)

- **cgo 的 C/C++ 必须留在其 Go 包目录**(cgo 只编译同目录的 .c/.cpp):`agent/motion/inject.c`(注入)、`agent/images/match.cpp`(OpenCV 找图)。**这俩编进 agent.bin**,不能集中挪走。
- **独立 .so 的源码**:`agent/yolo/native/`(yolo.cpp + build.bat + ncnn 构建输入)→ 编出 `libyolo.so`。
- **运行时 .so 全归** `agent/resources/libs/<abi>/`(libyolo/libopencv_java4/libc++_shared);模型在 `agent/resources/models/`。
- **magisk 模块已同步**(P3):`magisk-module/` 含最新 agent + libyolo.so + libopencv + libc++ + 模型;`service.sh` 开机拷模型到 `/data/local/tmp` 再 `LD_LIBRARY_PATH=$MODDIR` 拉起;`autogo-agent-magisk.zip` 已重打包。

## 4. 已实现并真机验证的能力

| 能力 | 状态 | 说明 |
|---|---|---|
| H.264 投屏 | ✅ | screenrecord→WS→网页 WebCodecs;静止画面黑屏已修(空闲刷新) |
| 输入注入 | ✅ | root 走 /dev/input(亚毫秒);无 root 看 ROM |
| 导航键/文本/音量/电源 | ✅ | input/svc(LD_LIBRARY_PATH 坑已修,见 §7) |
| 唤醒 | ✅ | svc power stayon,无 root 也行 |
| 端上 OpenCV 找图 | ✅ | 单尺度 ~50ms + 多尺度兜底(上传图尺寸不一也能中) |
| findtap(找图→点击闭环) | ✅ | 网页上传图→服务端下发→手机 OpenCV 找→点击→结果回传;支持批量群控 |
| 多设备/多用户 | ✅ | 帧带 deviceId 隔离;关键帧缓存;心跳超时离线检测 |
| 开机自启 | ✅ | Magisk 模块 v0.2.0(autogo-agent-magisk.zip) |
| LLM 视觉决策 | ✅ | 自然语言指令→截图→Qwen3-VL-plus 定位→点击,真机验证"打开应用商店"命中(0.384,0.682)开 com.xiaomi.market |
| 后台事件日志 | ✅ | 服务端 hub.Logf 环形缓冲(300条)+广播;控制台底部可折叠日志面板+详情内本机日志(每次投屏清空),实时看下发/识别/上下线/投屏起停,级别配色 |
| 直接拉起 App | ✅ | 仿 AutoGo app.launch:agent/app 包 `monkey -p pkg LAUNCHER`,服务端 apps.go「显示名→包名」表(含"."当包名透传),控制台"🚀 直接打开 App"。免视觉、秒开、最稳(浏览器等视觉认不出的图标靠这个) |
| startActivity / 深链 | ✅ | 仿 AutoGo app.StartActivity(底层 `am start`,非闭源框架IPC):client `{type:"start_activity",intent:{action,data,mime,pkg,class,cats,extras,flags}}` 或 `{type:"open_url",val:URL}`。真机验证 open_url→Chrome 开 URL。app.StartActivity/OpenUrl(shell 安全转义) |
| 无障碍选择器(uiacc)| ✅ | agent/uiacc:`uiautomator dump` 读控件树(shell/免root!)+ 链式选择器(Text/Desc/id/class/正则思路);命令 ui_click(按文字找→点)/ ui_dump。分辨率/位置无关 |
| YOLO 目标检测 | ✅ | 后端 ncnn(仿 AutoGo),**自研 libyolo.so**(不用它闭源那个):agent/yolo/native/yolo.cpp(YOLOv8 DFL+NMS)+ ncnn 静态打包,build.bat 出三平台 .so。已**全链路接通并雷电验证**:控制台 🎯 检测当前屏幕 → agent 截图 → ncnn 检测 → 归一化框回传 → 视频上叠绿框。bus.jpg→bus+3person(177ms) |
| x86 模拟器(雷电)| ✅ | 完整 x86 agent(OpenCV找图 + ncnn YOLO + 投屏 + 控制)跑在雷电,连控制台;点击已通(见 §7 motion 用 C) |

## 5. 工具链(本机路径)与换电脑怎么装

**本机路径(run.bat 里可改):**
- Go:`C:\Program Files\Go\bin\go.exe`(https://go.dev/dl/)
- adb:**已内置 `tools\adb\adb.exe`(Nox v1.0.36)**,run.bat 默认用它,别的电脑无需另装
- NDK:`C:\Users\Public\android-ndk-r27c`(r27c,仅"重新编译 agent"需要)
- OpenCV:`C:\Users\Public\OpenCV-android-sdk`(4.11.0 Android SDK,仅重编 agent 需要)

**换电脑,只想跑(部署预编译,不重编)**:装 Go(编 server,秒级)即可;agent.bin / 两个 .so / adb 都在仓库里,run.bat 会用预编译产物。甚至 server.exe 也可预编译进仓库,则完全不用装 Go。

**换电脑,要重编 cgo agent**:装三样 —
- NDK r27c:https://developer.android.com/ndk/downloads(或 dl.google.com/android/repository/android-ndk-r27c-windows.zip)
- OpenCV Android SDK 4.11:https://github.com/opencv/opencv/releases → `opencv-4.11.0-android-sdk.zip`,解压后把 `sdk/native/` 放到 run.bat 里 `OCV` 指的路径
- Go
然后改 run.bat 顶部 `NDK` / `OCV` 路径。

## 6. 构建与运行

**一键**:双击 `run.bat`(插好 root 手机、开 USB 调试授权)。它会:等设备→判 root→(能编则)编 server+agent→起服务端窗口→adb reverse+推 agent+run→开浏览器 `http://127.0.0.1:9091/`。
> **必须用 `127.0.0.1` 打开控制台**(localhost 才有 WebCodecs;局域网 IP 会黑屏,见 §7)。

**手动编译 cgo agent(参考,run.bat 已封装)**:
```
set CC=<NDK>\toolchains\llvm\prebuilt\windows-x86_64\bin\aarch64-linux-android21-clang.cmd
set CXX=...aarch64-linux-android21-clang++.cmd
set CGO_ENABLED=1 & set GOOS=android & set GOARCH=arm64
set CGO_CXXFLAGS=-I<OCV>/jni/include -std=c++11
set CGO_LDFLAGS=-L<OCV>/libs/arm64-v8a -lopencv_java4 -llog
cd agent & go build -o agent.bin .
```
运行时随包带 `libopencv_java4.so` + `libc++_shared.so`,`LD_LIBRARY_PATH` 指向它们(agent 内部会再清掉,见 §7)。

**LLM 适配器**:见 `locate-adapter/README.md`。拿到 Qwen key 后 `set LLM_API_KEY=sk-...` → `python app.py`;服务端 `set AUTOGO_LLM_URL=http://127.0.0.1:8010/locate` 重启。

## 7. 血泪坑(务必记住)

1. **adb 版本冲突**:只用一个 adb(内置 Nox v1.0.36)。多版本(v36/v41)同时跑会互相踢 daemon、"上传失败"。
2. **注入免 root 看 ROM**:老机型(MI 5X)shell 即可;**HyperOS/新 MIUI(如 Redmi K50 A14)** `input` 撞 INJECT_EVENTS、/dev/input 撞 SELinux,无 root 必须开发者选项开「USB调试(安全设置)」。root 最省心。
3. **WebCodecs 要安全上下文**:控制台必须 `127.0.0.1`/`localhost`/HTTPS 打开;局域网 IP over HTTP → `VideoDecoder is not defined` 黑屏。远程要上 HTTPS。
4. **静止画面黑屏**:screenrecord 出完 IDR 就不产帧,末个 NAL 被扣住发不出 → 已用"空闲 100ms 刷新"解决(capture/capture.go)。
5. **离线仍显示在线**:PC 侧桥接进程会替死机发心跳 → adbagent 自检 get-state + 服务端心跳超时。
6. **LD_LIBRARY_PATH 污染 app_process**:agent 为加载 OpenCV 设了 LD_LIBRARY_PATH,`input`/`svc` 拉起的系统 app_process 继承它→加载到我们不兼容的 libc++_shared.so→keyevent/text 静默失效。**修法:agent 启动即 `os.Unsetenv("LD_LIBRARY_PATH")`**(OpenCV 已加载进内存,只影响子进程)。
7. **模板尺寸要匹配 / 上传图缩放**:单尺度模板匹配对尺寸敏感;findtap 已加多尺度兜底(FindImageScaled)。AutoGo 靠"多点找色"更鲁棒,是另一条可加的轴。
8. **.sh 必须 LF**(安卓 sh);**.bat 必须无 BOM**(否则 cmd 报 `'∩╗┐' 不是命令`)。
9. **`input`/`svc`/`wm` 是 shell 脚本**,Go 直接 exec 报 "exec format error",必须 `sh -c`。
10. **screenrecord 灭屏报 INVALID_LAYER_STACK**:先 `svc power stayon true`。

## 8. 待办 / 下一步

1. ~~**接 LLM 视觉**~~ ✅ 已完成。模型选 **qwen3-vl-plus**(阿里云百炼工作区端点;实测比 gui-plus/qwen-vl-max 定位更准、坐标归一化规范)。
   起法:`locate-adapter` 设 `LLM_API_KEY`(用户私有 key,放启动 env,勿入库)/ `LLM_BASE_URL=https://ws-77nln2p1pjjpvdbz.cn-beijing.maas.aliyuncs.com/compatible-mode/v1` / `LLM_MODEL=qwen3-vl-plus` → `py app.py`(:8010);server 设 `AUTOGO_LLM_URL=http://127.0.0.1:8010/locate` 重启;触发 `mock/task -dev <id> -ins "打开应用商店" -rec llm`。
2. **YOLO 上机(目标检测+加框)**:✅ 核心已通(见 §4)。后端 = **ncnn 自研 libyolo.so**(不是 OpenCV dnn——实测 ncnn 才是移动端正解,也是 AutoGo 的选择)。
   - 依赖布局(仿 AutoGo,运行时只 .so):`agent/resources/libs/<abi>/libyolo.so`(三平台,自编,ncnn 静态打包)+ `agent/resources/models/yolo/yolov8n.{param,bin}`;构建输入 `agent/yolo/native/ncnn/<abi>/`(仅编译用),`agent/yolo/native/build.bat` 一键出三平台 .so。
   - 关键构建坑:`--whole-archive libncnn.a`(否则缺算子)、`-fopenmp -static-openmp`(ncnn 用 OpenMP,不静态链会缺 omp_*)、`-landroid -ljnigraphics`(ncnn 带的 AAsset/Bitmap 加载器)。
   - **待接**:yolo.go(已写,cgo `-lyolo`)链进 agent.bin、加 `yolo` 命令(截图→检测→回框)、控制台画布叠框。arm64 上接(MI5X);x86 需补 OpenCV 才能跑整 agent。
3. **删死件**:`android-agent`(294M AutoGo副本)、`root-agent`(旧版);run.bat/magisk 已不引用它们。
4. **远程上云**:公网服务端 + Caddy 自动 TLS + token 鉴权(远程 WebCodecs 必须 HTTPS)。
5. **远程复制/粘贴(剪贴板)** —— 待实现(用户 2026-07-20 要求,决定"先记录、后实现")。探测结论:
   - 目标:PC 打字→设手机剪贴板/粘贴到输入框(群控批量填字);读手机剪贴板→PC。顺带解决中文输入(`input text` 不支持中文)。
   - MI 5X = Android 8.1/API27:`cmd clipboard set-text/get-text` **不存在**(Android 10+ 才有);`service call clipboard` 服务在但要塞 ClipData 序列化,命令行做不了。→ 老机型纯 shell 设不了系统剪贴板。
   - 两条路:(A)**ADBKeyboard IME**(装小开源 APK,`am broadcast -a ADB_INPUT_TEXT --es msg ...`,含中文,老/新机型都行,但是"输入到光标"非真剪贴板);(B)**`cmd clipboard`**(免装、真双向剪贴板,仅 Android 10+)。建议 A+B 组合。装 APK 需用户同意。
5. **可加**:images 加 FindColor/FindMultiColors(仿 AutoGo,颜色鲁棒轴);motion 加多指(捏合缩放);低延迟投屏上 scrcpy-server。

## 9. 设备/现场信息

- 已用手机:**MI 5X**(serial 286a593b9805,root/magisk,Android 8.1)、**Redmi K50**(2206122SC,无 root,HyperOS/A14)。
- root-agent/agent 经 `adb reverse tcp:9091 tcp:9091` 连本机服务端(USB 隧道,不依赖网络)。
- 参考:AutoGo 文档在 `docs/`;它 = Go 壳 + C/C++核(cgo,OpenCV/imgui/yolo/ocr)+ Java(JNI,注入/无障碍/虚拟屏),核心闭源、插件下载。
