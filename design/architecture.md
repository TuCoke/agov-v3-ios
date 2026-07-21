# 远程群控 + AutoGo 自动化 架构方案

> 目标:H.264 视频流投屏 + frp 内网穿透 + AutoGo 脚本执行动作。
> 识别方式:设备端 YOLO 识别点位(高频、低延迟) / 云端大模型识别图片位置(灵活、兜底),通过 WS 下发动作命令。
> 本文档基于 [docs/](../docs/) 下的 AutoGo 官方文档(2026-07 抓取),以及已验证的 `云控demo`(艾琳云控 v3.0,路径 `E:\hb\qq\云控demo\云控demo`)。

## 关键结论(基于 demo 更新)

**AutoGo 有未公开的 `core` 包,原生支持设备端 H.264 硬件编码推流**——不需要 scrcpy / ws-scrcpy。
`云控demo` 已验证的形态:一个 AutoGo 编译的 Go 二进制,在手机(root)上同时做三件事:

1. 起 WebSocket 服务(`:8090`),浏览器直连;
2. `core` 包 H.264 硬编码,把裸 NAL 流通过 WS 二进制帧推给浏览器,前端 WebCodecs `VideoDecoder` 硬解渲染到 Canvas;
3. 收 WS 上行的 JSON 命令(touch/key/text/screenshot/shell/file),用 `motion`/`ime`/`images` 执行。

即"投屏 + 动作 + 截图 + 文件 + shell"全部在同一个二进制里,demo 已跑通。下面的方案以此为地基,补上 **frp 穿透**、**设备主动拨出的群控连接**、**YOLO/LLM 识别闭环**。

## 一、架构总览

```
                        ┌──────────────── 云端服务器(公网) ────────────────┐
                        │  frps          控制平面(WS Hub)      LLM 视觉识别  │
                        │                Web 控制台(浏览器看画面/下发任务)      │
                        └───────▲─────────────────▲───────────────────────┘
                                │ frp 隧道          │ WS 长连接(设备主动拨出,免穿透)
                    ┌───────────┴─────┐            │
                    │ 内网工作站        │            │
                    │ ws-scrcpy       │            │
                    │ frpc / ADB      │            │
                    └──┬────┬────┬────┘            │
                      USB / WiFi ADB               │
              ┌────────▼────▼────▼─────────────────┴─────────┐
              │ 手机 × N                                      │
              │  ├─ scrcpy-server(H.264 编码,画面流)           │
              │  └─ AutoGo 二进制(WS 客户端 + YOLO + motion 执行) │
              └───────────────────────────────────────────────┘
```

两条独立通道,互不干扰:

| 通道 | 用途 | 技术 | 是否需要 frp |
|------|------|------|--------------|
| **视频通道** | 人在浏览器看设备实时画面 | scrcpy-server → H.264 → ws-scrcpy → WebCodecs 解码 | 是(穿透 ws-scrcpy 一个端口) |
| **动作/数据通道** | 下发命令、回传截图/识别结果 | AutoGo 内嵌 WS 客户端,主动连云端 | **否**(出站连接天然穿透 NAT) |

## 二、视频通道:AutoGo 原生 H.264(取代 scrcpy)

**采用 `云控demo` 已验证的方案**,细节见 [h264-video-stream.md](./h264-video-stream.md)。核心:

- 设备端 AutoGo 二进制内 `core.SetEncoderParams(resolution, bitrate, framerate)` + `go core.StartEncoding()` 启动 MediaCodec 硬编码,`core.H264StreamSetCallback(fn)` 注册回调拿到编码后的 H.264 数据(底层由 JNI 从 Java 编码器回调过来)。
- 每帧封成 WS **二进制帧**,首字节协议头 `0x00`=视频流 / `0x01`=截图,其余为裸 H.264 NAL。
- 浏览器端解析 NAL 起始码(`00 00 00 01`),提取 SPS(type 7)/PPS(type 8),用这两个拼出 codec 串(如 `avc1.640028`),`VideoDecoder.configure` 后逐帧 `decode`,输出画到 Canvas。需 Chrome/Edge 94+(WebCodecs)。
- **独占模式**:同一时刻只推给最后请求的那个客户端,新客户端接管、旧的自动停,断开自动 `StopEncoding`。

相比 scrcpy 的优势:无需额外 push scrcpy-server jar、无需 ws-scrcpy 中转服务,视频与动作同源同进程、时序天然一致,部署就一个二进制。

注意点:

- 前端时间戳、解码队列积压、SPS/PPS 未随首个 IDR 到达时的手动拼接,demo 的分析文档已列出改进点,生产要补齐(见 h264-video-stream.md 第 5 节)。
- 带宽估算:单台 720p@30fps H.264 约 1-4 Mbps;码率 `bitrate` 可调(demo 默认给到 6000000=6Mbps@1080p)。
- 暴露公网前务必加鉴权 + wss(demo 当前 `CheckOrigin` 全放行、无身份验证,仅限可信网络)。

