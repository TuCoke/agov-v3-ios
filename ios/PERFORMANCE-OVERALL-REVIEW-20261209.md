# iOS 整体性能审查与统一改造方案

范围：v3 iOS 源码；不包含 Android 和 IDE 应用修改。此次只审查、记录，不继续零散修改运行逻辑。审查日2026-12-09。以下是本次读取源码后确定的热点和待测项，不代表所有公开API都已完成性能测试。

## 总体结论

主要问题是各模块独立取帧、转换、复制和调度。继续局部加缓存容易叠加内存占用和旧帧风险，应先统一内部帧的所有权、来源代次、消费者和调度，再改具体算法。公开Go签名、截图可独立修改的语义、displayId输入坐标均不变。

现有短时证据：计算器120帧828×1792截图累计Go分配1371.29MiB、GC62次；含等待和像素校验耗时8.345秒。该分配量约等于每帧两份原始像素，不代表同时驻留这么多内存，也不等同于泄漏。原始帧828×1792×4约5.66MiB。

## 完整清单

| 编号 | 位置/证据 | 需要统一解决的问题 | 优先级 |
| --- | --- | --- | --- |
| F1 | sdk/images/images.go：screenImage、CaptureScreen | 内部缓存帧和公开截图副本分开是必要的；OCR/YOLO等内部调用公开截图又复制一份。内部消费者改用只读帧借用，公开截图继续复制。 | P0 |
| F2 | sdk/internal/vdisplayhost/capture_ios.go、framebus/frames.go、images.receiveFrame | 回退帧分别发给缓存sink和同步等待者，条件同时成立时存在重复复制路径。一次拥有像素，多个只读消费者共享；生命周期事件不能被丢弃。 | P0 |
| F3 | runtime/app/display_host.m：render、refreshVisibleDisplays、capture | 预览、同步截图、编码可分别触发绘制。引入按屏的采集协调器，合并同一来源和同一新鲜度要求的请求，保留显式刷新/失效优先。远端托管预览本身不应被误算成截图采集。 | P0 |
| F4 | sdk/core/encoder_ios.go：encoderPixels；encoder_ios.m：agov_avc_frame | 副屏仍有Go BGRA整帧分配，再复制到VT池；改为原生按屏帧租约到编码器，确保VT异步使用结束前不能复用。 | P0 |
| F5 | runtime/app/display_host.m：captureSurface | 已实现每屏同步表面复用，但缺少命中/回退/重建计数和全进程预算。每屏16MiB上限并不约束所有屏的总和。添加总预算和内存压力回收。 | P0 |
| Q1 | runtime/app/display_host.m：reserveFrameBytes、capture | 已有8帧/128MiB上限；当前媒体队列在send前归还配额，未覆盖整个发送生命周期。需要核算正在发送、队列、采集、缓存、编码在途各自所有权和总预算。 | P0 |
| Q2 | runtime/app/frame_pipe.m、socket_io.h | 每帧接收malloc/free；发送/接收为阻塞循环，需补测慢消费者、停止和断线时的延迟。复用接收工作区与取消机制，不能破坏分帧和epoch校验。 | P1 |
| E1 | sdk/core/encoder_ios.go 对比 video_ios.m | 两条编码实现的恢复能力不一致：video_ios.m有pending上限、无输出检测、关键帧和重建策略；encoder_ios.go主要依赖提交返回值。统一策略，避免维护两套不同的恢复行为。 | P0 |
| E2 | sdk/core/encoder_ios.go：全局avcOwner；internal/idehost/server.go：video锁 | 当前该路径只允许一个活动编码会话。多预览不等于多路视频编码。先明确会话并发契约，再设计按屏会话及总硬件编码预算，不能直接移除全局锁。 | P1 |
| E3 | internal/idehost/server.go：encode | 队列为4个包，满时结束流；按包数量不限制大关键帧的总字节。需要字节+时延预算、慢端降速/重连及重新请求关键帧。H.264不能随意丢P帧后继续输出。 | P1 |
| E4 | core/encoder_ios.m回调→C.GoBytes→HTTP Write | 包装Annex B和C→Go复制仍存在。先测编码包复制与原始帧开销占比，再决定是否改，不优先冒险跨异步回调借用C内存。 | P2 |
| S1 | core/streambridge_ios.m：30Hz rawTimer；encoder_ios.go：ticker；video_ios.m：timer | 原始帧回调与两条视频路径各自可启动采集；需要一个采集源、按消费者需求派发，输入和停止事件优先。 | P0 |
| S2 | runtime/app/display_host.m：主线程绘制、dispatch_sync；uiacc/uiacc.go：sweepMu | 主线程承担布局/绘制/命令，AX调用又全局串行。多屏需错峰、每周期工作预算、公平排队和超时计量。UIKit操作不能盲目搬到后台，AX锁不能未验证就取消。 | P1 |
| U1 | uiacc/uiacc.go、internal/axpoll/policy.go | 已按屏共享采集器、成功10Hz、失败退避；低变化/低关注度的屏仍需考虑降频，活跃等待可短时提频。保持节点token、代次和失效判断。 | P1 |
| V1 | native/vision/yolo.cpp、ppocrv5.cpp；sdk/yolo/yolo.go | YOLO默认按big CPU数量开线程，PPOCR识别行也并行。与找图、编码同时运行可能叠加；统一推理并发和线程预算，避免仅限制单个模型锁。 | P1 |
| V2 | sdk/yolo/yolo.go：detect | 每次RGBA转RGB分配w×h×3，并分配1024个检测框。利用已有实例互斥锁复用私有工作区，尺寸变化重建；不能复用对外返回结果。 | P1 |
| V3 | sdk/ppocr/ppocr.go：ocr | 截图副本、非紧密stride打包、JSON结果转换。优先消除内部截图副本、按模型复用预处理工作区，再测JSON成本。 | P1 |
| V4 | sdk/images/template_match.go；internal/matchwork | 已有限并发和score工作区；进一步测模板解码和灰度重复计算。模板[]byte可被调用方修改，不能仅按地址做缓存。 | P1 |
| V5 | sdk/opencv、native/vision | 建立大图/小ROI/多模型同跑基准后，再决定ROI下推、预处理融合。避免原生Mat与Go图像反复转换；没有性能数据时不宣称OpenCV本身慢。 | P1 |
| R1 | ios/imgui/renderer.mm：create_texture；sdk/imgui/backend.go | 纹理创建上传和每帧回调集合复制需单独测。复用纹理/局部更新、回调注册变更时重建快照；注意GPU提交后仍可能引用纹理。 | P2 |
| R2 | runtime/app/display_host.m、sdk/internal/vdisplayhost/preview_ios.m | 已复用本地renderer，隐藏/最小化wantsFrame和displayLink清理已存在；剩余重点是多屏错峰与预览尺寸匹配，不能降低识别源分辨率或重复实现已有隐藏逻辑。 | P1 |
| L1 | 场景、帧缓存、VT、socket、AX、纹理各资源 | 建立统一销毁顺序、断线取消和预算统计，测多次创建销毁后基线回落；Go堆、原生RSS、IOSurface、Metal和VT分别记账。 | P0 |
| L2 | files/resource/https/media/webui等非图像接口 | 本轮未发现可用实测证明的首要瓶颈；纳入资源读取、连接复用、日志和UI生命周期回归，不为了“全部优化”擅自重写标准库或低频接口。 | P2/测量优先 |

