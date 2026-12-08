# iOS 源码构建和验收

Android 和 iOS 的构建、资源处理、签名、IPA 打包及设备启动统一由 `tools/agov` 的 Go CLI 执行，不依赖 Python。`agov ios package` 打包当前项目，`agov ios host` 构建手机宿主；保留的 `tools/build_ios_app.ps1` 仅用于引导编译并调用同一 Go CLI。便携版由 `agov kit package` 构建并验证包内的 Android、iOS 编译链路。

命令、源码入口、缓存、源码推送兼容层及验证记录见 [Go CLI 维护说明](../tools/GO-CLI.md)。

2026-12-07 的真实设备结果见 [IDE 真机测试记录](IDE-device-test-20261207.md)：独立窗口已显示，微信实际交互和 SDK 截图尚未通过，不应把编译通过视为这些能力可用。

2026-12-08 补齐默认场景初始化后，已验证经授权重启的系统计算器副屏画面、AX、真实点击/滑动及隐藏取帧；范围和剩余问题见 [原生副屏初始化修复记录](VDISPLAY-initialization-fix-20261208.md)。此结果不替代微信无重启接管验收。

## UIKit 手机宿主与 IDE

手机宿主界面源码为 `runtime/app/host_ui.h` 和 `host_ui.m`，由 `main.m` 组装。页面采用原生 UIKit 的 `UITabBarController`、`UINavigationController`、`UITableViewController`、`UISearchController` 和 `UITextView`。不依赖网页渲染。

- 运行页显示设备、宿主版本、连接状态和脚本进程，提供启动上传项目、停止与运行内置脚本。
- 日志页读取实际脚本输出，支持分享。
- App 选择页通过 SDK 获取安装列表，按名称或 Bundle ID 搜索，再请求独立副屏预览。该操作会替换当前测试脚本，不承诺保留目标 App 页面。
- 验收构建增加 SDK 验收页，保留逐包测试、结果清单与分享报告。未测试、跳过与失败分别记录。

Windows 端用自有 `tools/agov/ios_native.go` 构建程序、`ios_device.go` 通过 go-ios 建立 USB 通道。项目 `sdk` 仍是公开声明，构建时使用私有 modfile 指向 `ios/sdk`，不会把原生实现复制进项目。`ios/examples/ios-app/devserver_ios.go` 为已认证的上传、运行、日志及预览提供宿主内部协议，不增加 SDK 对外 API。

手机打开宿主后启动独立控制进程，切换前台 App 不依赖普通 App 的后台存活时间。上传程序保留 `.app` 目录和 `Info.plist`，避免独立 UIKit 进程因 Bundle 元数据缺失而中止。手机运行仍需相应系统权限；UIKit 页面和编译通过不代表所有跨 App 能力均已验收。

`agov ios init` 创建 iOS 项目标识、公开 SDK 壳子及 `resources/META-INF/ios.toml`。旧项目执行 `agov ios sdk` 可补建缺失配置，已有配置保留。`source` 和 `run` 使用同一个自有编译与上传链路；`usb` 使用 go-ios 转发，不调用 iproxy。多部 iPhone 同时连接时必须指定 UDID。

自有 IPA 打包支持应用名称、标识、PNG 图标和自动运行。图标从 180～4096 像素的正方形 PNG 生成四种原生尺寸并移除透明通道。普通文件打包到 App 的 `resources/`；SDK 支持的文本、图像和 `.rc` 内容合成为项目私有快照，在用户代码前加载，避免修改共享 SDK 资源。快照中的同名条目由目录内独立文件覆盖。

当前仍未提供自有 iOS DAP、DEB 打包及代码混淆；请求这些能力会明确报错，不会回退执行 AutoGo 编译器。模拟器的 UIKit 交互脚本已更新验收页入口，需要在 macOS 的 CI 中执行；Windows 静态编译不等同于通过该交互验收。

工作目录为 v3 仓库根目录。Go 业务包在 `ios/sdk`，Go 宿主入口在 `ios/runtime`，Metal 和 ImGui 后端在 `ios/imgui`，PPOCR 和 YOLO 的原生源码在 `ios/native/vision`。发布版对照文件在 `third_party/autogo-reference/ios-2.0.4`。

关于微信副屏、场景取帧和触摸路由，见 [AutoGo 2.0.9 iOS 副屏实现对照](vdisplay-autogo-2.0.9.md)。

## Windows 构建

安装 Go、Git、CMake、Ninja，准备包含 iPhoneOS SDK、Clang、llvm-ar 和 ld64.lld 的 OpenIDEA 工具链，然后运行：

```powershell
./tools/check_ios.ps1 -ToolchainRoot 'D:/Program Files/OpenIDEA'
```

CMake 或 Ninja 不在 PATH 时，通过 `-CMake`、`-Ninja` 指定可执行文件。首次构建会下载固定提交的 OpenCV 4.10.0 和 NCNN 20260526。可以用 `-OpenCVBuildRoot` 和 `-NcnnBuildRoot` 指定各自的源码检出及增量构建目录。本地修改依赖源码后可以重新运行。产物在 `out/ios`。

