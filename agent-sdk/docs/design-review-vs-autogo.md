# 设计评审:我们(方案 v4,c-shared)vs AutoGo 真身(源码实证,2026-08-30)

## 1. AutoGo 脚本二进制到底怎么跑(AutoGo-src/utils/java.go、images/images.go)
```
用户 main.go + 真 Go SDK 源码(GitHub 公开)+ cgo 静态链 libAutoGo.a(76KB C:shell/shmem)+ 动态链 opencv/ncnn/yolo/ppocr .so
   │  单 Go 运行时,NDK 编成一个二进制
   ▼ utils.init():
   │  DialUnix("@ags.socket") 连不上 → pkill com.ags.Main → 释放内嵌 ags.dex → app_process 起 com.ags.Main → 重连(最多 7.5s)
   │  CallJavaMethod("js", "_utils|<utils.js>") 注入 JS 工具 → 拿分辨率 → shmem_init((w+40)*(h+40)*4) 映射 ashmem
   ▼ 之后每个能力:
   │  motion.Click      → utils.Send("d|x|y|f")            纯文本命令过 socket,Java 侧 injectInputEvent
   │  uiacc.*           → am broadcast refreshNode + rhino.Eval(JS) → Java 侧无障碍/UiAutomation
   │  images.*          → images.init() 发 "screenShotInit",goroutine 每 10ms shmem_read 最新帧 → capimg(*image.NRGBA)常驻
   │                      Pixel/FindColor/CaptureScreen = 读内存;CaptureScreen 拷一份子图给用户
   │  opencv/ppocr/yolo → 脚本进程内 cgo 直调 .so(拿 capimg 的像素)
   │  utils.Shell       → libAutoGo.a 的 C shell()
```
要点:**Java 助手 = 每个脚本自己起的**(和我们 utils.dex 桥一模一样,包括 pkill 旧的);**Go 层是薄胶水**;**帧在共享内存里常驻**;**重活(OpenCV/ncnn)在脚本进程内**。

## 2. 我们现在(方案 v4)
```
用户 main.go + binding(生成的 cgo 绑定)──cgo──▶ libagov.so(Go c-shared,第二个 Go 运行时)
                                                  │ JSON 分发 → k_<pkg>.go → agent 能力包
                                                  │ agent/motion 起 utils.dex 桥(同 AutoGo)
                                                  │ agent/capture:每次调用 exec /system/bin/screencap + PNG 解码
                                                  └ images/ppocr/yolo cgo 在 .so 内
```

## 3. 逐项对照

| 维度 | AutoGo | 我们 v4 | 判定 |
|---|---|---|---|
| Go 运行时 | 1 个;SDK 是真源码直接编入;函数直调 | 2 个;每调 JSON 编组 + cgo 跨界 | ❌ 我们复杂且官方不支持(真机测过能跑) |
| 帧源 | Java 持续截屏 → ashmem;Go 10ms 轮询,帧常驻内存;Pixel ns 级、FindColor ms 级 | 每调 exec screencap + 解码 ≈ 0.5–1s(真机日志) | ❌ **性能主差距,100 倍量级** |
| 富类型 | `*image.NRGBA` 直接给用户,零编组;图像处理 13 个函数 | JPEG 字节过 JSON base64;无图像对象 | ❌ |
| Java 助手 | 脚本自起 ags.dex,pkill 旧的;UiAutomation 单槽位同样会抢 | 同(utils.dex 桥,agent 代码) | ➖ 一样,含同样的同机冲突 |
| 注入 | socket 文本命令 → injectInputEvent | socket 帧化命令 → injectInputEvent;回退 /dev/input、input | ✅ 我们回退链更全 |
| 控件树 | am broadcast + rhino JS(三跳) | 桥 ui.dump(UiAutomation)直取 + 回退 uiautomator | ✅ 我们少一跳 |
| 重活(OpenCV/ncnn) | 脚本进程内 cgo(所以必须 NDK) | .so 内 cgo(用户二进制因链 .so 也必须 NDK) | ➖ 都要 NDK |
| 闭源模型 | Go 公开;值钱在 ags.dex(Java)+ libAutoGo.a(C)+ JS + libgoeval | 值钱在 Go(.so) | ⚠️ 我们为"藏 Go"付出了运行时架构代价 |
| 坐标 | 全像素 | motion 归一化、images/uiacc 像素 | ❌ 混用,迁移用户有摩擦 |
| 帧一致性 | 同一帧上多次找色 | Pixel、FindColor 各自截一帧,可能不是同一画面 | ❌ |
| ppocr/yolo | 实例式 + 区域 + 从图片识别 + 颜色过滤 | 包级/句柄式,整屏 | ❌ 缺区域/图片入口 |
| 错误模型 | 多数返回 bool/零值 | 一半 error 一半 bool + 日志 | ➖ |
| 日志 | 一条 stdout + 插件 Console | 两个运行时两种前缀混在 stdout | ❌ |
| 开发闭环 | ag CLI + JetBrains 插件 + 端上解释器快速调试 | 两个 .ps1 | ❌ |

