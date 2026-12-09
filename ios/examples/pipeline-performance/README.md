# iOS 主屏采集到编码性能基线

在本目录用自有 Go CLI 执行 `agov ios connect <UDID>`、`agov ios run`。运行前正常解锁并保持同一主屏页面亮屏；脚本不自动解锁、不重启 App、不发送手势。默认调用已有 KeepScreenOn，但实际锁屏检查仍是每轮的前置条件。

每轮 5 秒，原生主屏分辨率、15 FPS、目标 1.5 Mbps，共三轮。使用真实 `stream.CapturePackets`，包含截图、像素路径、编码和 Go 码流回调；不是上一项只输入合成 BGRA 的编码测试。每轮允许定时器在取消边界结束，但至少要求 60 包，实际按收到的包数验收，不用回调注册成功代替视频。

`[PIPELINE-PERF]` 输出进程 CPU、Go 分配、GC、RSS、实际包数及平均包率；几何预检截图不在计时内。`[PIPELINE-STREAM]` 包含真实主屏码流，可能含私人内容，完整日志和截图只保存在未入库 out，不能原样提交。

可复用 `tools/agov` 的 `TestIOSEncoderEvidenceDecode`：将 `AGOV_ENCODER_LOG` 指向本例日志，将 `AGOV_ENCODER_DECODE_OUT` 指向独立证据目录。测试按实际包数解码，要求全部解出、尺寸正确且非空画面。可额外设置 `AGOV_PIPELINE_REFERENCE` 为同一静态桌面的修改前解码目录，对排除状态栏时钟和时钟图标的区域比较平均 RGB 误差；此检查不适用于动态画面或不同页面。

完整结果见 `ios/PERFORMANCE-pipeline-20261209.md`。CPU 不包含全部 GPU/系统消耗，Go 分配不包含原生缓冲；测试也不包括实际网络传输、鼠标控制或多屏长时间负载。
