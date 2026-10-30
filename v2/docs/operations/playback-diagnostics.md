# 浏览器投屏卡顿诊断

普通 `/console/` 保持原有 worker 播放。诊断入口只影响当前页面，不修改账户、手机或服务配置：

- `/console/?rtcdiag=1`：当前 worker 播放，逐秒记录接收与绘制信息。
- `/console/?rtcdiag=1&video=native`：原生 video 播放，对照网络条件相近时的表现。

浏览器控制台的 `[rtc-diag]` 为接收统计；`[video-diag]` 为 worker 解码、绘制和等待关键帧统计。只在显式开启诊断时输出，不上传到服务器，不包含令牌、SDP、ICE 地址或业务内容。手动保存记录时仍应视为内部运维数据。

`bufferMs` 依据相邻两次 `jitterBufferDelay` 与 `jitterBufferEmittedCount` 的差值计算区间平均值；无数据时为 null，不能当作零延迟。依据 [W3C WebRTC Stats](https://www.w3.org/TR/webrtc-stats/) 的指标定义。它是浏览器接收缓冲耗时，不能与 RTT 相加推算端到端延迟。

worker 的解码帧间隔、解码队列、呈现队列与等待关键帧状态每秒更新，即使没有新帧也回报零帧率。静态画面低帧率并不能单独证明性能问题，必须结合可逆的界面动画与接收帧数观察。原生与 worker 的 decoded、freezeCount 等字段语义和可用性不同，不能只拿单一指标比较。

连接生命周期由播放器拥有：信令处理器和 PC 就绪之后才发送 webrtc_start；关闭、切设备、信令断线时清理，WS 重连后重新订阅。ICE 在 remoteDescription 就绪之前排队，避免过早添加候选而静默丢弃。

验证应区分：连接是否完成、输入是否到达、画面是否流畅、端到端响应是否及时。健康接口 200 和单次 FPS 正常不能替代后两项。