## 4. 我们实现里"感觉不对"的地方(自检)
1. **.so 里复制了一整套运行时,却没有常驻帧**——它起桥、探注入器、每次截屏,活得像个"一次性 agent",慢且和真 agent 抢槽位。
2. **JSON 过 C 边界**本身不慢(µs),但堵死了富类型:用户永远拿不到帧的像素,只能拿 JPEG。
3. **归一化 vs 像素混用**:uiacc.Node 给像素中心,motion.Tap 要归一化,用户要自己 `/device.Size()`——我们已经加 TapPx 打补丁,说明设计别扭。
4. **motion.Init() 语义空**(初始化其实在首次任何调用时发生)。
5. **Selector.Click 两条路语义不同**(单条件走 performAction,多条件走点中心),同一个 API 行为看条件数变。
6. **旋转/横屏未处理**(screenW/H 固定于启动)。
7. **每个脚本进程 = 一套桥 + 一套注入器 + 一套模型**(OCR/YOLO 模型每脚本各加载一次)。

## 5. 三条路(供拍板)

### A. 保留 v4,只补帧源 + 原始字节通道
- 内核里常驻帧(桥 UtilsGrabFrame / 虚拟屏 ImageReader+SharedMemory,10–30ms 一帧),N ms 内多次调用共用;C 边界加 raw 字节出口给 `images.Capture()` 出 RGBA。
- 优点:改动最小,"Go 源码不出门"不变。
- 缺点:双运行时、JSON、两套日志、每脚本一套运行时 全部保留;富类型仍要拷 8MB/帧过边界(memcpy ms 级,可接受)。

### B. 照 AutoGo:单运行时,SDK 真 Go 源随 SDK 走(或构建时临时目录 + garble)
- binding 与 sokernel 合并成"真 SDK":用户代码 + 我们的 Go 能力源 + cgo 一起 NDK 编成一个二进制;帧走 ashmem/SharedMemory 常驻。
- 优点:AutoGo 同款性能与简单度;`*image.NRGBA` 零编组;一套日志/GC。
- 缺点:Go 能力源在用户机构建期落盘(AutoGo 干脆公开;我们可 garble、可云编译);每脚本仍自起桥;仍需 NDK。

### C. 常驻运行时 + 纯 Go 客户端(⚠️ 之前被否的"IPC 客户端",但 AutoGo 真身恰恰就是 IPC:motion/uiacc/截屏全走 @ags.socket)
- 设备上一个常驻运行时(= agent 加 `--local` 本地 socket 传输;云控与本地共用一份桥/注入器/模型),脚本是**零 cgo 的纯 Go 客户端**:命令走 unix socket(≈50–100µs/次,与现在 JSON 同量级),帧走共享内存(Go `x/sys/unix` mmap 即可,不需 C);找图/OCR/YOLO 在运行时进程算(帧本来就在那儿,只传模板和结果)。
- 优点:**用户 `GOOS=android go build` 直接交叉,不要 NDK**(AutoGo 做不到);Go 真身完全不给用户(客户端是薄壳,真身在 agent 二进制);单运行时;一个进程服务多脚本,不再抢 UiAutomation;云控与脚本天然共存(同机交接问题消失);OCR/YOLO 模型只加载一份。
- 缺点:要给 agent 加 local transport + 帧共享 + 分发表(与 integration/ 早先的骨架一致);脚本离了运行时跑不起来(AutoGo 离了 ags.dex 也一样);像素级本地算子(Pixel/FindColor)需要客户端拿到共享帧——纯 Go mmap 可做。

### 建议
- 追求高性能 + 闭源 + 已有 agent 三个约束下,**C 最贴合**;B 是"最像 AutoGo";A 是"止血"。
- 无论选哪条,**帧源(常驻 + 共享内存)都是第一刀**,它决定了 100 倍那一档;JSON/双运行时只决定 µs 那一档。
- 坐标统一为像素(归一化留给云控协议)、图像对象模型、区域识别入口,这些 API 层修正三条路都需要,可先定。
