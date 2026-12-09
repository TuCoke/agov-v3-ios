# 2026-12-09 性能基线与首次优化

后续已完成的视频编码缓冲池修改、真实编码及电脑解码结果见 [编码优化对比](PERFORMANCE-encoder-20261209.md)。下文“下一项”保留的是首轮测量时的计划。

## 本轮实测

iPhone12,1、iOS 16.5.1，主屏 828×1792，自己的 Go CLI、SDK 和源码运行。Android 2b93586 未连接。本轮不重启第三方 App，不注入输入，不创建副屏。

新增可重放程序 `examples/performance-baseline`。基线提交为 `0a9e647`，先执行三轮原实现，再执行三轮修改后实现。最后追加一次带公开接口结果断言的完整运行，不纳入前三轮平均。每轮目标 5Hz 的阶段执行 25 次；饱和截图和合成模板阶段最多 100 次，实际短于标称时间，不能当作持续压力测试。设备日志时钟与电脑不同，本记录使用电脑日期。

| 项目（三轮均值） | 修改前 | 修改后 |
| --- | ---: | ---: |
| 全屏颜色计数 CPU（100%=一个逻辑核） | 19.22% | 16.78% |
| 各轮全屏颜色计数 P50 耗时的平均值 | 48.77 ms | 44.31 ms |
| 25 次全屏颜色计数累计 Go 分配 | 277.54 MiB | 135.94 MiB |
| 同阶段 GC 次数 | 24.33 | 11.67 |
| 全屏截图累计 Go 分配（对照项） | 277.55 MiB | 277.55 MiB |
| 256×256 区域颜色计数累计 Go 分配 | 147.86 MiB | 141.61 MiB |

全屏颜色计数 CPU 相对下降约 12.7%，P50 耗时下降约 9.2%，累计分配下降约 51.0%。同一图像读取路径仍有完整采集成本；小区域截图并没有相同比例的耗时下降。合成模板匹配耗时基本不变，这是未修改路径的对照。

**累计分配不是常驻内存。** 本轮 RSS 没有稳定下降，不能宣称降低了整机内存、发热或耗电。固定顺序、屏幕内容、温度及系统任务均可能影响 CPU/延迟，因此这些是本机短时样本，不能外推到多屏或其他设备。

## 修改与正确性

仅修改 iOS `images.GetColorCountInRegion` 的内部扫描：直接读取不可变帧，避免先调用公开截图接口复制像素。新增 `sdk/internal/colorcount` 负责带行跨度的只读区域扫描；保留原有颜色解析、偏色、零边界、裁剪和返回值。公开 `CaptureScreen` 仍返回独立可修改像素。SDK 对外签名不变。

- Windows 主机测试：400 个确定性随机区域对照，包含非零原点和带行填充的 SubImage；重叠颜色只计一次，忽略 alpha，检查空图、越界、反向区域及扫描零分配。
- 主机 `internal/colorcount`、`internal/framebuffer`、`internal/vdisplayhost` 测试通过。
- 真实 ARM64 编译、链接、上传和运行通过。
- 手机公开接口断言通过：全屏 1,483,776 像素、偏移区域 13,266 像素、超过最大边界的裁剪、负坐标及反向区域。使用覆盖所有 RGB 的偏色及重复颜色选项，排除“总返回 0”或重复计数。
- 合成模板匹配三轮各 100 次，已知坐标断言通过。

性能阶段的普通颜色计数只测调用开销，不能用其 Failures=0 代替正确性证明；上述公开接口断言单列。饱和截图包含缓存命中，不是新鲜画面 FPS。CPU 仅本进程，不含目标 App、GPU 和系统 compositor；Go 分配也不包含 C/Objective-C 内存。

`sysmontap` 本机没有输出指标，不能声称取得整机或各 App CPU。已保留电池接口原始指标，短时温度变化不用于证明节能。日志、原始指标在忽略目录 `out/performance/20261209-baseline`；无会话密钥的数值结果另存 `PERFORMANCE-results-20261209.json`。测试脚本已经自然结束。

## AutoGo 2.0.9 源码核对

