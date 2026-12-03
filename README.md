# agov-v3-ios

此仓库同步 v3 的完整 iOS 目录。Go 模块位于 `sdk/`，UIKit App 宿主位于 `runtime/app/`，示例脚本位于 `examples/ios-app/`。原生视觉与绘图源码位于 `native/` 和 `imgui/`，OCR 模型位于 `resources/models/`。

每次推送都会触发 macOS 构建。工作流运行四个 SDK 包的单元测试，使用 iPhoneOS SDK 编译全部 Go 包，并将示例与 UIKit 宿主链接为 arm64 App。原生库首次从源码编译，后续构建可复用缓存。打包脚本核对可执行文件架构和模型校验值。

成功后可在对应的 Actions 运行页面下载 `AGScript-unsigned-arm64`。其中的 IPA 未签名，安装到真机需要匹配的签名。同步上游时应包含整个 `ios/` 目录，上游说明位于 [docs/ios.md](docs/ios.md)。
