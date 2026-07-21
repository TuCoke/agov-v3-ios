# AutoGo H.264 视频流投屏机制(基于 云控demo)

> 来源:`E:\hb\qq\云控demo\云控demo`(艾琳云控 v3.0),已跑通的真实实现。
> 本文记录 AutoGo **未公开的 `core` 包**如何做 H.264 硬编码推流,以及浏览器端如何解码,供后期自研群控复用。

## 1. 全链路数据流

```
Android 编码器(MediaCodec, 硬件 H.264)
   │  编码后裸 NAL 数据,经 JNI 回调进 Go
   ▼
core.H264StreamSetCallback(fn) 注册的回调 fn(data []byte)
   │  每帧封: [1字节协议头 0x00] + [H264 NAL]
   ▼
gorilla/websocket 二进制帧 → WebSocket
   ▼
浏览器 ws.onmessage(ArrayBuffer)
   │  读协议头 → 0x00 走视频, 0x01 走截图
   ▼
解析 NAL 起始码 → 提取 SPS/PPS → WebCodecs VideoDecoder.decode
   ▼
VideoDecoder output(frame) → canvas.drawImage → 屏幕
```

## 2. `core` 包 API(设备端,Go)

> 注意:demo 里 `AutoGo/core/core.go` 是**占位空实现**(只打印日志)。真正的实现在编译时链接的 AutoGo SDK/`.so` 里,通过 JNI 对接 Java 层的 MediaCodec。占位文件仅用于本地 `go build` 通过、IDE 补全。真机运行时用的是 SDK 内的真实实现。

| 函数 | 作用 |
|------|------|
| `core.H264StreamSetCallback(cb func([]byte))` | 注册回调,底层每编码出一段 H.264 数据就调用一次 `cb` |
| `core.SetEncoderParams(resolution, bitrate, frameRate int)` | 设置编码器分辨率(短边,如 720/1080)、码率(bps)、帧率(fps) |
| `core.StartEncoding()` | 启动编码器。**会阻塞**,demo 里用 `go core.StartEncoding()` 异步跑 |
| `core.StopEncoding()` | 停止编码器 |

依赖:`github.com/Dasongzi1366/AutoGo`(见 demo 的 `go.mod`),H.264 编码属于其 `core` 子包,`media` 模块是另一回事(短信/MP3,非视频)。

## 3. 设备端推流逻辑(demo `video_handler.go`)

```go
// 初始化(main 启动时调一次)
func InitVideoStream() {
    core.H264StreamSetCallback(h264StreamCallback)
}

// 收到 {"type":"video_config","data":{resolution,bitrate,framerate}} 时
func HandleVideoConfig(wsConn *SafeWebSocketConn, data map[string]interface{}) {
    resolution := int(data["resolution"].(float64))
    bitrate    := int(data["bitrate"].(float64))
    framerate  := int(data["framerate"].(float64))

    activeVideoClient = wsConn        // 独占:记录唯一活跃客户端
    core.SetEncoderParams(resolution, bitrate, framerate)
    go core.StartEncoding()           // 异步启动,避免阻塞
    // Fire-and-Forget:不回响应
}

// 底层每帧回调
func h264StreamCallback(data []byte) {
    client := activeVideoClient       // RWMutex 保护
    if client != nil {
        binaryData := make([]byte, 1+len(data))
        binaryData[0] = 0x00          // 协议头 = 视频流
        copy(binaryData[1:], data)
        if err := client.WriteMessage(websocket.BinaryMessage, binaryData); err != nil {
            activeVideoClient = nil    // 发送失败即清活跃客户端
        }
    }
}
```

**独占模式**:同一时刻只推给最后 `video_config` 的客户端;新客户端接管、旧的停;活跃客户端断开时 `CleanupVideoClient` → `core.StopEncoding()`,不浪费编码算力和带宽。

**并发安全**:视频回调可能在多 goroutine 触发,WS 写不是线程安全的,故用 `SafeWebSocketConn`(内含 `writeMux sync.Mutex`)包装;活跃客户端指针用 `sync.RWMutex` 保护;帧计数用 `atomic`。

## 4. 浏览器端解码逻辑(demo `test_api.html`)

关键步骤:

1. **收二进制**:`ws.onmessage`,`event.data instanceof ArrayBuffer` → 读首字节协议头,`0x00`=视频、`0x01`=JPEG 截图,`payload = bytes.slice(1)`。
2. **解析 NAL**:扫描起始码 `00 00 00 01`(或 3 字节 `00 00 01`),切出各 NAL 单元。`nalType = nal[0] & 0x1F`:`7`=SPS、`8`=PPS、`5`=IDR 关键帧、`1`=P/B 帧。
3. **提取 codec 串**:从 SPS 的 `profile/compatibility/level`(nal[1..3])拼出 `avc1.PPCCLL`(如 `avc1.640028`)。
4. **配置解码器**(需 SPS+PPS 都到齐后):
   ```js
   videoDecoder = new VideoDecoder({
     output: frame => { canvas.width=frame.displayWidth; canvas.height=frame.displayHeight;
                        ctx.drawImage(frame,0,0); frame.close(); },
     error:  e => console.error(e),
   });
   videoDecoder.configure({ codec, optimizeForLatency:true, hardwareAcceleration:'prefer-hardware' });
   ```
5. **逐帧解码**:
   ```js
   const chunk = new EncodedVideoChunk({ type: isKeyFrame?'key':'delta',
                                         timestamp: Date.now()*1000, data });
   videoDecoder.decode(chunk);
   ```
   首个 IDR 若不带 SPS/PPS,需手动拼 `[00000001][SPS][00000001][PPS][00000001][IDR]` 再喂解码器。

**环境要求**:Chrome/Edge 94+(WebCodecs `VideoDecoder`)。硬解优先、低延迟模式。

## 5. 已知问题 / 生产要补齐(来自 demo 自带分析文档)

- **参数解析无校验**:`data["resolution"].(float64)` 等直接断言,格式不对会 panic → 加 `, ok` 判断和 `SendError`。
- **前端时间戳**:用 `Date.now()*1000` 而非真实 PTS,可能影响帧序/AV 同步 → 用递增或服务端下发的时间戳。
- **解码队列积压**:接收快于解码会爆内存 → `if (videoDecoder.decodeQueueSize > N) 丢帧/降码率`。
- **SPS/PPS 丢失**:弱网下若首个关键帧前 SPS/PPS 丢包,需能重新请求关键帧(编码器强制 IDR)。
- **安全**:demo `CheckOrigin` 全放行、无鉴权、明文 ws → 公网必须加 token/wss(见架构文档第六节)。

## 6. 与官方文档能力的关系

- `images.CaptureScreen`(官方 `images` 模块)= **逐帧 JPEG 截图**,demo 的 `screenshot` 命令走这条(协议头 `0x01`),适合低频抓单帧/给识别用。
- `core` 的 H.264 = **连续视频流**,适合实时投屏。两者独立并存,截图不影响视频流。
- 官方 `vdisplay` 支持虚拟屏幕并可指定 `displayId`;`core` 编码是否支持指定虚拟屏 `displayId` 推流,demo 未体现,需向 SDK 求证(多开并行投屏时关键)。
