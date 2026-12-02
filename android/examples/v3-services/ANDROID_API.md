# Android ARM64 对外函数名对照

按 Android ARM64 启用 CGO 的 Go 构建条件扫描参考包与 v3。按接收者和函数名比较。该表不校验参数、返回值、运行效果及常量。

| 包 | 参考函数与方法 | 同名 | v3 缺少 |
|---|---:|---:|---|
| apkctl | 15 | 15 |  |
| app | 26 | 26 |  |
| console | 12 | 12 |  |
| core | 49 | 6 | Alert, AlertCallback, AppGetIcon, AppGetList, AppLaunch, DeviceGetDisplayInfo, DeviceSetDisplayPower, FloatwinPatch, GetCapimg, GetNotification, GoString, I2s, ImagesInit, ImagesSetCallback, ImeGetClipText, ImeSetClipText, LockManager.Lock, LockManager.Unlock, LogE, LogI, MotionKeyAction, MotionKeyActionDown, MotionKeyActionUp, MotionSwipe, MotionSwipe2, MotionTouchDown, MotionTouchMove, MotionTouchUp, Random, RhingEval, RhingInit, S2i, SetEncoderParams, SetProcessState, StartEncoding, StopEncoding, Toast, VdisplayCreate, VdisplayDestroy, VdisplayGetList, VdisplayImagesSetCallback, WriteBitmap, WriteH264Stream |
| device | 32 | 32 |  |
| dotocr | 10 | 10 |  |
| files | 22 | 22 |  |
| https | 3 | 3 |  |
| hud | 9 | 9 |  |
| images | 29 | 29 |  |
| ime | 6 | 6 |  |
| imgui | 5616 | 5616 |  |
| media | 3 | 3 |  |
| motion | 19 | 19 |  |
| opencv | 425 | 425 |  |
| plugin | 14 | 14 |  |
| ppocr | 6 | 6 |  |
| resource | 5 | 5 |  |
| rhino | 1 | 1 |  |
| storages | 6 | 6 |  |
| system | 5 | 5 |  |
| uiacc | 98 | 98 |  |
| utils | 14 | 14 |  |
| vdisplay | 11 | 11 |  |
| webui | 17 | 15 | AndroidBrowser.Hide, AndroidBrowser.Show |
| yolo | 6 | 6 |  |

## 2b93586 真机记录

- v3-services 共 22 项检查通过，覆盖文件和 KV 的写入回读、HTTP、进程内存、输入法查询、JS 和 Rhino 作用域、RC 字库、裁剪图像找字、WebUI 本机页面、连续 JPEG 帧、宿主协议和 HUD 消息，以及插件不可用时的返回值。
- v3-native 的 ImGui 离屏绘制、PPOCR v2/v5 识别 HELLO 并返回文字框、YOLO 正负样本全部通过。人物照片检测到 person，分数 0.897。运行时依次传入带有 HELLO 的 PNG 和带有可见人物的照片，并让 AGOV_RES 指向带有 models 的资源目录。
- 系统 input 对浏览器副屏 186 的 tap 和 swipe 均返回 INJECT_EVENTS 权限错误。InputDispatcher 记录了 shell UID 2000 和浏览器 UID 10081。此设备当前授权下，跨应用触摸仍未通过。
- HUD 用例验证真机 Unix socket 收发。APK 宿主的实际呈现、系统输入法切换、发送短信、系统重启、其他 ROM 和表中列出的缺失方法均无本次成功验收记录。此处是旧版本记录；当前的插件验收入口为 android/examples/v3-plugin。

## 副屏节点、图像和显示列表增量验收

2b93586 上，脚本同时枚举出浏览器副屏 186 和本次设置副屏 187，并读到各自的前台包名。在 187 上通过节点点击、文本写入回读、文本选区动作回执、节点有效性和释放后拒绝动作的检查。PNG、JPEG、BMP 编解码、从文件和 Base64 读取、区域找图及按资源名找图通过。对系统桌面和副屏浏览器分别执行系统坐标点击，二者都因跨 UID 输入权限被拒绝。复制、剪切、粘贴等方法仅验收了已释放节点的拒绝行为。详见 android/examples/v3-settings/main.go。

