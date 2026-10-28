---
name: video-capture-todo
description: 投屏视频源现用 screenrecord(有局限);升级路=自研 MediaCodec+VirtualDisplay;代码已留好接口切换位
metadata:
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-23T09:01:01.965Z
---

**决定(用户 2026-07-23):视频源现用 `screenrecord`,大概率后期要改;先记录 + 代码留好切换位,方便快速换。**

**现状(生产 agent)**:`agent/capture/capture.go` 的 `H264Stream` = `/system/bin/screenrecord --output-format=h264 --size … --bit-rate … --time-limit 180 -`,读裸流按 NAL 边界切、走 WS 二进制帧发。

**screenrecord 优缺点(MI 5X A8.1 实测)**:
- 优:零依赖(系统自带)、简单、内部走硬件 MediaCodec、真机跨 ROM 稳、可见可调试。
- 缺:①`--output-format=h264` 是**隐藏 flag**(8.1 的 `--help` 没列,但实测 EXIT=0、出 `00000001 67`=SPS 有效;个别 ROM/**模拟器**可能没有或出不了帧)②**180s 硬上限**须重启(重启有小断点/等关键帧)③**仅主屏**(无多屏/VirtualDisplay)④延迟偏高(录制工具非低延迟直播)⑤转屏花屏、改分辨率/码率须重启⑥新观众要等下个关键帧(已用服务端关键帧缓存兜,见 [[video-static-idr-hold]])。

**升级路(后期大概率做)**:需要「多屏 / 低延迟 / 按需关键帧 / 模拟器也稳」时,**自研 `VirtualDisplay + MediaCodec`**(native `AMediaCodec` 或 Java 侧,H264 经 socket 给 Go)——对标 AutoGo 那套(它 `StartEncoding(displayId)` 回调式,**已闭源不可抄**,只能自研,见 [[autogo-core-video-disabled]]、[[autogo-architecture]])。⚠️视频编码天生要框架/系统,**放不进纯 Go bin**(找图能、视频不能)。

**已留好的切换位(代码)**:`agent/capture/capture.go` 定义了 `VideoSource` 接口(Start/Stop/Running)+ `NewVideoSource()` 工厂(**唯一切换点**);`core.Session.video` / `core.Ctx.Video` 已改用接口类型。**升级时只需:①新写 `mediacodecStream` 实现 VideoSource;②把 `NewVideoSource()` 返回值换成它。上层零改动。**

---

## 另:找图取帧(不同于投屏,别混)
"投屏视频"是给人看(H264);"找图取帧"是给 CV 用(原始 RGBA)。二者需求不同。

**AutoGo 高频秘密(源码实锤,核心原理)**:后台常驻一块「活帧」,所有识别都从活帧裁,不各自截屏。
- 调用链:`images.init` → `utils.Send("screenShotInit")` 让 Java 侧持续抓屏 + Go `readImage()` 每 10ms 从 **ashmem** 读最新帧 → `capimg`(零拷贝)。
- 所有识别读同一块 `capimg`:`Pixel/CmpColor = capimg.At(x,y)` 瞬时;`FindColor / opencv.FindImage / ppocr.Ocr = CaptureScreen(区域)` 从 `capimg` 零拷贝裁——**不是 screencap**。
- ⟹ 每次识别都是"读内存里那张永远最新的帧",几乎零延迟——这才撑得起高频(游戏/连续识别)。写入侧闭源(`libashmem.so`),不可抄。

**我们的现状 + 差距**:
- 每次找图/找色/截图都现 `screencap`(起进程 ~150ms,`capture.ScreencapGray/RGB`),**无活帧**。偶发识别够用,高频循环会被 screencap 拖死。
- **好消息(优势)**:我们的 `FindColor/FindImage/Pixel/CmpColor` 全**无状态**(第一参传 rgb/gray buffer,见 `agent/images/color.go`、`images.go`),天生适合接活帧——有活帧喂进去即可,**识别算法一行不改**。

**成熟升级方案(高频找图/连续识别时再上)**:**官方 `android.os.SharedMemory`(API27+)+ Java `ImageReader` 连续抓帧**,fd 经桥 socket 传(SCM_RIGHTS),Go cgo `mmap` 读;Go 侧后台 reader 维护活帧 buffer,`find_*/screenshot` 改读活帧(带"没开活帧回退 screencap"兜底)+ `start_capture/stop_capture` 开关省电。**别手搓 ashmem、别用 minicap(老化+按版本配.so)、CV 不必解 H264。** 核心仍在 bin(mmap 读),不违背"核心在 bin"。API<27 用 `MemoryFile` 兜底。

**决定(用户 2026-07-23,已反转 → 现在要做):** 用户明确要"高性能找图找色 = Scope B,连活帧一起上",目标游戏级高频(30+/秒)。之前的"先不做"作废。落地按上述成熟方案(SharedMemory API27+ + ImageReader,别手搓 ashmem/别用 minicap)。⚠️仍**不许用"截图短时缓存"充数**——循环里屏在变,缓存帧会陈旧误判,是正确性 bug;活帧是"永远最新的帧"才对。分阶段:P1 匹配层(region/mask/彩色/NEON)+ 接 MCP(用现有按需 screencap 就能测);P2 活帧管线(Java ImageReader→SharedMemory→fd 过 socket→Go mmap,find_* 读活帧带 screencap 回退 + start/stop_capture 开关);P3 高频找图循环/wait-for-image。见 [[architecture-scope]]。

---

## 2026-08-14 真机实测:全原生取屏这条路是通的(不需要 Java 桥)

**背景**:用户要求投屏可调码率,并明确"理论上我们不能用 Java"。查证 + 真机验证结论如下。

**AutoGo 实锤走原生**(反编译 `libimgui.so` arm64 符号):
`anative_window_creator::detail::compat::SurfaceComposerClient::{CreateSurface, MirrorSurface,
MoveSurface, ZoomSurface, GetDisplayInfo, GetDefaultTransaction}` + `InputChannel/InputConsumer`
+ `Transaction::{setLayer,setLayerStack,setInputWindowInfo,...}`。
⚠️ 它**没有** `createDisplay/setDisplaySurface/setDisplayProjection` —— 所以 libimgui.so 是
【原生覆盖窗 + 镜像】(imgui 悬浮窗/hud/vdisplay 预览窗),**不是虚拟屏**。
`libAutoGo.so` 里 `MediaCodec/h264/video/avc/StartEncoding` 全 0,`vdisplay` 只剩 2 处包名残留 ——
和「1.16.2 关掉 H.264」对得上,这版是阉割过的,拿不到它的编码实现。
`classes.dex` 里的 `createDisplay` 命中是 `createDisplayCutout`/`mRecreateDisplayList` 子串,**误报**。

**真机验证(MI 5X / Android 8.1 / API 27 / arm64 / SELinux Enforcing / shell uid / /data/local/tmp)**:
- `dlopen("libgui.so")` + `dlopen("libbinder.so")` —— **成功**,linker namespace 不挡非系统进程
- `ProcessState::self()` → `startThreadPool()` —— 成功(**不做这步必崩**,binder 解回包要它)
- `getBuiltInDisplay(0)` → token;`getDisplayInfo()` status=0,读出 **1080x1920** 真实尺寸
- 设备 libgui 导出了全套:`createDisplay / destroyDisplay / setDisplaySurface /
  setDisplayProjection / setDisplayLayerStack / getBuiltInDisplay / getDisplayInfo /
  open|closeGlobalTransaction`。`mirrorSurface` 和 `getInternalDisplayToken` 是 10+ 才有(8.1 无)

**⚠️ 唯一的坑,也是全场最贵的那个:C 调 C++ 的 sret 寄存器。**
`sp<T>` 只有一个指针成员,但有非平凡析构 → C++ 侧按 AAPCS64 的 MEMORY class 返回,
**返回值缓冲区地址走 x8**。在 C 里写成 `void f(void *sret)` 那个指针走的是 **x0**,
x8 里是垃圾,被调方一写就 SIGSEGV(实测崩在 `ProcessState::self()+176`,fault addr 是垃圾值,
第一版还崩在 `Parcel::readStrongBinder`,同一个病因)。
**修法**:C 侧把返回值声明成 **>16 字节的结构体**(C 的 ABI 规则:>16 字节走 MEMORY),
编译器就会用 x8 传缓冲区。被调方只写头 8 字节,结构体大一点无害。
AutoGo 的 `detail::compat` 那一层干的就是这类活 —— 它的价值不在"能不能",在**跨版本 ABI 胶水**。

**结论**:全原生链路 `libgui(createDisplay/setDisplaySurface) → ANativeWindow →
AMediaCodec_createInputSurface(NDK 官方 C API,API 26+) → H.264 → cgo → Go` **成立**,
不需要 Java 桥。剩余未验证的是 AMediaCodec 那半段真出帧,以及 Android 10+/14 的签名差异
(10+ 要改用 `getInternalDisplayToken`/`getPhysicalDisplayToken`,scrcpy 到 2.3 还在修这块)。
探针源码在 scratchpad(按 [[test-scripts-isolation]] 不入库),要复现照上面重写十分钟的事。

相关:[[autogo-reference]] [[read-autogo-source-first]] [[msys-adb-path-trap]](adb pull 必须用 PowerShell)

### 2026-08-14 续:编码器那半段也验了,卡点定位到"取 producer"

**又验通的**(同一台 MI 5X / 8.1,NDK r27c,`aarch64-linux-android26-clang`,链 `-lmediandk -landroid`):
- `AMediaCodec_createEncoderByType("video/avc")` + `configure(COLOR_FormatSurface=0x7F000789)` → **0(成功)**
- `AMediaCodec_createInputSurface()` → **0,拿到有效 ANativeWindow**(`ANativeWindow_getWidth/Height` = 720x1280,
  对象头魔数 `0x5f776e64`='_wnd'、version=0xc0=192、incRef/decRef 指向 libgui —— 是个正经 ANativeWindow)

**唯一没打通的一环:把编码器的输入 Surface 转成 `sp<IGraphicBufferProducer>`**(`setDisplaySurface` 要这个)。
- 设备 libgui **导出**了 `_ZNK7android7Surface25getIGraphicBufferProducerEv`
  (注意是 **25**,`getIGraphicBufferProducer` 25 个字符,我先写 23 白跑一轮)
- 但从**纯 C** 调它稳定返回 **null**;按 x0 直返的写法直接段错误 → 说明 x8/sret 约定是对的,是**对象布局/成员偏移**对不上
- 摊开对象前 40 个字看到:0..6 = `android_native_base_t`,14..23 = 10 个 ANativeWindow 钩子函数指针(setSwapInterval/dequeueBuffer/query/perform…),
  24 之后就开始出现别的堆内容和 ASCII 属性串 —— 说明 Surface 自己的成员不在我猜的偏移上

**结论(重要):这一环不是"路不通",是"纯 C 硬接 C++ 到头了"。** 两条正解:
1. **写 C++ 兼容层**(AutoGo 的 `detail::compat` 就是干这个),由编译器处理布局/ABI;
2. **更省事:照 screenrecord 走 C++ 的 `MediaCodec::createInputSurface(sp<IGraphicBufferProducer>*)`** ——
   它**直接给 producer**,根本不经过 Surface。NDK 的 `AMediaCodec` 把 producer 包进 Surface 藏起来了,
   这正是 NDK 版本比 C++ 版本"难接虚拟屏"的原因。

**所以全原生方案的真实成本 = 一层 C++ 兼容代码**,而不是可行性风险:取屏(createDisplay/setDisplaySurface/
setDisplayProjection/setDisplayLayerStack)✅、编码(AMediaCodec)✅ 都已在真机上单独验过。

**AutoGo 那边扒到头了**:`libAutoGo.so` 里 `MediaCodec/h264/video/avc/StartEncoding/ashmem/screenShot` **全 0**,
`readImage` 是 `readImagePass`(PNG 解码)误报,autogo 包路径只剩 `autogo.binder.` —— **它这版没有任何取屏/编码代码,抄不到,只能自研**。
⚠️ 由此更正本文档上方那条"AutoGo 靠 Java 侧持续抓屏 + ashmem 活帧"的说法:**在现有产物里找不到证据**,应视为早期推断。

### 2026-08-14 最终:全原生投屏【真机跑通】,含运行时改码率

**最后一环解了。** `Surface::getIGraphicBufferProducer()`(导出符号,注意是 **25** 个字符)
从纯 C 调**稳定返回 null**;改成直接读对象成员拿到 —— **producer 在 Surface 对象偏移 192 字节处**
(= `sizeof(ANativeWindow)`,即 RefBase 子对象位置),而且它的 vtable 是
`android::hardware::graphics::bufferqueue::V1_0::utils::H2BGraphicBufferProducer`
—— **Treble 的 HIDL 包装类型**,这多半就是那个 getter 读不到的原因(8.1 起 Surface 内部持有的是 H2B 包装)。
判据要用「vtable 符号名里带 GraphicBufferProducer」,不能按地址范围猜;扫描时装 SIGSEGV+siglongjmp 兜底。
先前用 `hook_*` 函数的 dladdr 反查确认过那对象**确实是 android::Surface**(钩子全是 `Surface::hook_setSwapInterval/queueBuffer/...`)。

**真机跑通(MI 5X / 8.1 / arm64 / shell uid / SELinux Enforcing)**:
```
createDisplay -> 虚拟屏  →  setDisplaySurface(producer) + setDisplayProjection + setDisplayLayerStack
AMediaCodec(video/avc, COLOR_FormatSurface=0x7F000789) + createInputSurface
→ 9 秒 302 帧(≈33fps),SPS/PPS 1 + 关键帧 12,起始码 00 00 00 01 正常
```

**运行时改码率成功**(screenrecord 永远做不到的那件事):
`AMediaCodec_setParameters(codec, {"video-bitrate": N})` 返回 **0**,**编码器不重启、流不断**
(302 帧连续无断点)。实测分段:初始 2M → 1.18 Mbps;设 4M → **3.06 Mbps**(明显跟随)。
⚠️ 设 0.5M 那段没立刻降下来(1.40 Mbps)—— 切换瞬间我同时发了 `"request-sync"` 强制关键帧,
且码率控制本身有惯性;要精确验证得把每段拉长并分开测。**结论不受影响:参数可运行时下发且生效。**

**换掉 screenrecord 顺带解决的老问题**:①码率/分辨率随时可调 ②180 秒硬上限消失
③`request-sync` 可按需要关键帧 → [[video-static-idr-hold]] 的"静止黑屏"和"新观众等关键帧"从根上没了,
服务端 GOP 缓存那套可以简化 ④帧率可控。

**剩余工作量 = 跨版本兼容层**(不是可行性):8.1 用 `getBuiltInDisplay`,10+ 用
`getInternalDisplayToken`/`getPhysicalDisplayToken`;`mirrorSurface` 10+ 才有;
producer 的取法也要按版本分支(优先试导出 getter,失败回退到偏移扫描)。这正是 AutoGo
`anative_window_creator::detail::compat` 那一层的职责。**下一步必须在 Android 10+/14 上复跑一遍。**

### 2026-08-14 跨版本实测:8.1 通,Android 9 就断了(纯原生撑不住)

**雷电模拟器 Android 9 / API 28 / x86_64 实测**:dlopen、binder、`getDisplayInfo`(读出 2560x1440)、
`AMediaCodec` configure + `createInputSurface`(720x404)**全部照常**,但配置虚拟屏那 5 个符号
**全部 `[缺符号]`**:
```
openGlobalTransaction / closeGlobalTransaction            8.1 有 → 9 没了
setDisplaySurface / setDisplayProjection / setDisplayLayerStack(自由函数)  8.1 有 → 9 没了
```
9 上它们搬进了 `SurfaceComposerClient::Transaction` 类(`Transaction::setDisplaySurface/
setDisplayProjection/setDisplayLayerStack/apply`,共 34 个导出方法),而 **8.1 完全没有 Transaction 类**。
→ 两个版本要走**两条完全不同的路**,不是加个 if 的事。

**致命处:`Transaction` 的默认构造函数【没有导出】**(只导出了拷贝构造 `C1ERKS1_`/`C2ERKS1_`)。
意味着从 C/无头文件的原生代码里**造不出这个对象** —— 只能精确复刻它的类布局(内部有
std::unordered_map/Vector 之类),而这个布局每个 Android 大版本都可能变。
这正是 AutoGo `detail::compat` 那层的真实工作量;而且注意:**AutoGo 那层只做了覆盖窗
(createSurface/mirrorSurface),没做虚拟屏** —— 它没有替我们趟过这条路。

**结论(修正之前的乐观判断)**:
- 「纯原生投屏」在 **8.1 成立且已跑通**(含运行时改码率),但**不是写一次到处跑**:9 起就要复刻 C++ 类布局
- **编码那半段(AMediaCodec)是跨版本稳的**(官方 NDK C API),两个版本都验过 —— 这半段该走原生
- **取屏配置那半段跨版本最稳的是 Java 侧 `SurfaceControl` 反射**(scrcpy 靠它支持 5.0+),
  而且**两半必须同进程**(共享 Surface/producer),所以"原生编码 + Java 配置"的混合方案不成立
- 摆在面前的是二选一:①投入跨版本 C++ compat 层(每个大版本要对一次布局,风险持续)
  ②整条链放进已有的 utils.dex 桥(桥本就是内核一部分,随 agent 生死),H.264 走已有 socket 回 Go
- 不论选哪条,**screenrecord 都该留作兜底**,并用【能力探测】而非版本号判断来切换(国产 ROM 会魔改)

**还缺的版本覆盖**:10 / 11 / 12 / 13 / 14 全无数据(手上没设备;A14 掉线)。
10+ 还会再变一次(`getBuiltInDisplay` 移除 → `getInternalDisplayToken`/`getPhysicalDisplayToken`)。

### 2026-08-14(三)C 方案(Java 桥)真机跑通,并与 B 直接对比 —— C 赢

**先纠正一个查证结果:AutoGo 根本没有远程投屏。** 官方文档 `docs/API/vdisplay.md` 第 18 行写着:
「可以通过 **Scrcpy** 执行命令查看虚拟屏幕的实时画面:`scrcpy --display-id=虚拟屏幕ID`」。
它的 `vdisplay` 是 **多开工具**(Android 10+,在虚拟屏里跑 App 实现多应用并行),
预览只在手机本机用 imgui 覆盖窗显示;**远程看画面官方让用 scrcpy**。
上游 GitHub 包目录与我们这份克隆一致、最新版就是 1.16.2 —— **不是我们源码旧,是人家真没这功能**。
changelog 里 vdisplay 最后一次修是 1.11.07「修复安卓14+虚拟屏幕预览画面出现重影」,
但 SDK 包目录里已无 vdisplay(文档还留着)。

**C 方案探针(独立 dex,`app_process` 跑,不碰 agent)在两个版本上的结果**:

| | Android 8.1 真机 arm64(MI 5X) | Android 9 模拟器 x86_64(雷电) |
|---|---|---|
| **B 纯原生** | ✅ 302 帧/9s,调码率成功 —— 但调试 **4 轮**(符号名少数2字符、sret 走x8、producer 在偏移192是 H2B 包装) | ❌ **5 个符号全缺,直接死** |
| **C Java 桥** | ✅ 299 帧/9s(≈33fps),**一次通** | ✅ 130 帧/9s,**一次通** |
| C 的码率跟随 | 2.51 → 3.31 → 3.43(画面剧烈变化,看不清) | **1.48 → 0.25 → 1.63** ← 设 0.5M 真降下来了 |

**关键实证**:`createInputSurface()` 在 Java 侧**直接给 Surface**,`setDisplaySurface(IBinder, Surface)` 直接吃 Surface
—— B 卡了 4 轮的"从 Surface 抠 IGraphicBufferProducer"在 Java 侧**不存在这个问题**,框架自己解包。

**另一条反直觉的实证**:Android 9 上 Java 的 `SurfaceControl.openTransaction()` **还在**
(探针打印"事务路径: 8.1 全局事务"),而同一个系统的 **C++ 符号 `openGlobalTransaction` 已被删除**。
→ **Java 层 hidden API 的存活期明显长于 C++ 符号**,这是"反射比 ABI 稳"的直接证据,不是推测。

**探针里已验证的两条兼容策略**(生产直接照搬):
1. **软编必须拒绝**:`MediaCodecList` 里跳过 `OMX.google.*` / `c2.android.*`。
   雷电模拟器只有 `OMX.google.h264.encoder`,探针正确报「该回退 screenrecord」;
   真机是 `OMX.qcom.video.encoder.avc`(硬编)。
2. **尺寸对齐 16**:1080 → 1072。不对齐会 configure 失败或花屏(比只对齐 2 更保险)。
3. app_process 里**没有 Context**,所以 `DisplayManager.createVirtualDisplay` 用不了,
   必须走 `SurfaceControl.createDisplay` 反射 —— scrcpy 同理。

**结论:选 C。** 同样的能力、覆盖版本更广(Java 侧 API 18/19+ vs 原生 API 26+)、失败可 catch、
一次就通;B 留作已验证的备选。探针源码在 scratchpad(按 [[test-scripts-isolation]] 不入库)。

### 2026-08-14(四)C 方案【已实现并真机验证】

代码落地(不再是探针):

| 文件 | 作用 |
|---|---|
| `agent/utils/VideoEncoder.java`(新) | 虚拟屏(`SurfaceControl.createDisplay` 反射)+ MediaCodec 硬编 + 独立视频 socket `@autogov-video` |
| `agent/utils/Utils.java` | 新增命令 `vid.start/stop/cfg/key/state` |
| `agent/utils/build.bat` | javac 改成 @argfile 编全目录 —— **javac 在 Windows 不展开通配符**,`*.java` 会报"无效文件名" |
| `agent/capture/bridgestream.go`(新) | 实现 `VideoSource`:发 vid.start → 连视频 socket → 读 `[4字节长度][H.264]`;含转屏重开、断流置 running=false |
| `agent/capture/capture.go` | 接口加 `SetBitrate`/`RequestKeyFrame`;`NewVideoSource()` 返回 **autoSource**(每次 Start 先试桥,失败自动回退 screenrecord 并打印原因) |
| `agent/core/core.go` + `commands/capture_cmds.go` | Cmd 加 `Bitrate`/`VWidth`;新增 `video_cfg`/`video_key` 命令 |
| `server/proto/proto.go` | Cmd/ClientMsg 加 `Bitrate`/`VWidth`(omitempty → **老 agent 忽略,服务端可先上线**) |
| `server/hub/video.go` + `hub.go` | `Device.VidBitrate/VidWidth`;**`videoStartCmd()` 统一组装**(首个观众 + 重连补发两处都走它);`SetVideoCfg()`(改码率下发 video_cfg 不断流、改分辨率才 stop→start);新观众加入时发 `video_key` |
| `server/perm/actions.go` | `WSCommand["video_cfg"] = DeviceControl`(**漏登记服务端启动就 Fatalf**,这机制很好) |
| `server/webapp/src/components/VideoSettings.tsx`(新) | 「⚙ 连接设置」弹窗:码率 5 档(上限 4M)+ 画面宽度 3 档 |

**真机验证(MI 5X / 8.1,最小客户端直连桥)**:
```
vid.start -> ok 1072x1920      ← 对齐 16 生效(1080→1072)
帧#1 29B / 帧#2 24228B(关键帧)/ 帧#3 3375B,头 4 字节都是 00 00 00 01
vid.cfg 500000 -> ok           ← 运行中改码率
249 帧 / 8 秒(≈31fps),起始码正确 249/249
```

**实现期踩到的坑**:
1. `CGO_ENABLED=0` 去 vet agent 会报 `undefined: itoa` —— **假错误**,`itoa` 在 cgo 文件 motion.go 里,
   关掉 cgo 就把它排除了。验 agent 必须用真配方(NDK + CGO_ENABLED=1),而且 **CGO_LDFLAGS 要带 `-lppocr`**
   (run.bat 里那段没带,会报一堆 ppocr_* undefined)。
2. `nohup sh -c "app_process ..." &` 从 adb shell 里起桥不一定活下来;调试时前台起 + 看 `/proc/net/unix` 确认 socket。
3. 视频**必须单开 socket**:命令通道是严格一问一答+串行加锁的,推流塞不进去。

**没做的两件事(明确记下)**:
- 帧率下拉不做 —— 桥能设帧率但是【建流时】定的,运行中改不了;放个点了没反应的下拉更糟。
- FLAG_SECURE(银行/DRM)黑屏**不绕过**(用户已明确"不做")。三条方案都黑,screenrecord 也黑。
  待补:控制台加一句提示"该页面受系统保护,无法投屏(点击仍然有效)"。

## 2026-08-14 追加:默认参数定档(码率 / 宽度不给人选)

> **2026-08-16 更新:默认码率 1M → 1.5M。** 1M 实测太糊(长边 1920 上一滚就花)。拆机看
> 竞品「艾琳云控」的投屏:H.264 **6 Mbps @ 488×1080**(把 1440×3200 缩到长边 1080)—— 分辨率
> 比我们低、码率是我们 6 倍,所以清晰。UI/文字内容**码率比分辨率重要**。折中提到 1.5M(不敢直接
> 上 6M:公网/多人同看成倍放大)。三处已改:`hub/video.go defaultBitrate`(真正生效那处)、
> `capture.go VideoBitRate`(agent 兜底)、`VideoSettings.tsx`(下拉 + "(默认)"标签,加了 1.5M 档)。
> ⚠️ **生产要 1.5 生效必须重新部署服务端**(server 钉死默认值,压所有 agent 版本)。
> 【怎么读到竞品码率】`dumpsys media.metrics`(编码器 configured bitrate/宽高/mime 都在)+
> `dumpsys display`(看活着的虚拟屏 owner/名字:我们叫 `autogov-screen`,它叫 `agcap`)。
> 坑:双方采集都跑在 `android.uid.shell`(2000)—— 光看 uid 分不出谁是谁,得靠虚拟屏名字实锤。

| 项 | 值 | 为什么 |
|---|---|---|
| 码率默认 | **1.5 Mbps**(原 1M) | 一路调过来:6M(写死)→2.5M→1M→1.5M。手机 UI 大半时间静止(静止时编码器根本不出帧),码率只在滚动/转场那几秒起作用;观看端是公网/4G、可能多人同看,码率是**成倍放大**的成本。默认站"不卡"那边但 1M 太糊,提到 1.5M;要清晰的人自己调(界面 0.5~4M) |
| 默认值放哪 | **服务端** `hub.defaultBitrate` | 界面写"1.5 Mbps(默认)"这句话必须是真的,而设备上 agent 版本参差不齐(热更新逐台推),让 agent 自己定就会有机器按旧默认跑 |
| 画面宽度 | **不再给人选**,`vwidth=0` 交给设备自己算 | 一个固定宽度不可能同时适配三种屏:同一个"720 宽"在 1080x1920 上合理、1080x2400 偏大、横屏 1920x1080 只剩 720x405(字全糊)。给用户三个数字选,只是把他判断不了的问题推给他 |
| 自动怎么算 | **限长边 ≤1280**(不放大),对标 scrcpy 的 `--max-size`/minicap | 限宽在竖屏凑巧正确、横屏就崩;限长边两个朝向像素数一致,转屏时清晰度不跳变。**1280 对 1080x1920 恰好等于原来写死的 720 宽(→720x1280),已验证机型行为完全不变**,只纠正此前算错的超长屏/横屏 |

`agent.VideoWidth` 默认改成 0(0=自动);`-vwidth` 保留但只给排查用。界面上分辨率做成**只读信息**(显示设备真实屏幕 + "按手机屏幕自动"),不是灰掉的下拉 —— 灰下拉会被当成坏了。