以下相对路径均位于 `third_party/autogo-reference/releases/2.0.9/20261209-readable/`，只说明源码存在，不代表本轮运行过 AutoGo 或测得它的性能。

| 本地参考路径 | 已确认机制 | 对我们的意义 |
| --- | --- | --- |
| `embedded/archive-03/AutoGo/core/screen_frame_android.go` | 16 个锁分桶、15ms 复用窗口、帧 sequence、spare 缓冲；标记已暴露的帧，避免复用仍可能被读取的像素 | 复用必须带所有权约束，不能简单把公开截图放回池 |
| `embedded/archive-03/AutoGo/core/screen_frame_ios.go` | 短时帧缓存、主屏 dirty/epoch/geometry 判断、公开截图独立副本 | 我们已有同类逻辑，不能把重复实现算新增优化；缓存不能无限延长 |
| 上述两个文件的 `ReadScreenColors` | 在同一代帧读取多个颜色点，不复制整帧 | 适合进一步核对批量比色，保持多点在同一帧 |
| `embedded/archive-03/AutoGo/images/images.go` | 区域颜色计数仍调用 CaptureScreen 后扫描；资源找图使用已解码的 ImageNRGBA | 区域计数仍有减少内部复制的空间；资源预解码我们已经使用 |
| `java-runtime/sources/com/autogo/server/vdisplay/NativePreview.java` | TextureView、Surface 和按显示 ID 的 Mirror | 预览优先保留系统显示合成链，不额外做 CPU 截图上传纹理 |
| `java-runtime/sources/com/autogo/server/Utils/Utils.java` | 每显示资源对象、图像处理线程及关闭清理 | 性能与生命周期一起核对，防止空闲线程和未释放 Image 持续占用 |

JNI 及原生库未全部从可读源码核实的路径不能推定为零复制。我们 Android 当前 `VirtualScreens.read` 已调用 acquireLatestImage，不能再把这一点列为待新增功能。

## 成熟方案与后续测量

1. Android 图像消费遵循 [ImageReader 官方说明](https://developer.android.com/reference/android/media/ImageReader)：使用最新帧、及时释放旧 Image，并确保队列有足够余量；maxImages 不能仅凭直觉压到 1。先测持有 Image 数量和积压，不重复改已有的 acquireLatestImage。
2. 控制预览延迟参考 [scrcpy 视频说明](https://github.com/Genymobile/scrcpy/blob/master/doc/video.md)：明确帧率、分辨率和缓冲策略。只读原始预览帧可保留最新值；H.264 不能随意丢参考帧，发生丢弃需处理关键帧及解码恢复。录像/需要逐帧的消费方采用独立策略。
3. iOS 视频下一项优先测缓冲池。自己的 `sdk/core/encoder_ios.m` 在 agov_avc_frame 内每次 CVPixelBufferCreate；[Apple 官方说明](https://developer.apple.com/documentation/corevideo/cvpixelbuffercreate(_:_:_:_:_:_:)?language=objc)建议频繁创建释放像素缓冲时使用 CVPixelBufferPool。先建立相同分辨率、帧率、码率的编码基线，再按编码会话管理池，正确处理异步编码持有、尺寸变化与释放；当前尚未修改。
4. 查找颜色、找图的内部只读路径可继续评估去除截图副本；保留公开返回值的独立所有权。任意调用方传入的可变模板不能仅按 slice 地址缓存；资源模板优先使用已有的预解码入口。
5. ImGui 先测纹理创建、更新和帧调度；只对纹理尺寸/格式未变且生命周期明确的对象复用。没有真实负载证据前不引入新渲染框架。
6. 最后做 1/3/5 屏、显示/隐藏预览、识别开/关、编码开/关的矩阵；补充慢消费者、销毁恢复和至少 30 分钟的温度/CPU/内存观察。本轮没有这些结果，也没有声称解决五屏发热。

便携版和安装 IPA 尚未因本次性能修改重新发布。本轮显式让 CLI 使用 v3 维护源码验证，不以旧便携资源的版本标记代替源码一致性。
