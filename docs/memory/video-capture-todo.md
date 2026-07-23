---
name: video-capture-todo
description: 投屏视频源现用 screenrecord(有局限);升级路=自研 MediaCodec+VirtualDisplay;代码已留好接口切换位
metadata:
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-23T09:01:01.965Z
---

**决定(用户 2026-07-23):视频源现用 `screenrecord`,大概率后期要改;先记录 + 代码留好切换位,方便快速换。**

**现状(生产 agent)**:`agent/capture/capture.go` 的 `H264Stream` = `/system/bin/screenrecord --output-format=h264 --size … --bit-rate … --time-limit 180 -`,读裸流按 NAL 边界切、走 WS 二进制帧发。

**screenrecord 优缺点(MI 5X A8.1 实测)**:
- 优:零依赖(系统自带)、简单、内部走硬件 MediaCodec、真机跨 ROM 稳、可见可调试。
- 缺:①`--output-format=h264` 是**隐藏 flag**(8.1 的 `--help` 没列,但实测 EXIT=0、出 `00000001 67`=SPS 有效;个别 ROM/**模拟器**可能没有或出不了帧)②**180s 硬上限**须重启(重启有小断点/等关键帧)③**仅主屏**(无多屏/VirtualDisplay)④延迟偏高(录制工具非低延迟直播)⑤转屏花屏、改分辨率/码率须重启⑥新观众要等下个关键帧(已用服务端关键帧缓存兜,见 [[video-static-idr-hold]])。

**升级路(后期大概率做)**:需要「多屏 / 低延迟 / 按需关键帧 / 模拟器也稳」时,**自研 `VirtualDisplay + MediaCodec`**(native `AMediaCodec` 或 Java 侧,H264 经 socket 给 Go)——对标 AutoGo 那套(它 `StartEncoding(displayId)` 回调式,**已闭源不可抄**,只能自研,见 [[autogo-core-video-disabled]]、[[autogo-architecture]])。⚠️视频编码天生要框架/系统,**放不进纯 Go bin**(找图能、视频不能)。

**已留好的切换位(代码)**:`agent/capture/capture.go` 定义了 `VideoSource` 接口(Start/Stop/Running)+ `NewVideoSource()` 工厂(**唯一切换点**);`core.Session.video` / `core.Ctx.Video` 已改用接口类型。**升级时只需:①新写 `mediacodecStream` 实现 VideoSource;②把 `NewVideoSource()` 返回值换成它。上层零改动。**

---

## 另:找图取帧(不同于投屏,别混)
"投屏视频"是给人看(H264);"找图取帧"是给 CV 用(原始 RGBA)。二者需求不同。

**AutoGo 高频秘密(源码实锤,核心原理)**:后台常驻一块「活帧」,所有识别都从活帧裁,不各自截屏。
- 调用链:`images.init` → `utils.Send("screenShotInit")` 让 Java 侧持续抓屏 + Go `readImage()` 每 10ms 从 **ashmem** 读最新帧 → `capimg`(零拷贝)。
- 所有识别读同一块 `capimg`:`Pixel/CmpColor = capimg.At(x,y)` 瞬时;`FindColor / opencv.FindImage / ppocr.Ocr = CaptureScreen(区域)` 从 `capimg` 零拷贝裁——**不是 screencap**。
- ⟹ 每次识别都是"读内存里那张永远最新的帧",几乎零延迟——这才撑得起高频(游戏/连续识别)。写入侧闭源(`libashmem.so`),不可抄。

**我们的现状 + 差距**:
- 每次找图/找色/截图都现 `screencap`(起进程 ~150ms,`capture.ScreencapGray/RGB`),**无活帧**。偶发识别够用,高频循环会被 screencap 拖死。
- **好消息(优势)**:我们的 `FindColor/FindImage/Pixel/CmpColor` 全**无状态**(第一参传 rgb/gray buffer,见 `agent/images/color.go`、`images.go`),天生适合接活帧——有活帧喂进去即可,**识别算法一行不改**。

**成熟升级方案(高频找图/连续识别时再上)**:**官方 `android.os.SharedMemory`(API27+)+ Java `ImageReader` 连续抓帧**,fd 经桥 socket 传(SCM_RIGHTS),Go cgo `mmap` 读;Go 侧后台 reader 维护活帧 buffer,`find_*/screenshot` 改读活帧(带"没开活帧回退 screencap"兜底)+ `start_capture/stop_capture` 开关省电。**别手搓 ashmem、别用 minicap(老化+按版本配.so)、CV 不必解 H264。** 核心仍在 bin(mmap 读),不违背"核心在 bin"。API<27 用 `MemoryFile` 兜底。

**决定(用户 2026-07-23,已反转 → 现在要做):** 用户明确要"高性能找图找色 = Scope B,连活帧一起上",目标游戏级高频(30+/秒)。之前的"先不做"作废。落地按上述成熟方案(SharedMemory API27+ + ImageReader,别手搓 ashmem/别用 minicap)。⚠️仍**不许用"截图短时缓存"充数**——循环里屏在变,缓存帧会陈旧误判,是正确性 bug;活帧是"永远最新的帧"才对。分阶段:P1 匹配层(region/mask/彩色/NEON)+ 接 MCP(用现有按需 screencap 就能测);P2 活帧管线(Java ImageReader→SharedMemory→fd 过 socket→Go mmap,find_* 读活帧带 screencap 回退 + start/stop_capture 开关);P3 高频找图循环/wait-for-image。见 [[architecture-scope]]。
