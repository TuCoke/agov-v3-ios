# AutoGo 第三方代码与技术参考清单

核对日期为 2026-12-07。本文记录本机发布包、提取源码与二进制中的证据，供 v3 后续源码开发使用。确认某个库出现，需要源码、链接或构建依赖依据。相同 API 和相同机制只能支持技术路线判断，具体源码来源仍需逐文件比较。

## 样本范围与版本

| 样本 | 位置 | 本次核对内容 |
| --- | --- | --- |
| AutoGo 2.0.9 Windows 更新包 | D:/work/AutoGo_2.0.9_更新包_Windows/files/autogo/bin/autogo.exe | Go build info 中的 CLI 依赖 |
| 本地 Android SDK 提取件 | third_party/autogo-reference/android/sdk/AutoGo | Go 导入、Cgo 头文件和版权 |
| AutoGo 2.0.4 Android Java 反编译件 | android/reference/autogo-2.0.4/sources | 包名、导入、调用点 |
| AutoGo 2.0.4 iOS SDK 提取件 | third_party/autogo-reference/ios-2.0.4/sdk/AutoGo | go.mod、Cgo 链接和许可证 |
| AutoGo 2.0.4 iOS 原生宿主 | third_party/autogo-reference/ios-2.0.4/sdk/shell/AutoGoRunner.app/agoverlayd | 框架路径、ObjC 类名、selector、权限字符串 |

各版本分别记账。2.0.4 的类名和库不能直接当作 2.0.9 已逐项确认的依赖。目录中的 Go/C++/Java 源码可以进一步审查，.a、.so、Mach-O 和 dex 需要额外恢复或自行实现。

## Android 和跨平台 SDK

| 项目或组件 | 已有证据 | 能支持的结论 | 对我们有用的部分 |
| --- | --- | --- | --- |
| scrcpy | Java 中存在 com.genymobile.scrcpy；com/autogo/GoJni.java 导入 H264Server、AudioServer、Device、DisplayManager、FakeContext；另有 Workarounds、VirtualDisplayManager 和 OpenGL 类 | 确认包含 scrcpy 包及调用，具体上游版本和 AutoGo 改动需 diff | Android 版本兼容、显示查询、虚拟屏、音视频编码、ROM workaround |
| Dear ImGui / cimgui | imgui/cflags.go 定义 CIMGUI_DEFINE_ENUMS_AND_STRUCTS、IMGUI_USE_WCHAR32；Android 定义 IMGUI_IMPL_OPENGL_ES3，iOS 链接 libimgui | 确认存在 ImGui 的 C 包装接口，Go 包装器的具体上游来源待比对 | 控件与绘制 API、原生渲染后端、纹理和输入生命周期 |
| OpenCV | opencv/core.h 包含 opencv2/opencv.hpp，存在 core.cpp、imgproc.cpp 和 imgcodecs.cpp | 确认 OpenCV 接口，版本和完整编译选项待提取 | 图像处理、找图、颜色转换和编解码 |
| SQLite / go-sqlite3 | storages/storages.go 使用 database/sql 并导入内置 storages/sqlite3；sqlite3.go 保留 Yasuhiro Matsumoto、G.J.R. Timmer 版权和 MIT-style license 说明 | 能确认 go-sqlite3 来源指纹，版本及修改点待比对 | 本地存储、CGO 初始化和关闭 |
| gorilla/websocket | Android 和 iOS 提取 SDK 的 go.mod 均声明 v1.5.3 | 确认模块依赖 | 会话通信和资源同步，调用位置需按平台核对 |
| Dustin Howett 的 Go plist 实现 | iOS files/plist/LICENSE 保留 Dustin L. Howett 2013 版权，目录含读写代码 | 确认 vendored plist 的版权来源，具体提交待比对 | plist 编解码和打包元数据 |
| Rhino | GoJni.rhinoInit 使用 PathClassLoader 加载 com.rhino.EvalEngine | 确认动态 JS 桥入口，完整引擎内容及版本仍需检查实际加载的 dex | JS context、线程、安全释放和脚本消息 |
| PPOCR / PaddleOCR、YOLO、NCNN | 提取 SDK 有 ppocr 与 yolo 包及 C 接口 | 此次只能确认 API 壳。模型算法名不能单独证明具体上游仓库、NCNN 版本或实现来源 | 模型加载、预处理、推理、后处理应分别比较原生符号与模型参数 |
| GoCV、imgui-go / cimgui-go、stb | 包结构和 API 有可比对象 | 本次证据不足，保留待确认 | 后续先对版权、生成器标识、函数签名和 ABI |

