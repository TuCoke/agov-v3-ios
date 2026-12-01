# Android 脚本 SDK 工具链

脚本 SDK 的 Go 模块为 `gomaton.dev/sdk`。所有公开接口和 Android 实现维护在 [v2/sdk/script](../../sdk/script)，Java 桥源码位于 [v2/sdk/utils](../../sdk/utils)。本目录放构建器、示例、IDE 集成和 APK 宿主。

- [v2/sdk/stub](../../sdk/stub) 是 IDE 补全生成物，来自脚本 SDK 的公开声明。
- `agov build/run` 会为编译选择正式 SDK。旧便携版目录结构仍可被开发版构建器读取。
- 开发版 CLI 的 `agov run -jni` 使用同进程 JVM/JNI 桥。构建产物写入 `build/<abi>/jni/`，用法见[底层对齐方案](../../docs/design/android-sdk-autogo-alignment.md#同进程脚本入口)。
- `v2/sdk/capture` 等包属于 `autogov1/v2`，由云控 Agent 引用。新增脚本公开接口放在 `v2/sdk/script`。

修改公开 API 后，在 `v2/apps/sdk/generators/stubgen` 运行 `go run .`，再运行 `go run . -check`。CI 和内嵌构建会校验补全桩。便携版项目模板中的 SDK 由 agov 初始化时释放。

## 对外兼容包和视频流

正式 Android SDK 与 IDE stub 都提供 `console`、`hud`、`imgui`、`opencv`、`plugin`、`ppocr`、`rhino` 入口。原有 `js`、`ocr` 可继续使用。

- `rhino.Eval` 使用按 ID 隔离的 JS 作用域，`rhino.Close` 释放作用域。
- `ppocr.New("v5")` 复用 SDK 的 PP-OCRv5 模型，提供主屏区域、NRGBA、Base64 和文件图片入口。支持 RGB 容差文字掩膜和本脚本创建的副屏。`ppocr.New("v2")` 使用独立模型，模型文件与原生构建要求见[底层设计](../../docs/design/android-sdk-autogo-alignment.md#共享帧和原生模型)。
- `console` 写入脚本标准输出。 `hud` 和 `imgui` 通过已建立的 `apkctl.Session` 渲染。 `opencv` 提供图像内灰度模板匹配。 `plugin.LoadAPK` 返回未支持错误。
- `media.OpenScreenVideo(options)` 打开主屏 MJPEG，`media.OpenDisplayVideo(display, options)` 绑定副屏句柄。 `Next(ctx)` 返回 JPEG、序号、采集时间、尺寸和显示 ID。消费者按需取帧，默认 8 FPS，JPEG 质量 75。
- HTTP 输出可用 `WriteMJPEG(ctx, writer, "agov-frame")`，响应头设置为 `multipart/x-mixed-replace; boundary=agov-frame`。调用方控制监听地址和访问控制。关闭流不会销毁副屏。

### AutoGo 调用兼容

- `app.Launch(pkg, displayID)` 可使用当前脚本创建的副屏，旧调用 `app.Launch(pkg)` 仍可启动主屏。 `GetName`、`GetVersion`、`GetList` 和 `IsInstalled` 已提供。
- `motion.Click(x, y, fingerID, displayID)` 采用 AutoGo 参数顺序。目前单点点击支持 `fingerID=0`，可用 `ClickWithError` 获取权限、句柄失效等错误。未知或已销毁的副屏不会回退到主屏。
- `media.PlayMP3(path) error` 与 AutoGo 返回类型一致。旧的布尔条件需改为 `media.PlayMP3(path) == nil`。文件不存在时会在启动播放器之前返回错误。

### Go 原生 ImGui

Android 脚本 SDK 的 `imgui.Init`、`Run`、`Close` 由 SDK 源码构建的 Dear ImGui / EGL / GLES3 后端提供。基础控件包括 `Begin`、`End`、`Text`、`Button`、`Checkbox`、`Image` 和 `CreateTextureNrgba`。在调用 `Init` 的同一个 goroutine 上执行渲染和纹理操作。控件放在 `Run` 或 `RenderFrame` 的绘制回调中。

运行时把对应 ABI 的 `libagov_script_imgui.so` 放到项目的 `resources/libs/<abi>/`。库由 `v2/sdk/imgui/native/build.ps1` 使用同目录的 `dearimgui` 中 vendored 的 Dear ImGui 1.92.4 docking 和 OpenGL ES3 源码构建。源码与许可证均随 Android SDK 保存，APK 构建也引用这一份。现有 `Show` 和 `Preview` 仍支持 APK 会话。

当前 `Init` 使用 EGL 离屏表面。用 `RenderFrame` 和 `ReadFrame` 获取一帧，用 `Pointer` 给离屏表面发送输入。应用前台窗口通过下面的 APK 宿主入口显示。Go 控件、绘制列表、输入回调和 docking 绑定使用 cimgui-go 的 d7fb11920cc4909519ed503100409eddbd80272d 版本，与 EGL 渲染器共享同一个原生上下文。更新 SDK 时要一起更新 Go 绑定、IDE 壳和对应 ABI 的原生库。

APK 窗口模式使用 `apkctl.Connect()`、`imgui.Init()`、`imgui.RunInAPK(session, "panel", draw)`。最后一项会在第一帧成功渲染后发送就绪消息、独占读取会话、处理暂停和停止，并在退出时释放窗口对应的渲染资源。APK 构建脚本会从源码编译和打包脚本渲染库。窗口显示由宿主的 GLSurfaceView 完成，触摸按实际显示区域换算成脚本画布坐标。旧的副屏预览仍使用 `preview.tap`。

常用接口增加 `BeginV`、`ButtonV`、`TextUnformatted`、`Separator`、`SameLine` 和 `SetNextWindowSize`。简单脚本在 APK 内仍可调用 `Init → Run → Close`，`Run` 会使用该次 APK 启动的宿主会话。已持有会话的脚本可使用 `RunInAPK`，或自行调用 `Present` 与 `HandleEvent`。

### 连续按屏采集

`images.CaptureScreen(x1, y1, x2, y2, displayID)` 截取指定屏幕。主屏 ID 为 0，副屏使用本脚本创建的 `vdisplay.GetDisplayId()`。右下坐标为 0 时取至屏幕边缘。未知或已销毁的副屏返回 nil。

`images.SetCallback(func(img *image.NRGBA, displayID int))` 订阅主屏及本脚本拥有的副屏。SDK 每 200 ms 尝试开始一轮采样，按屏串行取帧和执行回调，实际帧率取决于设备、屏数和处理耗时。新建的副屏会加入采样，销毁后退出。 `SetCallback(nil)` 取消订阅，正在执行的回调可正常返回。

回调收到的是独立全帧，可直接传给 `images.FindColorFromImage`、`images.FindImageFromImage` 或 `ppocr.OcrFromImage`，在同一张图上完成多项识别。

### 图色资源、按屏节点和副屏预览

- `images.FindMultiColorsFromResource(name)` 和 `images.DetectsMultiColorsFromResource(name)` 从 `resources/agov.rc` 读取命名点阵，使用主屏和默认相似度 0.9。点阵仍沿用 `find-colors.txt` 和 `compare-colors.txt` 的现有格式。
- `dotocr.SetDictFromResource("")` 读取 `agov.rc` 中的 `fonts.txt`，传文件名可选择同一 RC 的其他字库条目。字库使用本项目的点阵 JSON 格式。`FindStr` 和 `Ocr` 支持按屏查找，也可使用从图像、文件或 Base64 识别的接口。
- `uiacc.New()` 查询主屏，`uiacc.New(displayID)` 查询本脚本所有的副屏。复合条件在对应节点树上匹配。副屏的 `ClickCenter` 绑定原显示会话，副屏销毁后旧对象不再执行点击。
- 后台脚本创建副屏后即可按 displayId 操作。需要人工查看时调用 `ShowPreviewWindow(rotated)`，用 `HidePreviewWindow()` 收起预览。APK 宿主模式可先调用 `AttachPreviewSession(s)`，再将 `s.Next()` 收到的消息交给 `HandlePreviewEvent`。