检查分两层。脚本先交叉编译 Go SDK 包，再把 display、avc、imgui、vdisplay 和 vision 示例分别链接为 iOS ARM64 可执行文件，检查原生符号。运行 framebuffer 和副屏帧序列的主机侧回归测试：

```powershell
go -C ios/sdk test ./internal/framebuffer ./internal/vdisplayhost
```

## iOS 2.0.9 的屏幕参数与截图缓存

触摸和截图接口（如 `motion.Click`、`images.CaptureScreen`）可省略最后的 displayId，默认操作主屏。副屏传入创建得到的 ID。`device.GetDisplayInfo()`、`motion.Home()`、`Recents()`、`VolumeUp()` 和 `VolumeDown()` 使用主屏签名。`GetDisplayInfo()` 的四个返回值都是 int，第三项是取整的屏幕比例。`vdisplay.Create(width,height,dpi)` 采用双平台签名，iOS 宿主只使用像素宽高。

同一屏幕成功采集后的 15 毫秒内可复用内部帧；读取缓存不会延长窗口。公开截图返回独立像素。副屏销毁、场景失效和连接断开会撤销对应缓存。当前主屏后端没有提供已验证的 dirty 计数，因此在复用窗口之外会重新取帧。

副屏的 `GetDisplayInfo(id)` 从已登记的创建尺寸返回宽、高、比例 3、旋转 0。销毁或断开后返回四个零。这个比例用于 SDK 查询；宿主布局、预览缩放和触摸坐标继续按各自实际尺寸处理。

`CaptureVirtualScreen` 先查询目标及真实源比例，比例为 3 且本进程宿主提供直接渲染时，将该源绘制到 Go 所有的像素缓冲区，随后复查源标识。源变化返回 -5，目标元数据不完整返回 -2，目标不可用或不支持直接渲染返回 -1。`HasSource` 取自宿主返回的非零源标识。仅当直接取帧返回 -1 且有源时，images 走独立的 `capture-now`/AGVF 宿主快照路径。跨进程客户端没有本地渲染器。

## 视觉处理

OpenCV 构建 core、imgproc 和 imgcodecs，包含 JPEG、PNG 等编解码；本配置关闭 TIFF、WebP、OpenEXR 和 JPEG 2000。NCNN 使用 CPU 后端。YOLO v5/v8 的后处理和 PPOCR v2/v5 的检测识别复用项目 v2 的 C++ 实现。算法权重属于运行资源，打包时将 `ios/resources/models` 复制为 App bundle 根目录的 `models`。YOLO 从调用者提供的 param、bin 和标签文件加载。vision 示例的可选命令行参数依次为模型版本、param 路径、bin 路径、标签文件路径。

## 虚拟屏

应用通过 `vdisplay.Create`、`LaunchApp` 和预览方法向宿主请求操作。原生宿主通过 `AGInstallVirtualDisplayHost` 注册请求接收方，通过 `AGDeliverPreviewTouch` 和 `AGDeliverVirtualFrame` 交付事件。截图核对请求回执与像素的 displayId、连接代次和序号。请求不到目标副屏时返回失败。

App 壳在启动时注册进程内宿主。每个 displayId 对应独立的 UIView 内容、源像素尺寸、预览和取帧序号。示例用当前 App 的 bundle ID 打开宿主提供的日志页面。预览画在主界面，取帧只渲染源视图。该实现的作用域是宿主拥有的 UIKit 内容。系统级副屏、其他 App 的场景和系统悬浮窗仍待实现。单独运行命令行脚本时需要另外注册宿主。

在仓库根目录执行 `./tools/build_ios_app.ps1` 会从 `ios/examples/ios-app` 和 `ios/sdk` 编译 Go 静态归档，链接 UIKit 与 JavaScriptCore，生成 `out/ios/AGScript-unsigned.ipa`。传 `-Archive` 可以替换 Go 归档。App 壳里的 Eval 按 contextID 保留 JSContext，支持 print 和 go.send，脚本返回后释放上下文。scriptUi 可以打开、清空和关闭当前上下文的页面。动态调用的类型范围见下文。独立脚本继续使用原有 appctl 传输。


### 2.0.4 宿主协议对照

本地 arm64 的 `agoverlayd` 在 0x100017f00 写出 40 字节 AGVF/1 头部，0x100016b38 将消息体长度转为大端并先发送四字节长度。图像头中的字段依次为 magic、版本、displayId、宽、高、stride、固定值 1、64 位序号和事件种类。0x100018b84 的失效帧带零尺寸。v3 的 `ios/runtime/app/frame_format.h` 描述该布局，`frame_pipe.m` 使用应用内私有 Unix socketpair 传帧。后台控制请求走独立的 Unix socketpair，使用 v3 的请求号和 JSON 请求/回执；UIKit 主线程本地调用直接分派以避免等待自身。此控制格式未与原版守护进程互通验证。跨进程模式使用下面的 v3 App Group 握手；系统级宿主和其他 App 场景托管仍缺实现。

