# iOS 副屏第二轮优化

日期：2026-12-09。保持公开 API、displayId、触摸链路和跨 App 接管逻辑不变，只修改宿主图像处理。

## 参考核对

核对本地 `third_party/autogo-reference/releases/2.0.9/20261209-readable` 的提取记录：`embedded/archive-03/AutoGo/core/core_ios.go` 链接 STKit，副屏输入通过带 displayId 的 vdisplayRequest 下发。`core/screen_frame_ios.go` 可读参考中有 15ms 的成功采集复用窗口、不可变帧、按屏加锁和失效清理。该文件的来源及哈希保留在该目录 inventory.json。

这些可读材料不足以证明原版 STKit 实际使用哪种 IOSurface 池，或原版宿主如何共享预览和编码的原生缓冲。旧 2.0.4 的反汇编不是 2.0.9 实现证明；不能将我们的优化描述成原版已验证的内部实现。本轮没有复制编译好的 STKit。

## 本轮源码

`runtime/app/display_host.m`：

- 本地、scale=1 的 UIKit 副屏直接绘制到调用方的 RGBA/BGRA 缓冲，省去生成 UIImage 后再绘制一次的中间路径。坐标转换及不透明黑色背景与旧路径一致。
- 预览的 UIGraphicsImageRenderer 按副屏保存，尺寸或 scale 变化时替换；不缓存 UIImage，不因读取延长帧寿命。
- FrontBoard 跨 App 图层保留合成器采集；没有用 renderInContext 替换其远端内容采集。
- 其他 scale 沿用原路径。没有共享调用方可修改的像素存储，没有放松源身份和代次校验。

之前的预览代码已通过 wantsFrame 排除隐藏、最小化和直接托管视图，且隐藏后有 displayLink 清理。本轮没有重复增加这套机制。

## 编译及真机对照

自己的 Go CLI 从源码交叉编译，在 iPhone12,1 / iOS16.5.1 执行，不安装新 IPA、不重启第三方 App。

720×1280、自有固定红绿蓝 UIKit 副屏，15 FPS、目标 1.5Mbps，三轮各约5秒。基线是前一轮 BGRA 优化后的结果：

| 指标 | 本轮前 | 本轮后 |
| --- | ---: | ---: |
| 平均每轮进程 CPU 时间 | 1.661s | 1.449s |
| 每轮输出帧数 | 75 / 75 / 75 | 75 / 74 / 75 |
| 每轮 Go 分配 | 约264MiB | 约263MiB |

CPU 时间约减少12.8%；Go分配的微小差异主要受少一帧影响，不能当作内存优化收益。没有测到或宣称原生分配/RSS下降的具体数值。

- 新路径 H.264 实际解码224/224帧；验证尺寸、红绿蓝区域及上白下黑方向标记。
- 新增 `examples/secondary-performance/local_copy_check_ios.m`：调用真实宿主的旧 UIImage 路径和新缓冲路径，比较三种尺寸的 RGBA/BGRA 活跃像素，含透明图层，逐字节一致。另一次完整运行通过该检查。
- 前轮四方向、透明度、实际 VT 缓冲池检查仍通过。
- CLI `go test ./...` 通过。

数值见 [结果 JSON](PERFORMANCE-vdisplay-results-20261209.json)。原始日志和图片在忽略目录 `out/performance/20261209-ios-batch/secondary-direct*`，不提交个人画面。

## 尚待优化和验证

跨 App 的 IOSurface 池复用、原生帧直接接编码池、多个消费者合并取帧尚未实现；需设计持有引用、合成完成同步及失效规则，避免重用仍在读取的表面或返回旧截图。本轮收益仅证明本地 UIKit 路径，不能外推到抖音、微信或多屏温升。渲染器复用已编译，但本轮编码基准不显示预览，因此没有单独量化其预览收益。代码尚未提交或同步便携 IDE。
