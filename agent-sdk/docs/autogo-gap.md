# 对标 AutoGo(autogo.cc 文档,2026-08-30 抓取)—— 差距清单(只记录,未实现)

> 依据:`https://autogo.cc/README.md`、`_sidebar.md`、`changelog.md`(至 1.17.5 / 2026-08-07)、`API/<模块>.md` 共 24 模块,原文存于会话 scratchpad/autogo-docs。
> 口径:✅ 有(签名可能不同但能力等价)· ➕ 我们多出的 · ❌ 缺 · 🚫 设计上不做。

## 一、能力 API(SDK 层)

| 模块 | AutoGo | 我们(sdk/) | 缺的 | 补法(评估) |
|---|---|---|---|---|
| **motion** | 19:像素坐标 + fingerID(0-9 多指)+ displayId;Click/LongClick/Swipe/**Swipe2(贝塞尔)**/TouchDown-Move-Up/Home/Back/Recents/**PowerDialog**/Notifications/**QuickSettings**/VolumeUp-Down/**Camera**/KeyAction/**KeyActionDown/Up** | 13 远端 + 9 快捷键:归一化坐标;Tap/TapPx/LongPress/Swipe(已带拟人曲线 ≈ Swipe2)/TouchDown-Move-Up/Pinch➕/Key/Text➕/Paste➕ | ❌ KeyDown/KeyUp(桥有 kd/ku 命令,内核一行)· ❌ PowerDialog(`input keyevent --longpress 26`)· ❌ QuickSettings(`cmd statusbar expand-settings`)· ❌ Camera(Key 27,快捷键一行)· ❌ 像素版 Swipe/LongPress · ❌ **多指 fingerID**(agent 只有 Pinch 双指,单指其余)· 🚫 displayId(不做虚拟屏) | 前 5 项都是内核/壳子几行;多指要动 agent motion(TouchDown 加 finger 参数) |
| **images** | 23:**图像对象模型 `*image.NRGBA`**(CaptureScreen/ReadFromPath/Base64/Bytes/Save/EncodeToBase64/Bytes/ToNrgba/Clip/Resize/Rotate/Grayscale/ApplyThreshold/Adaptive/Binarization)+ 找色 7(FindColor 带 **dir 0-3**)+ SetCallback(帧回调) | 14:Screencap/ScreencapRegion(JPEG 字节)+ 找色 7(无 dir)+ FindImage 系 5 + WaitImage➕ | ❌ 整套图像对象与处理函数(13 个)· ❌ FindColor dir(agent 内部 `_dir` 本来就忽略)· ❌ SetCallback | 图像对象+处理可**纯 Go 写在壳子共享文件**(标准库 image/png/jpeg,不进 .so);Capture 需内核补一个出 PNG 的远端;dir 要改 agent images |
| **opencv** | FindImage(区域, tpl, **isGray, isTransparent**, sim)/FindImageFromImage/**FindImageAll** + 412 个 Mat/OpenCV 方法透出 | FindImage/FindImageRegion/FindImageScaled➕/FindImageFile➕/WaitImage➕(在 images 包) | ❌ FindImageAll · ❌ FindImageFromImage(对图片对象找)· ❌ 透明模板 · ❌ 整套 OpenCV 绑定 | FindImageAll 可在内核用"命中后抹黑再找"循环实现(不改 C);FromImage 内核收 PNG 字节即可;透明模板要改 match.cpp;OpenCV 全绑定 = 大工程,看需求 |
| **ppocr** | 实例式 `New("v2"/"v5")`;Ocr(区域, **colorStr 文字颜色过滤**)/OcrFromImage/Base64/Path/Close | 包级 Load(dir)/Loaded/Screen/Region/FindText➕/WaitText➕/Close | ❌ 从图片对象/文件/base64 识别 · ❌ colorStr 颜色过滤 · ❌ v2 模型 | FromImage/File 内核解码 PNG/JPEG→RGB 即可;颜色过滤 = 先按色二值化再喂模型(壳子图像处理有了就顺手) |
| **yolo** | New(version v5/v8, cpuThreads, param, bin, labels csv);Detect(**区域**)/DetectFromImage/Base64/Path/Close | New(param,bin,labels,size,conf,nms)/Detect(整屏)/Close | ❌ 区域检测 · ❌ 从图片/文件检测 · ❌ v5 | 都是内核裁剪/解码几行 |
| **dotocr** | 9:点阵字库 OCR(SetDict/Ocr/FindStr…) | 无 | ❌ 整个模块 | 游戏/特殊字体场景才用;PP-OCR 已覆盖常规文字;暂缓 |
| **uiacc** | 选择器 47(含 DescStartsWith/IdStartsWith/ClassNameContains/StartsWith/PackageName ×5/**DrawingOrder/MultiLine/Dismissable/ContextClickable/Visible**)+ UiObject 45(动作 16 + Get 系 29)+ `Click(text)` + Release | 选择器 43 + FindOne/FindAll/WaitFor/Exists/Click/LongClick/SetText/Scroll;Node 字段直读 + 动作 11;Copy/Cut/Paste/SetSelection | ❌ 字符串选择器 8 个(可内核后过滤,不改 agent)· ❌ 状态选择器 5 个(DrawingOrder/MultiLine/Dismissable/ContextClickable/Visible:utils.dex 的 ui.dump 没输出这些属性,要改 Utils.java)· ❌ UiObject 的 Select/ClearSelect/Show/SetVisibleToUser(桥无对应 action)· ❌ GetParent/GetChild/GetChildren 节点方法(我们是 ParentOf/ChildrenOf(nodes,n) 函数式)· ❌ Click(text) 一行便捷 | 8 个字符串选择器 + ClickText 立刻能补;其余要动 Utils.java(agent) |
| **app** | 26 | 21 + Version/List(filter) | ❌ SelfPackage(二进制形态无包名,APK 壳才有)· ❌ GetIcon · ❌ EditFile(am ACTION_EDIT 一行)· ❌ EnableAccessibility/DisableAccessibility(settings put secure,需解析服务组件名) | EditFile 立刻;Accessibility best-effort 可做;GetIcon 要 aapt 或 PackageManager(桥) |
| **device** | 32 + 17 个 Build 常量(Brand/Model/SdkInt/Release/Fingerprint…);GetDisplayInfo 四合一;音量按流命名 9 个;SetBatteryStatus/SetBatteryLevel;KeepScreenOn;GetWlanMac;Notification 带 Id/Tag | 30(GetVolume/SetVolume 按 stream 参数;Density/Rotation/CurrentSize/Model/Serial/AndroidVersion/Foreground/SetBrightness➕) | ❌ Build 常量系(getprop 一个远端 + 壳子包装)· ❌ SetBattery/ResetBattery(agent 有,没透出)· ❌ 命名音量/KeepScreenOn/DisplayInfo(壳子纯 Go 包装)· ❌ GetWlanMac(以太网)· ❌ 通知 Id/Tag | 除 WlanMac/通知字段外都是壳子或内核几行 |
| **files** | 22 | 19 + Path/ResDir/ClearDir➕ | ❌ IsEmptyDir / Create / AppendBytes | 内核 os 直写,3 行 |
| **storages** | 6 | 6 | — | 平 |
| **https** | 3 | 4(Download➕) | — | 平 |
| **ime** | 5;APK 壳内置"脚本输入法" `SetCurrentIME("")` | 7(GetCurrentIME/PasteText➕) | ❌ 内置脚本输入法(我们用 ADBKeyboard,agent 已集成但壳子未单独透出) | 待 APK 壳 |
| **media** | ScanFile/**PlayMP3**/**SendSMS** | ScanFile | ❌ PlayMP3(后台播放要框架 MediaPlayer,桥可加)· ❌ SendSMS(SmsManager,桥可加) | 都要给 Utils.java 加命令 |
| **system** | GetPid/GetMemoryUsage/GetCpuUsage/**RestartSelf**/**SetBootStart** | Pid/MemKB/CpuUsage/Shell/ShellTimeout➕ | ❌ RestartSelf(脚本自重启:exec 自身)· ❌ SetBootStart(开机自启:Magisk/APK 的事) | RestartSelf 壳子纯 Go 可做;BootStart 待 APK/Magisk 方案 |
| **utils** | Shell/**Toast**/**Alert**/**InputAlert**/Sleep/Random/LogI/LogE/转换 6 | Sleep/SleepRange/Random/Log/LogI/LogE/Exit/转换 6/Sprintf(Shell 在 system) | ❌ Toast(要框架 UI:桥加 `ui.toast` 或 APK 壳)· ❌ Alert/InputAlert(AutoGo 也注明 A15+ 仅 APK 模式) | 待 APK 壳 / 桥扩展 |
| **rhino** | JS Eval(引擎在 APK 壳 com.auto.go) | 无 | 🚫 不做 JS;开发者"快速调试"若做走 yaegi(见二) | — |
| **plugin** | LoadApk/NewInstance/Call…(JNI 调外部 APK 类) | 无 | ❌ | 需求出现再议 |
| **apkctl** | Eval(壳内 JS 造原生 UI)/SetCallback/RegEvent(暂停/恢复/停止事件) | 无 | ❌ 整个 APK 外壳控制面 | 依赖"脚本 APK 壳"(见二) |
| **imgui** | 悬浮 UI 绘制(libimgui.so) | 无 | ❌ | 依赖 APK 壳/悬浮窗权限 |
| **console** / **hud** | 悬浮日志窗 / HUD 多色文本(多实例、位置尺寸颜色) | 无(agent 日志走 agent.log + 控制台) | ❌ | 记忆 on-device-log-ui-todo;依赖悬浮窗 |
| **vdisplay** | 虚拟屏创建/LaunchApp/预览窗/触摸回调(A10+) | 无 | 🚫 架构定档不做虚拟屏(一机一实例) | — |