## 一个统一内部设计

1. 按displayId建立SourceSession，绑定epoch、generation、context、几何信息、像素格式和帧序号。输入、节点、截图共用来源身份，不能把主屏当作失败回退。
2. CaptureCoordinator统一采集请求，记录完成时间。已有15ms成功采集复用窗口不可因读取延长；点击、换场景、销毁和断线的失效优先级高于缓存命中。
3. FrameLease持有不可变帧及释放动作。内部识别只读借用；公开CaptureScreen按ROI复制独立像素；预览和VT分别持有租约直到实际消费完成。
4. 帧池区分预览、同步复制、编码在途，不把正在编码的表面交回可写池。按尺寸/格式分桶，按总字节限制，响应内存压力。
5. 调度器统一采集和推理工作预算；每屏公平排队。显示窗口大小只影响预览输出，不改变源分辨率和输入坐标。
6. 输出队列分别限制帧数、字节与等待时间；取消/销毁不等待无限期阻塞。视频回收需遵守关键帧依赖，控制事件单独处理。

## 实施顺序（按依赖合并改造，不逐个打补丁）

- 阶段A：先加计数与耗时，建立总分配/驻留预算和生命周期账本（F5/Q1/L1）。确认每个公开入口实际走的采集、编码路径，防止测错分支。
- 阶段B：一次打通帧所有权、回退帧去重、内部ROI与消费者共享（F1/F2/F3）。输出一致性与取消优先于性能数字。
- 阶段C：原生帧租约进VT、两条编码路径复用同一恢复策略和队列策略（F4/E1/E3/S1）。保留公开兼容包装。
- 阶段D：多屏调度、AX轮询和推理预算、模型工作区及预览纹理复用（S2/U1/V1–V5/R1/R2）。
- 阶段E：单屏/三屏/五屏和网络异常的整链路回归，不再将单个函数跑分当成整机结果。

## 统一验收矩阵

- 负载：静态页、连续滚动、视频；主屏/自有UIKit副屏/跨App副屏分别记录。
- 规模：1/3/5屏；预览开/关、截图+找图+OCR/YOLO+视频混合调用。
- 长度：短时对照每种三轮；持续负载至少15分钟；创建销毁至少50轮。基线与改后同帧率、分辨率、码率及页面。
- 指标：每阶段P50/P95、主线程排队、采集/缓存/回退/复用命中、丢帧、输入响应、Go alloc/GC、原生RSS/峰值、表面和编码在途字节；记录thermalState。不要把瞬时温度或电量变化直接当功耗结论。
- 正确性：颜色/透明度/旋转/stride/ROI、旧截图不可变；节点与像素都属于目标App；主屏隔离、停止/断线无旧帧和悬空触摸。
- 异常：慢消费者、断开连接、锁屏/后台/恢复、尺寸与场景变化、创建失败回滚。分别记录失败和恢复时间，不能用旧缓存掩盖失败。
- 预期门槛：功能和身份校验不能退步；内存预算必须有上限；比较采集分配和延迟，发现吞吐/延迟取舍须公开记录，不预先承诺具体降幅。

## AutoGo参考边界

本地提取的2.0.9可读参考有按屏缓存、短窗口复用与失效处理，STKit原生内部并非完整可读源码。不能据此声称它已采用共享IOSurface、GPU零复制、全局推理预算或所有多屏策略。我们的现有机制、源码审查结论与原版已验证行为必须分开记账。

本文件是实施前审查快照；后续改造和真机结果已统一记录在 [本批验收报告](PERFORMANCE-integrated-20261209.md)。候选项不等于必须改写的功能：未证实收益或会改变公开语义的部分，在验收报告中说明保留原因。
