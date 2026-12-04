# Windows iOS 脚本项目

Windows 上安装 Go 1.25+、Python 3.9+ 与含 iPhoneOS.sdk、clang、ld64.lld 的工具链。精简的 Git 源码检出首次构建原生库还需 Git、CMake、Ninja 以及网络。开发包附带当前版本的原生静态库。自定义工具链可传入 -ToolchainRoot 或设置 AGOV_IOS_TOOLCHAIN_ROOT。

在本目录的 PowerShell 中执行：

    powershell -NoProfile -ExecutionPolicy Bypass -File .\build-ios.ps1

同一个入口会初始化 Go 工作区及 IDE 补全、编译 main.go、把 resources 打包到 IPA。产物在 build/ios/AGScript-unsigned.ipa。打开该项目的 AutoAgent IDE 也可直接选「iOS · 构建 IPA」。不同项目建议传入自己的 -BundleId 和 -AppName。使用 TrollStore 安装后点「运行脚本」。

只更新资源：

    powershell -NoProfile -ExecutionPolicy Bypass -File .\build-ios.ps1 -SyncResources

电脑和手机接同一局域网，复制终端整条地址，在手机的「同步资源」粘贴，导入成功后再点「运行脚本」。链接五分钟有效，供一次下载使用。如果电脑有 VPN 或多个网卡，附加 -BindAddress 192.168.x.x 指定电脑的 Wi-Fi IPv4。若防火墙询问，请只允许所用的专用网络。资源更新不会热替换正在执行的 Go 代码。

修改 resources/welcome.txt 可验证资源更新；示例从 resource.Text("welcome") 读取新内容。资源快照保留目录结构。SDK 的命名图片接口使用 images/ 下的 PNG、BMP，文本接口使用顶层 TXT。修改 Go 或 SDK 后需要重新构建并安装 IPA。