**统计**:AutoGo 安卓 24 模块;我们 13 包覆盖其中 13 个的主体,148 远端 API + 纯 Go 工具。**纯壳子/内核几行就能补的约 35 个**(motion 5、images 图像模型 13、opencv 2、ocr 2、yolo 2、uiacc 9、app 1、device 6、files 3);**要动 agent(Utils.java/motion)的**:多指、uiacc 5 个状态选择器与 4 个动作、Toast、PlayMP3/SendSMS、FindColor dir、透明模板;**依赖 APK 壳的**:apkctl/imgui/console/hud/Alert/脚本输入法/SelfPackage/开机自启;**不做**:vdisplay、rhino。

## 二、产品/工具链层

| 能力 | AutoGo | 我们 | 差距 |
|---|---|---|---|
| CLI | `ag`:init -t android/ios · build -t abi/apk/ipa/deb [-e 嵌so] [-g 混淆] · run [-s dev] [-d 快速调试] · stop · deploy · push · connect · nodeserve · version;242MB 内嵌 go/ndk/jdk/apksigner/garble | `tools/agov-build.ps1` + `sokernel/build.ps1`(build/deploy/run 三步真机通) | ❌ Go 版 CLI(init/stop/push/connect/devices/doctor/version/update 未有)· ❌ 工具链自动下载 |
| IDE 插件 | JetBrains(F7 运行/F8 停止/初始化项目/检查更新/节点助手/其他设置);插件零逻辑全调 ag | 无 | ❌ |
| 快速调试 | `-d`:源码 zip 推手机,端上 **Go 解释器 libgoeval**(yaegi,Go1.25)直跑,不编译;三方包/cgo 包自动重编解释器 | 无(每次 NDK 编译 ~10s) | ❌;若做走 yaegi 轨(记忆 user-programmability) |
| APK 打包/外壳 | build -t apk;Android.toml(包名/应用名/悬浮球开关);壳=悬浮球(暂停黄色)/暂停恢复停止/日志页/开机自启/远程调试/冷启动 HTTP 8989 传参(os.Args)/root 用 libsu/shizuku 激活 | AutoAgent 壳只服务云控 agent,不打用户脚本 | ❌ 脚本 APK 壳整套 |
| 激活(免 root) | root / shizuku / **安卓 13+ 网络 adb 自助配对,一次后免手动** | activate.bat(电脑 adb 起一次拿 shell uid,detached)+ 无线激活通知 RemoteInput(半成品) | ❌ 手机端自助激活(无线调试配对) |
| 代码混淆 | -g garble(需 go1.26) | 无 | ❌(garble 接进 build 即可) |
| 节点助手 | `ag nodeserve` 127.0.0.1:8801 网页看控件树 | 控制台已有控件树叠层(云控侧) | ❌ 开发者本地版 |
| 日志 | 插件 Console 窗 + APK 模式落 /sdcard/logs/包名.log | agov run 跟 stdout | ❌ 落盘/滚动 |
| iOS | 全线(巨魔/TrollStore,20 模块,ipa/deb) | 无设备,搁置(记忆 ios-agent-plan) | ❌ |
| 多屏 displayId | 全 API 带 displayId,配 vdisplay | 无 | 🚫 |
| 文档站 | docsify(autogo.cc),每模块一页 + changelog | 代码内 go doc;无站 | ❌ 文档站(可从 go doc 生成) |

## 三、我们多出来的(AutoGo 没有)
云控整套(server/hub/WebRTC 投屏/MCP 79 工具/brain/flow 回放/多租户)· motion.Pinch/Text/Paste · images.WaitImage/FindImageScaled/FindImageFile · ocr.FindText/WaitText · https.Download · device.SetBrightness/Rotation/Density/CurrentSize/Foreground · app.List(filter) · files.ClearDir/ListDir 带大小 · ime.GetCurrentIME/PasteText · utils.SleepRange/Sprintf/Exit · 归一化坐标(跨分辨率) · 桥不可用自动回退链。

## 四、建议顺序(待拍板)
1. 一、里"壳子/内核几行"的 ~35 个 → 半天;
2. agov CLI 落 Go(把两个 .ps1 搬进 cmd/*)+ garble → 1-2 天;
3. 要动 agent 的(多指 / 5 个状态选择器 / Toast / PlayMP3 / SendSMS)→ 需拍板"agent 可以为 SDK 加桥命令吗";
4. 脚本 APK 壳(悬浮球/暂停停止/日志/自启)→ 决定了 apkctl/console/hud/Alert 一整片;
5. 快速调试解释器、IDE 插件、节点助手、文档站 → 开发者体验层,按有没有外部开发者定。
