# agov-v3-ios

v3 iOS SDK 的 GitHub Actions 编译验证仓库（私有）。

- `sdk/`：从 `agent-cgo` 仓库 v3 分支的 `ios/sdk` 同步而来（模块 `gomaton.dev/sdk`）
- `.github/workflows/ios.yml`：macos-15 上用真实 iPhoneOS SDK 编译 iOS arm64，并附带模拟器 amd64 尝试

更新方式：把 v3 的 `ios/sdk` 覆盖到 `sdk/`，提交推送即可触发验证。