脚本 UI 的 JS 上下文按 contextID 保存。桥接覆盖随包示例使用的 UIView、UILabel、UIButton、UITextField、UITextView、UIFont、UIColor 和图层样式，支持几何参数、按钮事件及对象引用计数。独立脚本连接按连接与消息号匹配回执。控制连接超时后关闭，下一次请求重新连接。已发出的命令不会自动重放。

可信项目脚本可通过 `objc.class` 查询当前进程已加载的 Objective-C 类。例如 `objc.call(objc.class("NSDate"), "timeIntervalSinceReferenceDate")` 直接返回秒数。`objc.call` 对原有控件保留专门适配，其他方法按运行时签名分派，支持对象、Class、SEL、数值、CGPoint、CGSize、CGRect、NSRange 和 UIEdgeInsets。指针、通用 block、可变参数和任意 alloc/init 组合不在通用桥的兼容范围内。此接口授予脚本宿主进程内的原生调用能力，仅适用于可信代码。

构建器按原生加载路径将两套 OCR 的检测和识别权重、参数及 v2 字典写入 IPA。v5 字典在原生识别库中。示例在打开副屏前调用两次 `ppocr.New`，静态链接会检查原生 OCR 入口。

默认壳在进程内运行 Go，后台和前台切换触发脚本通知。若部署环境允许 App 创建自己的子进程，可执行 `./tools/build_ios_app.ps1 -SuperviseScript` 构建独立进程版。该壳保持 UIKit 在父进程，子进程执行脚本并通过独立通道请求 Eval、副屏和接收事件。导航栏提供暂停、恢复和停止。暂停和停止等待脚本回执，恢复先解冻再发通知。等待回执超时放弃操作。系统拒绝创建子进程时，运行按钮显示系统错误。普通签名设备上的进程启动权限仍需真机确认。

### 分开构建宿主与客户端

```powershell
./tools/build_ios_app.ps1 -AppGroup group.dev.gomaton.test -DisplayRole host
./tools/build_ios_app.ps1 -AppGroup group.dev.gomaton.test -DisplayRole client
```

两份未签名 IPA 分别在 `out/ios/group-host` 和 `out/ios/group-client`。构建器为每个角色生成 App Group entitlement 文件。组名是构建示例，设备部署时需换成两个 App 的签名和描述文件实际获准的同一组。宿主 bundle ID 是 `dev.gomaton.script`，客户端为 `dev.gomaton.script.client`。无组名构建沿用进程内模式。

宿主在共享容器创建 Unix 控制套接字。连接两端检查内核提供的同一有效 UID 和有效对端 PID，并用宿主本次启动的随机密钥、双向挑战和角色区分的 HMAC 校验组成员。宿主通过已认证连接交付媒体文件描述符。媒体传送 AGVF 图像和 v3 的 AGVT 预览触摸消息。每条连接有独立的 displayId 空间，关闭连接时宿主清理这条连接的画面、预览和刷新任务。共享组内的成员是信任边界，此协议不鉴别具体 bundle ID。

当前宿主是普通 UIKit App。静态构建无法验证 iOS 调度、签名授权、锁屏或进入后台后的可用性。宿主挂起期间无法持续处理请求；客户端的控制请求超时会断开，已发送操作的结果可能未知。该模式不提供常驻系统服务或接管第三方 App。

截图生命周期对照 2.0.4 的 `rawFrameForgetDisplay` 和 `deliverRawFrame`。销毁前会撤销本地等待者，旧回调不会覆盖复用 ID 的新请求。原生 RGBA 回调可带行填充，交给 Go 调用方的是去掉填充的独立图像。AGVF/1 的线上像素帧仍采用紧密排列。宿主收到 `input-text` 时只向指定副屏内点击选中的可编辑 UITextField 或 UITextView 发送文字；没有可编辑目标时返回失败。

### 配套 App 预览已经打开的页面

组宿主点击「打开并共享日志页面」，可以先在页面上点几次计数按钮。组客户端运行示例后，`LaunchApp("dev.gomaton.script")` 绑定宿主明确共享、仍挂在窗口上的控制器。`ShowPreviewWindow()` 在客户端窗口显示它，客户端点击计数按钮和滑动日志会经组连接送回同一个源页面。不改变源视图的父子关系和尺寸。下拉关闭共享页面后停止提供其内容。销毁副屏或断开连接时移除客户端预览。

预览独立拉取最长边 640 像素的 JPEG，成功回包后至少间隔 150 毫秒再取下一帧；SDK 截图继续使用原尺寸的 AGVF 通道。两个进程都需要获得系统调度。首次真机验证建议使用可同时显示两个 App 的 iPad 窗口。iPhone 切换前后台可能挂起源 App，静态编译不能验证后台连续取帧。