## 副屏操作补测及 Java 源码位置

测试机 2b93586。副屏 189 的测试 View 在接收端确认复制、剪切、粘贴、选择、清除选择、滚动到可见位置的动作及状态。测试剪贴板仅在 View 内，系统剪贴板未参与。系统返回的 AccessibilityNodeInfo 为 sealed，对它调用 SetVisibleToUser(false) 返回 false。主屏与浏览器跨 UID 的坐标注入仍受当前系统授权限制。

两处模板在颜色和灰度模式下、开启和关闭透明匹配时均返回预期坐标。销毁后列表移除了 189，旧 ID 无法取帧。32 个 OpenCV 枚举类型各抽测一个名称，YOLO 从文件和 Base64 对同一照片返回相同检测结果。

Java 产品源码位于 android/java，共 12 个文件。

| 目录 | 文件 | 职责 |
|---|---|---|
| dev/agov/runtime | ScriptMain.java | 初始化脚本运行环境，加载本地脚本库，启动 Go 脚本线程 |
| dev/agov/compat | DisplayMirror.java | 显示镜像兼容处理 |
| dev/agov/platform/display | DisplayQuery.java | 查询显示参数 |
| dev/agov/platform/capture | AvcCapture.java、AvcOutput.java | AVC 采集和编码输出 |
| com/autogov/utils | Utils.java | 桥命令分发、节点操作、显示与输入。本轮相关分支为 vdisplay.list、vdisplay.nodeaction、ui.nodeaction |
| com/autogov/utils | VirtualScreens.java、PreviewRenderer.java、PreviewInput.java | 创建和释放副屏、取帧、预览窗口和输入转发 |
| com/autogov/utils | VideoEncoder.java、ScriptAlert.java、SourceVersion.java | 视频编码、弹窗、Rhino 使用的 Java 类型兼容 |
 
本轮修改的 Java 真机验收夹具为 android/examples/v3-input/InputProbe.java。android/tests/input/RejectedInput.java 是输入拒绝测试夹具。它们不属于 SDK 产品源码。

## Android SDK 自动回归

在 v3 仓库根目录运行以下命令。第一条测试命令在电脑上按 Android ARM64/CGO 构建条件，对照参考 SDK 的 6459 个公开函数和方法。默认以已登记差异为基线，新增缺失或声明变化会失败。加上 `-args -strict` 可让全部已知差异也报告失败。

```powershell
$env:GO111MODULE = 'off'
go test -count=1 ./android/tests/api
Remove-Item Env:GO111MODULE
python android/tests/run_sdk_tests.py --serial 2b93586 --ndk 'D:/Program Files/OpenIDEA/android/ndk-r27c'
```

此前对照结果为 6386 个声明匹配，72 个方法缺失，1 个声明文本存在差异。明细在 android/tests/api/signature-gaps.tsv，其中 opencv.OpenCVResult 使用 Go 类型别名指向 C.OpenCVResult。声明测试不验证类型内部布局、常量、导入路径等价性或设备端运行效果。

本次真机运行覆盖 15 个包、27 个顶层测试，全部通过。测试包括实际设备包信息和内存查询，以及在 Android 进程内用受控输入验证 WebSocket、宿主协议、分帧、显示句柄代次、截图缓存、图像变换、字库、流关闭和失败路径。APK 界面呈现和视频硬件编码仍以独立场景验收为准。跑测试的脚本自动发现有 Go 测试的 Android 包，并在完成后清理本次上传的测试程序。


### Android Console、HUD 和注册回调

`console.New()` 和 `hud.New()` 注册到 ImGui 帧循环；初始化渲染器后，可用 `imgui.Run(nil)` 只绘制注册项，也可在主绘制回调之外叠加它们。每帧按主回调、副屏、Console、HUD 的顺序绘制。独立脚本的默认渲染目标为离屏表面，APK 会话可用现有宿主显示链路。`hud.NewForSession` 保留宿主文本消息通道。

使用 `python android/tests/run_sdk_tests.py --serial 2b93586 --ndk <NDK目录> --libs <配套ARM64库目录> ./console` 可验证注册顺序、回调内注销、HUD 红色色块读回、隐藏及销毁，以及脚本 Shell 和图像模板调用。
