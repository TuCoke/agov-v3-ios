# AGOV Cloud v4 — iOS 云控底座 (`agent-ios`)

监听 `0.0.0.0:8820`，与 Android 底座 `agov-agent` 100% 共享同一套 `/v1/...` 协议：
- 硬件 H.264 视频流（`/v1/h264?framed=1`，SPS/PPS/IDR 缓存 0ms 秒开）
- 实时 AAC 音频流（`/v1/audio`）
- 省带宽图片流（`/v1/stream`，静止帧哈希跳过）
- 中文 App 列表与批量启停/清数据/卸载（`/v1/apps`、`/v1/app/action`）
- 虚拟屏创建、启动 App 与一键销毁（`/v1/vdisplay/create`、`DELETE /v1/vdisplay/{id}`）
- 触控、滑动、中文输入、文件管理与 Shell 命令（`/v1/input`、`/v1/files/*`、`/v1/shell`）

## 编译生成巨魔可安装的 `.ipa`

由于 iOS 交叉编译依赖 macOS Xcode SDK，可通过仓库内的 GitHub Actions 工作流
[build-agent-ios.yml](../.github/workflows/build-agent-ios.yml) 自动编译出 `AGOVAgent-iOS-unsigned.ipa`，
下载后直接导入 iPhone 的 TrollStore（巨魔商店）安装即可。