## 三、动作通道:WebSocket

AutoGo 内置 `https` 模块只有 HTTP 客户端(见 [https.md](../docs/API/https.md)),没有 WS API;demo 直接引 `github.com/gorilla/websocket`,证明**引第三方 Go 库这条路已跑通**。

### demo 的连接方向 vs 生产建议

- **demo 形态**:设备是 **WS 服务端**(`http.ListenAndServe(":8090")`,见 [server.go](../../hb/qq/云控demo/云控demo/server.go)),浏览器/控制端主动连设备。局域网直连没问题,但公网要给**每台设备**做端口映射,frp 隧道数 = 设备数,不易扩展。
- **生产建议(改方向)**:设备改成 **WS 客户端**,用同一个 `gorilla/websocket` 主动**拨出**连云端 WS Hub,带设备 ID 注册 + 断线重连 + 心跳。出站连接天然穿 NAT,**每台设备都不需要 frp**,扩展只受云端连接数限制。视频推流方向不变(仍是设备→控制端),只是承载它的连接由设备发起。
- frp 的角色也随之收窄:只需穿透**云端控制台/Hub 的一个入口**(若 Hub 本身在内网),而不是穿透每台设备。

两种方向的编码差异很小(服务端 `upgrader.Upgrade` ↔ 客户端 `websocket.DefaultDialer.Dial`),`SafeWebSocketConn` 线程安全包装、独占推流逻辑都可直接复用。

### 命令协议

demo 已定义的实际协议(`ClientRequest{type, data}`,见 [types.go](../../hb/qq/云控demo/云控demo/types.go) 与 [websocket_handler.go](../../hb/qq/云控demo/云控demo/websocket_handler.go)):

```jsonc
// 控制端 → 设备(JSON 文本帧)
{"type":"touch","data":{"x":0.5,"y":0.5,"action":0}}   // 归一化坐标,action 0/1/2 = down/up/move
{"type":"key","data":{"keycode":4}}
{"type":"text","data":{"text":"hello"}}
{"type":"screenshot","data":{"height":720,"quality":80,"rotation":1}}
{"type":"video_config","data":{"resolution":1080,"bitrate":6000000,"framerate":30}}
{"type":"video_stop","data":{}}
{"type":"shell","data":{"cmd":"..."}}
{"type":"file_check_size" | "file_check_md5" | "file_upload_complete", "data":{...}}
{"type":"ping"}

// 设备 → 控制端
// - JSON 文本帧: {"type":"...","success":true,"data":{...}}(部分命令 Fire-and-Forget 不回)
// - 二进制帧: [0x00]+H264 视频 / [0x01]+JPEG 截图
```

**为群控要新增的命令**(按第四节识别方案):

```jsonc
{"type":"yolo","data":{"model":"game_ui","labels":["btn_ok","btn_close"]}} // 端上检测,回结果
{"type":"launch","data":{"pkg":"com.example.app"}}
{"type":"task","data":{"name":"daily_signin"}}                             // 触发设备端预编排任务

// 设备 → 控制端(除已有的响应/视频/截图外新增事件)
{"type":"event","event":"heartbeat","battery":87,"fg_app":"com.example.app"}
{"type":"yolo_result","data":{"results":[{"label":"btn_ok","centerX":540,"centerY":960,"score":0.92}]}}
```

命令到 AutoGo API 的映射(标 ✅ 的已在 demo 中验证):

| 命令 | AutoGo 模块 / 调用 | demo 验证 | 文档 |
|------|-------------|:--:|------|
| touch(down/up/move,归一化坐标) | `motion.TouchDown/TouchUp/TouchMove` | ✅ | [motion.md](../docs/API/motion.md) |
| key 按键 | `motion.KeyAction(keycode, displayId)` | ✅ | [motion.md](../docs/API/motion.md) |
| text 文本输入 | `ime.InputText(text, displayId)` | ✅ | [ime.md](../docs/API/ime.md) |
| screenshot(缩放+旋转+JPEG) | `images.CaptureScreen/Resize/Rotate/EncodeToBytes` | ✅ | [images.md](../docs/API/images.md) |
| H.264 视频流 | `core`(未公开包):`SetEncoderParams`/`StartEncoding`/`H264StreamSetCallback` | ✅ | 无官方文档,见 [h264-video-stream.md](./h264-video-stream.md) |
| shell 命令 | demo `shell_handler.go` | ✅ | — |
| 文件上传(秒传/断点续传) | demo `file_handler.go` | ✅ | — |
| 设备信息(分辨率等) | `device.GetDisplayInfo(displayId)` | ✅ | [device.md](../docs/API/device.md) |
| swipe / 多指手势 | `motion`(用 TouchDown+Move+Up 组合或 swipe API) | — | [motion.md](../docs/API/motion.md) |
| 控件级操作(免坐标,更稳) | `uiacc` | — | [uiacc.md](../docs/API/uiacc.md) |
| YOLO 检测 | `yolo` | — | [yolo.md](../docs/API/yolo.md) |
| OCR(文字点位) | `ppocr` / `dotocr` | — | [ppocr.md](../docs/API/ppocr.md) |
| 应用启停/前台检测 | `app` | — | [app.md](../docs/API/app.md) |
| 多开/后台并行 | `vdisplay` 虚拟屏幕(Android 10+) | — | [vdisplay.md](../docs/API/vdisplay.md) |

