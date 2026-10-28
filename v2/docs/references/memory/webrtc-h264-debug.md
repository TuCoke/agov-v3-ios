---
name: webrtc-h264-debug
description: WebRTC投屏真机联调实锤:黑屏根因=IDR不带SPS/PPS(+帧对齐),修法在agent/webrtc/publisher.go;无头订阅端(server/cmd/headless)绕开浏览器定位;构建坑checklinkname/lppocr
metadata:
  type: project
---

2026-08-27 首次真机联调 WebRTC 投屏(方案 A2),黑屏。**用自研无头订阅端逐层定位、非猜测**,连修两个 agent 侧 H.264 坑才出画面。

## 用成熟/平台机制,别手搓(用户强调:参考成熟代码,别遇到就改)
每个坑都锚到标准解,不是临时补丁:

1. **IDR 自带 SPS/PPS —— 主力在编码器侧(平台正规解)**:根因=MediaCodec **只在流开头发一次 SPS/PPS**,之后 IDR 都裸奔(实测 534 IDR 只配 5 参数集),而 WebRTC 观众随时加入,拿到裸 IDR 解不了码→全黑(WS 靠服务端 GOP 缓存兜、WebRTC 没有,所以**只黑 WebRTC**)。**正规修法=Android 官方开关 `MediaFormat.KEY_PREPEND_HEADER_TO_SYNC_FRAMES`(API 26+)**,让编码器原生给每个 IDR 前置 SPS/PPS——已加在 `agent/utils/VideoEncoder.java` 的 configure(改了要 `agent/utils/build.bat` 重编 utils.dex)。**Go 侧 publisher 的 SPS/PPS 注入降为兜底**(少数编码器不认这个 key 时才补;编码器已带则 auHasSPS=true 不重复补)。真机 headless 验证 IDR=SPS(每帧都带)。
2. **帧对齐**:pion 的 `TrackLocalStaticSample.WriteSample` 要求**每次是一个完整帧(access unit)**——据此定 RTP 时间戳+marker 位。采集 chunk 不保证一帧,直接喂→时间戳/marker 乱→`videoWidth=0` 全黑。**修法**:按 NAL 累积,遇 VCL(type 1~5)即 flush 一帧。真实 chunk 结构(真机实测):`[7 8]`(参数集单独一个 chunk 不 flush)→`[5]`(裸 IDR)→`[1]`(P),靠 au 跨 chunk 累积到 VCL 才 flush。
3. **低延迟(观看端 jitter buffer)**:WebRTC 默认为抗抖动缓冲 100~500ms,实时操控要压到最小。**标准旋钮**:接收端 `RTCRtpReceiver.jitterBufferTarget=0`(Chrome114+)/`playoutDelayHint=0`(老私有),已加在 `useWebRTC.ts` 的 ontrack。编码器侧本就 `priority=0`(realtime)+`latency=1`(VideoEncoder.java)。
4. **发布端瞬态、订阅端持久(成熟 SFU 恢复模型)**:原来 agent 掉线→`tearDownStream` 连观众 PC 一起拆,永不自愈;且 WebRTC 观众不走 `c.subs`,WS 那套重连 resub 看不到它们。**修法**:发布端断开只 `onPublisherGone`(关发布 PC、保留观众+转发 track、不删流);`hub.AddDevice`(agent 重连)据 `Gateway.HasViewers` 重新 `StartPublish`,新发布端接同一条 forward track,观众无感恢复。真机验证:观看中杀 agent+8 秒后重启→server 出第二次"收到 agent 视频轨"、headless 全程不断收帧✅(3 秒快速闪断有 ICE 竞态,生产不会那么快重启)。

## 定位方法(关键:绕开浏览器)
浏览器不稳(页面反复重载 → WS `1001 going away`,会话活不过 1 秒,来不及渲染),且看不到内部。**写了无头 pion 订阅端 `server/cmd/headless`**(程序化"浏览器"):连 client WS(`?token=<租户token>`)→ 发 `webrtc_start` → 收 server 的 offer→answer → OnTrack 收轨 → **周期发 PLI 请求关键帧**(必须,否则静止屏只有 P 帧)→ 逐包解析 NAL 类型。稳连 15 秒不断,精确报 `IDR/P/SPS/PPS` 计数——**一眼看出"收到 IDR 但 SPS=0"**。配套 `scratchpad/h264parse` 扒 Annex-B 文件结构。`h264writer` 在见到关键帧前不写任何字节(0 字节≠没收到,是没 IDR 或 IDR 缺参数集)。

## 构建坑(agent NDK cgo)
- **`-ldflags -checklinkname=0`**:pion 在 Android 依赖 `wlynxg/anet`(枚举网卡),它用 `//go:linkname` hack `net.zoneCache`,Go 1.23+ 收紧 linkname 报 `invalid reference to net.zoneCache`,关掉该检查。已补进 `client-portable/build-portable.ps1`。
- **`-lppocr`**:CGO_LDFLAGS 必须带(run.bat 漏了,build-portable.ps1 有);少了 undefined symbol。

## 联调状态
server/前端/agent 三端 WebRTC 已跑通链路(无头订阅端稳收媒体);**帧对齐 + SPS/PPS 两修已改好,待重编 agent 部署后浏览器验画面**。设备非 root、走 LAN(192.168.1.3,WebRTC UDP 直连)、token `b1094…`=kehu3 租户。见 [[webrtc-video-migration]]、[[video-static-idr-hold]]。
