# iOS ImGui

Go 脚本调用 `imgui.Init()` 后，以 `imgui.Run(func() { ... })` 注册每帧界面，调用 `imgui.Close()` 释放窗口和 Metal 上下文。宿主在前台创建 UIKit 窗口后再调用 Init。每帧的控件调用放在 Run 回调内。在绘制回调中可以调用 Close，当前帧提交后释放渲染器。

## 构建

在 v3 根目录运行 `./tools/build_ios_imgui.ps1` 生成 `out/ios/imgui/libagov_imgui.a`。运行 `./tools/check_ios.ps1` 会重建这个库，并将 UIKit 示例链接为 `out/ios/v3-imgui`。手动链接 Go c-archive 的宿主也需要链接该静态库、libc++、UIKit、Foundation、QuartzCore、Metal、MetalKit。示例入口分别在 `ios/examples/ios-imgui/main_ios.go` 和 `ios/imgui/example_main.m`。

## 源码

Dear ImGui 和 cimgui 核心沿用 v2 中与 iOS 绑定匹配的 1.92.4 docking 源码，使用 32 位 ImWchar。Metal 后端来自 v2 iOS 宿主。静态库复用现有生成的 wrapper、结构访问器和 util C++ 源文件。iOS 窗口、帧循环、触摸、键盘和纹理生命周期在 `renderer.mm`。渲染目标是当前应用的前台窗口。

Dear ImGui 和 cimgui 的许可证分别在 `dearimgui/LICENSE.txt` 和 `LICENSE.cimgui`。Go 绑定许可证在 `ios/sdk/imgui/LICENSE.cimgui-go`。