## 四、视觉识别:两条路径分工

### 路径 A:设备端 YOLO(高频操作主力)

AutoGo 的 `yolo` 模块**在手机本地推理**(ncnn 格式 param/bin 模型,CPU 多线程):

```go
det := yolo.New("v8", 4, "/data/local/tmp/m.param", "/data/local/tmp/m.bin", "btn_ok,btn_close,hp_bar")
results := det.Detect(0, 0, 0, 0, 0) // 直接对主屏检测,也支持虚拟屏幕 displayId
for _, r := range results {
    if r.Label == "btn_ok" && r.Score > 0.7 {
        motion.Click(r.CenterX, r.CenterY) // 检测→点击闭环全在设备端
    }
}
```

- **无需截图上传**,单次"截屏→识别→点击"闭环预计 100-300ms(取决于机型与模型大小)。
- 适合:固定 UI 元素、游戏按钮、高频循环操作。
- 配套:云端需要一条模型训练/下发流水线(标注 → 训练 YOLOv8 → 导出 ncnn → 经 WS 或 ADB 下发模型文件到 `/data/local/tmp/`)。
- OCR 补充:文字类点位用 `ppocr`(也是端上跑)往往比训 YOLO 模型更省事。

### 路径 B:云端 LLM 视觉(灵活决策/兜底)

```
设备: images.CaptureScreen → 缩放压缩 JPEG → base64 → WS 上行
云端: LLM 视觉模型(输入截图+任务描述,输出目标坐标/下一步动作) → WS 下行动作命令
设备: motion.Click / uiacc 执行
```

- 单轮延迟 1-3s+,**不适合高频操作**,适合:未知界面理解、异常弹窗处理、任务级决策("现在该点哪")。
- 降低成本/延迟的手段:截图缩到 720 宽、JPEG 质量 60;先用 `uiacc` 拿控件树文本给 LLM(纯文本比图便宜且准);LLM 输出相对坐标(0-1)再乘分辨率,适配不同机型。
- 推荐混合模式:**LLM 做"大脑"(决定做什么),YOLO/OCR/uiacc 做"手眼"(具体找点执行)**。

## 五、分阶段实施建议

**阶段 0 已由 `云控demo` 完成**:单机 WS 服务 + H.264 投屏 + touch/key/text/screenshot/shell/file 全部跑通。以此为起点。

1. **阶段 1 — 连接方向翻转 + frp**:把 demo 的"设备做服务端"改成"设备做客户端主动拨出",连一个云端 WS Hub;Hub 侧做设备注册表 + 心跳。frp 只穿透 Hub/控制台入口。产出:公网可访问、多设备在线列表。
2. **阶段 2 — Web 控制台**:一个网页同时列多台设备、点开看各自 H.264 画面、手动接管操作(复用 demo 的 `test_api.html` 解码逻辑)。加鉴权 + wss。
3. **阶段 3 — 端上智能**:接入 `yolo`/`ppocr` 命令与模型下发(WS 或文件上传通道推 ncnn 模型到 `/data/local/tmp/`);把常用操作沉淀为设备端"本地任务"(`{"type":"task"}` 触发),减少逐条下发的往返。
4. **阶段 4 — LLM 接入**:云端加视觉识别服务,截图/控件树上行 → LLM 决策 → 动作下行,做异常兜底与任务编排;设备数上量后考虑 WS Hub 水平扩展与任务队列。

## 六、风险与注意

- **权限形态**:motion/截屏等能力依赖 shell 权限(ADB 直跑二进制)或 APK 外壳形态,两种形态能力边界见 [apkctl.md](../docs/API/apkctl.md) 与更新日志;方案默认按 ADB/shell 直跑设计。
- **scrcpy 与 AutoGo 截屏并存**:两者各自独立截屏/编码,同时跑会增加设备 CPU/GPU 负载,低端机注意帧率。
- **安全**:WS 通道加 token 鉴权 + TLS(wss);frp 配 token;截图可能含敏感信息,传输与存储注意加密和留存策略。
- **合规**:群控 + 自动化涉及目标 App 的服务条款与平台风控,限定在测试与合规运营场景。
