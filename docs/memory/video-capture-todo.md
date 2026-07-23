---
name: video-capture-todo
description: 投屏视频源现用 screenrecord(有局限);升级路=自研 MediaCodec+VirtualDisplay;代码已留好接口切换位
metadata:
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-23T07:09:56.308Z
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
- **现状**:找图走 `capture.ScreencapGray/RGB`(`/system/bin/screencap` 一次性截图,~150ms/次)。偶发找图够用。
- **AutoGo 做法**:Java 侧连续抓帧 → **ashmem 共享内存** → Go 零拷贝读最新帧(`[宽][高][RGBA]`)。写入侧闭源(`libashmem.so`),不可抄。
- **成熟升级方案(高频找图/连续识别时再上)**:**官方 `android.os.SharedMemory`(API27+)+ Java `ImageReader` 连续抓帧**,fd 经桥 socket 传(SCM_RIGHTS),Go cgo `mmap` 读。**别手搓 ashmem、别用 minicap(老化+按版本配.so)、CV 不必解 H264。** 核心仍在 bin(mmap 读),不违背"核心在 bin"。API<27 用 `MemoryFile` 兜底。