上游入口如下，采用源码前需核对所用提交的许可证与通知文件。

- [scrcpy](https://github.com/Genymobile/scrcpy)
- [Dear ImGui](https://github.com/ocornut/imgui) 与 [cimgui](https://github.com/cimgui/cimgui)
- [OpenCV](https://github.com/opencv/opencv)
- [go-sqlite3](https://github.com/mattn/go-sqlite3)
- [gorilla/websocket](https://github.com/gorilla/websocket)
- [Go plist](https://github.com/DHowett/go-plist)
- [Rhino](https://github.com/mozilla/rhino)
- [PaddleOCR](https://github.com/PaddlePaddle/PaddleOCR) 与 [NCNN](https://github.com/Tencent/ncnn)

## iOS 外部 App 场景托管

在本地 AutoGo 2.0.4 的 agoverlayd 中实际检出以下字符串。

| 证据 | 对应职责 |
| --- | --- |
| FrontBoard.framework、FrontBoardServices.framework | 场景管理和宿主呈现 |
| RunningBoardServices.framework | 目标进程身份与状态 |
| FBSceneManager、FBSSceneIdentity、FBSSceneClientIdentity | 场景身份与客户端绑定 |
| RBSProcessIdentity、RBSProcessPredicate、RBSProcessHandle | 查询目标进程 |
| createSceneWithDefinition:initialParameters: | 请求创建托管场景 |
| createPresenterWithIdentifier: | 创建呈现对象 |
| FBScene.presenter.presentationView.CALayerHost | 原生呈现视图与远程图层路径 |
| com.apple.frontboard.launchapplications、com.apple.frontboard.workspace-service 等 | 二进制中的权限声明线索，设备是否实际授予仍需运行时确认 |

FrontBoard、RunningBoard、UIKit、QuartzCore 和 IOSurface 属于 Apple 系统框架。上述字符串能确认 AutoGo 使用了这条技术路线，无法单独确认场景接管完整顺序、每个 selector 的运行结果，或它是否复制了某个 GitHub 项目。

### 可直接研究的公开项目

[FrontBoardAppLauncher](https://github.com/Dropk56/frontboardapplauncher) 包含下列实现与 AutoGo 的符号对应。

| 源文件 | 可参考逻辑 |
| --- | --- |
| DecoratedAppSceneView.m | 进程启动事务、显示容器、窗口操作 |
| AppSceneViewController.m | 进程 handle、audit token 注册、场景 definition/parameters、Presenter、resize |
| UIKitPrivate+MultitaskSupport.h | ObjC 方法签名和 ABI |
| entitlements.xml | 场景托管需要的权限声明 |
| LICENSE | 本次下载件为 Apache License 2.0 |

仓库 README 标注需要 TrollStore，支持 iOS 15+，并列出部分 App 空窗、关闭后仍运行、重新打开崩溃及键盘问题。其关闭示例会向目标进程发送终止信号。我们需要保留 App 会话，因此复用时必须重新设计关闭语义。

该仓库部分文件带有 LiveContainer 的路径或来源注释。因此可以继续追溯 [LiveContainer](https://github.com/LiveContainer/LiveContainer) 的场景管理和对应提交。现有证据尚不足以确认 AutoGo 直接引用了 FrontBoardAppLauncher 或 LiveContainer。

## AutoGo 2.0.9 CLI 的构建依赖

以下来自本机 autogo.exe 的 go version -m 输出。依赖出现在 build info 能证明其被链接到该 CLI；表中用途是按库职责作出的推断，需要调用点确认。

| 模块 | 版本 | 可参考职责 |
| --- | --- | --- |
| github.com/BurntSushi/toml | v1.5.0 | TOML 配置 |
| github.com/aliyun/alibabacloud-oss-go-sdk-v2 | v1.3.0 | 阿里云 OSS 客户端 |
| github.com/clbanning/mxj | v1.8.4 | XML 与 map 转换 |
| github.com/gofrs/flock | v0.12.1 | 文件锁 |
| github.com/google/go-querystring | v1.0.0 | HTTP query 编码 |
| github.com/mitchellh/mapstructure | v1.4.3 | map 到结构体转换 |
| github.com/mozillazg/go-httpheader | v0.2.1 | HTTP header 编码 |
| github.com/tencentyun/cos-go-sdk-v5 | v0.7.54 | 腾讯云 COS 客户端 |
| golang.org/x/sys | v0.22.0 | 操作系统接口 |
| golang.org/x/time | v0.4.0 | 时间相关工具 |

这些模块可按表中的 GitHub 路径查看各自源码。CLI 的 build info 记录 GOOS=windows、GOARCH=amd64、CGO_ENABLED=0、入口 app/cmd/autogo。该输出无法恢复 CLI main.go，也不能证明全部构建、下载或 iOS 设备通信逻辑来自某个现成项目。

## 我们 v3 的接入状态

2026-12-07 已接入 runtime/app/frontboard_scene.h、frontboard_scene.m，并接到 display_host.m 的外部包名分支。预览支持原生 UIView 托管及触摸观察回调，手机验收页增加外部 App 预览入口。场景查询返回 CALayerHost contextId、sceneId 与进程 PID。日志中的 ready 目前只表示存在远程 context，不能证明目标完整页面和实时帧已经通过验收。

tools/ios-sign 是我们自己的 Go 打包辅助工具，依赖 github.com/blacktop/go-macho v1.1.258 和 howett.net/plist v1.0.1。构建器的 -FrontBoard 参数会合并权限、生成 XML 和 DER entitlement，并校验最终 Mach-O 的代码分页、Info.plist 和权限哈希。

以下是早期 3.1（build 31）的历史记录，已通过 USB 安装到 iOS 16.5.1。微信 PID 1055 保持不变，宿主接受场景请求，取得有效 context。初始独立场景 ID、改用默认 sceneID:com.tencent.xin-default、补进程执行上下文和 updateSettingsWithBlock 后，预览仍只显示地球背景，主屏微信本身可显示完整登录页。当前不能判定为完整页面接管成功，仍需核对客户端场景激活、远程图层内容和几何映射。预览已留在手机上。

宿主请求外部场景时复用其默认场景，仅释放自己持有的 Presenter。关闭预览不会调用 destroyScene 销毁该默认场景，也不会发送进程终止信号。这个选择用于保留目标 App 会话，实际恢复行为仍需继续测试。

外部场景的脚本触摸、直接取帧、节点树和旋转同步仍待接入。UIKit 截图路径对外部场景返回无帧，脚本输入返回未连接错误。证据保存在 out/ios/device-probe/frontboard-current.log、frontboard-natural-bounds.png 和 frontboard-build-report.json。

## iOS 副屏操作链路补充核对

以下新增证据来自本机 AutoGo 2.0.4 的 agoverlayd，不能直接视为 2.0.9 已逐项验证。

- 脚本触摸具有虚拟 digitizer 路径。字符串包含 virtual-digitizer、IOHIDEventCreateDigitizerEvent、IOHIDEventCreateDigitizerFingerEvent，以及虚拟 digitizer client/service 创建失败信息。另有 IOHIDEventSystemClientCreateWithType、Open、RegisterEventCallback、ScheduleWithRunLoop、CopyServices。这些入口的具体分工与事件结构仍需反汇编核对。
- 触摸协议明确出现 action 0...3、fingerId 0...9 的整数校验，以及目标 display 需要已就绪应用的错误。DOWN pending、MOVE/UP rejected 和 reset failed 错误说明它维护触点状态及串行回执。
- 宿主包含 scriptedTouchHiddenPreview、scriptedTouchMinimizedPreview、scriptedTouchCrossDisplaySimultaneous、scriptedTouchRequiresUnobscuredPoint、scriptedTouchAcknowledgement 等能力字段。字段存在只能证明协议声明，字段对应的运行值和设备行为尚未读取。
- 手动预览路径包含 AGVDisplayHostObserveTouchDown/Up、AGVMapTouch、AGVHandleTouch、AGVInputBody.hitTest、AGVPanel.hitTest，以及 AGOvTouchRegionView 的 began/moved/ended/cancelled。该路径需要与脚本 digitizer 路径分别验证。
- 跨 App 节点路径有 /usr/lib/libAccessibility.dylib、_AXUIElementCreateAppElementWithPid、AXElement、elementWithAXUIElement:，以及 accessibility automation/inspection 权限。可确认它包含按目标 PID 构造 AX 元素的机制，节点遍历、坐标换算与 action 的具体实现仍需核对。

我们 v3 的 UIKit 视图树查询只覆盖自有页面。外部微信的节点不能由本地 Presenter 的 UIView 树推导。早期版本的外部脚本触摸尚未接通，微信完整登录页也没有通过验收。后续抖音的独立窗口和脚本触摸结果见下面的 5.8/5.9 记录，不能推导微信或任意 App 已完成验收。

## 后续核对和维护

### 2026-12-07 真机修正记录

- 抖音由 FrontBoard 冷启动后，App 内预览已观察到实际动态画面；此结果不代表系统级悬浮预览或触摸已通过。
- 4.7 的实验系统窗口绑定使主屏变黑，切到设置也没有恢复；结束我们自己的 AGScript 后，设置正常显示。具体 UIKit 合成机制尚未确认。
- 4.8 已关闭该绑定的默认入口，FrontBoard 宿主不再隐式启用系统浮窗，打包也不再注册多场景清单。已安装到手机，重新启动 AGScript 后切到设置，截图确认主屏正常。
- 证据：`out/ios/device-probe/main-screen-recovery-48.json` 和 `main-screen-48-settings.png`。这是 4.8 回退时的状态，当时跨 App 悬浮预览和脚本触摸还未验收。

### 独立宿主和触摸修正（5.8 至 6.0）

- 用独立 UIKit plugin 进程持有窗口与 FrontBoard 场景。使用 `SBSAccessibilityWindowHostingController` 注册透明窗口，移除了复用主屏场景的 binder 代码。主 App 的后台暂停不再作为渲染宿主生命周期。
- 可复用源码参考 TrollSpeed 的窗口托管、plugin 初始化、事件源兼容分支。许可证和 `pac_helper.h` 位于 `third_party/trollspeed`。这是我们的实现参考，不能据此声称 AutoGo 源于该项目。
- 主 App 显式传递 `--documents` 和 `--bundle` 给 helper；设备操作锁和触点记录保留 App 容器所有者，避免 root/helper 与 mobile App 使用两套路径或互相失去读写权限。
- 触摸父事件使用实际触点位置，新增/抬起使用 `0x27` 变化标志；手指索引与 identity 一致，UP 保留终点坐标。副屏映射仍检查目标预览可见与命中区域，不向主屏回退。
- 5.8 真机通过：抖音点击“我”进入登录页、关闭登录页、滑动切换视频、放大还原按钮、主屏进入设置子页、Home 返回桌面且副屏仍播放。副屏滑动前后采样截图的主屏区域逐像素一致；这不能证明采样间从未发生瞬时焦点变化。
- 5.9 增加启动 pipe 回执：父进程等待独立宿主就绪，失败则返回错误；helper 的启动超时会退出，停止只通知本次自己的随机会话。对外 SDK 签名没有新增。
- 实测整个屏幕变黑时日志存在 `screenBlanked=1`，应与副屏丢帧分别判断。IOPM idle assertion 返回成功并不足以证明 SpringBoard 不会自动息屏；持续常亮仍未验收。
- 6.0 把普通 FrontBoard 版应用的“运行脚本”也接到同一个独立宿主，并提供停止；普通脚本返回后清理自己的屏幕与窗口。验收预览用例继续保留窗口，便于人工观察。其他签名模式和原 worker 模式保持原入口。
- 边界：手动触摸回调、多副屏并发、微信完整页面、任意已打开 App 无重启接管、外部副屏原始帧/H.264 和外部 AX 节点，均不能由这次抖音预览测试推导为通过。
- 实测证据：`out/ios/device-probe/overlay-acceptance-58.json`、`detached-58.log`、`overlay-acceptance-58-contact.png`。5.9 和 6.0 回归分别保存在 `overlay-regression-59.json`、`overlay-acceptance-60.json`；6.0 的 `detached-60.log` 与 `overlay-acceptance-60.png` 可复查启动和实际页面。

1. 给每个依赖记录版本、提交 SHA、许可证、原文件路径、本地改动和调用入口。
2. Android 以实际 scrcpy 改动为基线比较兼容分支，保留上游与 AutoGo 扩展的边界。
3. iOS 首先完成权限签名、场景呈现和异步就绪回执，再核对取帧与按屏触摸。
4. 微信验收记录 PID、可辨认页面、原始副屏帧和目标滚动状态，同时持续观察主屏，避免仅凭创建回执判定成功。
5. 自有实现与参考源码分别维护。反编译件、头文件和静态库逐项记录可构建程度，禁止用接口存在推导底层已实现。

## 本机证据定位


- [Java 桥导入](<C:/Users/hb/Documents/Codex/agent-cgo-v3/android/reference/autogo-2.0.4/sources/com/autogo/GoJni.java>)
- [scrcpy 兼容分支](<C:/Users/hb/Documents/Codex/agent-cgo-v3/android/reference/autogo-2.0.4/sources/com/genymobile/scrcpy/Workarounds.java>)
- [Android SDK 模块](<C:/Users/hb/Documents/Codex/agent-cgo-v3/third_party/autogo-reference/android/sdk/AutoGo/go.mod>)
- [iOS SDK 模块](<C:/Users/hb/Documents/Codex/agent-cgo-v3/third_party/autogo-reference/ios-2.0.4/sdk/AutoGo/go.mod>)
- [SQLite 版权](<C:/Users/hb/Documents/Codex/agent-cgo-v3/third_party/autogo-reference/android/sdk/AutoGo/storages/sqlite3/sqlite3.go>)
- [plist 许可证](<C:/Users/hb/Documents/Codex/agent-cgo-v3/third_party/autogo-reference/ios-2.0.4/sdk/AutoGo/files/plist/LICENSE>)
- [iOS 原版宿主](<C:/Users/hb/Documents/Codex/agent-cgo-v3/third_party/autogo-reference/ios-2.0.4/sdk/shell/AutoGoRunner.app/agoverlayd>)
- [v3 场景接入源码](<C:/Users/hb/Documents/Codex/agent-cgo-v3/ios/runtime/app/frontboard_scene.m>)

本次校验 SHA-256 如下。

- autogo.exe，7254e13f61f41035be735263aa6c554e7776f200f6b0c7d3140fd7c176ac8ed7
- agoverlayd，a205deab4179f28e6ef204fa3935fd14799753c2c797adeb8df24be3920ebc46
