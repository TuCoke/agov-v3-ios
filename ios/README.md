# iOS 源码构建和验收

工作目录为 v3 仓库根目录。Go 业务包在 `ios/sdk`，Go 宿主入口在 `ios/runtime`，Metal 和 ImGui 后端在 `ios/imgui`，PPOCR 和 YOLO 的原生源码在 `ios/native/vision`。发布版对照文件在 `third_party/autogo-reference/ios-2.0.4`。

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

## 视觉处理

OpenCV 构建 core、imgproc 和 imgcodecs，包含 JPEG、PNG 等编解码；本配置关闭 TIFF、WebP、OpenEXR 和 JPEG 2000。NCNN 使用 CPU 后端。YOLO v5/v8 的后处理和 PPOCR v2/v5 的检测识别复用项目 v2 的 C++ 实现。算法权重属于运行资源，打包时将 `ios/resources/models` 复制为 App bundle 根目录的 `models`。YOLO 从调用者提供的 param、bin 和标签文件加载。vision 示例的可选命令行参数依次为模型版本、param 路径、bin 路径、标签文件路径。

## 虚拟屏

应用通过 `vdisplay.Create`、`LaunchApp` 和预览方法向宿主请求操作。原生宿主通过 `AGInstallVirtualDisplayHost` 注册请求接收方，通过 `AGDeliverPreviewTouch` 和 `AGDeliverVirtualFrame` 交付事件。截图核对请求回执与像素的 displayId、连接代次和序号。请求不到目标副屏时返回失败。

仓库当前包含控制客户端、原生 ABI 和收帧端；负责创建系统副屏、将目标 App 场景放到副屏、生成实际帧及显示系统预览的 iOS 宿主仍缺可构建实现。单独启动 vdisplay 示例会报告宿主未注册。vision 和 vdisplay 的最终设备行为需在签名宿主中验收。
