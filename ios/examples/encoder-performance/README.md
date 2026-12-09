# iOS 编码性能与生命周期基线

用自有 Go CLI 在本目录执行 `agov ios connect <UDID>`、`agov ios run`，真实实现指向 v3 的 `ios/sdk`。本例直接测试 SDK 内部 C 编码入口，不新增 SDK 对外 API。

输入为独立生成的 BGRA 移动色条，不采集手机画面、不切换 App、不发送输入；锁屏不影响这项合成编码测试。每个会话 90 帧，目标 30 FPS、目标码率 1.5 Mbps，依次测 720×1280、828×1792、1280×720，重复三轮。每次均创建编码器、提交、排空并关闭，三种尺寸使用不同会话。

- `[ENCODER-PERF]`：进程 CPU、RSS、Go 累计分配、创建耗时和帧提交 P50/P95。CPU 包括回调和生成色条，不含视频硬件、系统 compositor、真实截图或网络。
- `[ENCODER-STREAM]`：第一轮的三段真实编码包，用于电脑解码；JSON 中的字节数组以 Base64 表示，不是手机截图。
- `[ENCODER-CHECK]`：优化后的异常输入拒绝和 20 次创建、编码、排空循环。覆盖无效配置、短 stride、尺寸不符和空会话；拒绝坏输入后仍能编码正常帧。

排空后要求每会话 90 包。计数不能代替解码：保存 CLI 完整输出到日志，在 v3 根目录运行下列 Go 测试，用现有验收浏览器解码链实际解码。普通单元测试没有环境变量时跳过此可选测试，不会启动浏览器。

```powershell
$env:AGOV_ENCODER_LOG = 'C:/path/to/device-run.log'
$env:AGOV_ENCODER_DECODE_OUT = 'C:/path/to/decoder-evidence'
go -C tools/agov test -run '^TestIOSEncoderEvidenceDecode$' -count=1 -v .
```

默认使用本机 Chrome，可用 `AGOV_TEST_CHROME` 指定完整路径。测试在隐藏的无头浏览器中解码，要求每段 90/90 帧、尺寸正确、末帧色条位于对应位置；保存 H.264、PNG 和 JSON。有限流结束会 flush 解码器排出延迟帧，实时流不会在每帧 flush。

合成画面简单，实际码率显著低于配置值。结果不能外推为真实视频的压缩率、画质、完整投屏延迟或多屏发热。各三轮对照和局限见 `ios/PERFORMANCE-encoder-20261209.md`。
