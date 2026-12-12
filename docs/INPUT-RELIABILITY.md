# FRP 触控通道可靠性设计（输入不丢、状态可见）

> 适用范围：AGOV Cloud 桌面端 ↔ Android agov-agent（FRP / XTCP / STCP 穿透）
> 关联改动：`shared/protocol/types.go`、`desktop/internal/transport/{adb,frp}`、`desktop/internal/app`、`agent-android`、`desktop/frontend`

## 1. 要解决的问题

FRP 通道在以下场景会短暂中断：

- XTCP P2P 打洞失效 → 1.5s 后回落 STCP 中继（旧 TCP 连接不会漂移）
- 隧道被 LRU / 空闲 60s 回收
- frps 重启、手机网络切换、Wi-Fi/5G 切换

旧实现中触控是 fire-and-forget（`_ = SendBinaryTouch`）：断链期间用户点击直接丢失，
界面上设备仍显示在线、画面正常，表现为"能看不能控、点了没反应"。

## 2. 设计原则（参考 scrcpy / 成熟远控）

1. **输入分级**：MOVE / SCROLL 可丢（无状态，只需最新坐标）；DOWN / UP / TAP / KEY 必达。
2. **必达帧确认**：带 seq，手机端执行后回 ack；未确认帧进入有界重放队列。
3. **重连复位**：新连接建立后先 `cancel-all` 释放所有触点/按键 + 请求关键帧，再按序重放。
4. **状态可见**：设备暴露 `inputReady / transportState / transportMode / endpointEpoch`，
   未就绪时前端显示"通道切换中"遮罩并暂停发送输入。
5. **隧道保活**：大屏/小屏控屏期间 pin 隧道，不参与 LRU 淘汰与空闲回收。

## 3. 协议

### 3.1 上行二进制帧（桌面 → 手机）

```
16 字节标准触控帧 + 4 字节大端 seq = 20 字节扩展帧
[0]      action   1=DOWN 2=MOVE 3=UP 4=TAP 5=KEY 6=SCROLL
[1]      fingerId
[2..3]   displayId
[4..5]   xNorm (0..65535)
[6..7]   yNorm
[8..11]  param1（KEY 的 keyCode / SCROLL 的 deltaY）
[12..15] clientTs
[16..19] seq（uint32，单调递增）
```

兼容：旧版桌面端仍发 16 字节帧，手机端同时支持两种格式（按消息长度判定）。

### 3.2 下行回执（手机 → 桌面）

```
4 字节大端 seq：表示"该 seq 及之前的所有必达帧已执行"
```

手机端在**同一连接内**按 seq 单调去重：重放帧不会重复执行（例如不会重复触发 DOWN）。

### 3.3 控制接口

| 接口 | 方向 | 作用 |
|---|---|---|
| `GET /v1/input/ws` | 桌面 → 手机 | 持久化二进制触控 WS |
| `POST /v1/input/cancel` | 桌面 → 手机 | 释放所有按下的触点/按键（重连复位） |
| `POST /v1/input` | 桌面 → 手机 | 旧版 HTTP 兜底（DOWN/MOVE/UP 忽略，仅 TAP/KEY/SCROLL） |
| `GET /v1/status` | 桌面 → 手机 | 健康探测，用于放行 `inputReady` |

## 4. 桌面端实现

### 4.1 触控会话（`desktop/internal/transport/adb/input_ws.go`）

- 每设备一个 `touchWSConn`：连接、WS URL、seq、待确认队列、退避、重连标记
- 发送流程：
  1. 端点变化（FRP 隧道重建）→ 关闭旧连接
  2. 分配 seq、构造 20 字节帧
  3. 未连接 → 拨号；失败则必达帧入队并启动后台重连（`scheduleTouchRetry`）
  4. 写失败 → 必达帧入队 + 后台重连
  5. 写成功 → 必达帧入队等待 ack；MOVE/SCROLL 不入队
- 重连成功（`dialTouchWSLocked`）：
  1. 启动 ack 读取协程
  2. `AgentCancelInput` 释放残留触点
  3. `AgentRequestKeyframe` 请求关键帧（画面快速恢复）
  4. 按原 seq 顺序重放未确认必达帧
- 待确认上限 `maxPendingTouch = 256`，超限丢最旧并打日志

### 4.2 设备状态（`desktop/internal/transport/manager.go`、`delta.go`）

- `SetDeviceEndpoint`：端点变化 → `endpointEpoch++`、`inputReady=false`、`transportState=switching`
  并异步轮询 `/v1/status`（12s，每 500ms）成功后才置 `ready`
- `AttachStandbyRemoteDevices`：FRP 待机设备初始 `inputReady=false / switching`
- `SetDeviceInputState` / `SetDeviceTransportMode`：广播设备增量给前端

### 4.3 输入入口（`desktop/internal/app/input_ws.go`）

- 每次触控执行后同步设备状态：成功 → `ready`，失败 → 日志 + `reconnecting`
- 不再静默吞错误

### 4.4 FRP 隧道池（`desktop/internal/transport/frp/pool.go`）

- `Pin(deviceID, bool)` / `IsPinned`：控屏期间隧道不被 LRU 淘汰或空闲回收
- `Mode(deviceID)`：上报 xtcp / stcp / xtcp+stcp
- `PoolStats.Pinned`：池统计增加已 pin 数

## 5. 手机端实现（`agent-android/input_ws.go`、`main.go`）

- 解析 16 / 20 字节两种帧
- 必达帧执行后回 4 字节 ack
- 同一连接按 seq 去重（重放安全）
- 跟踪按下的手指；`cancelAllInputs()` 释放全部触点/按键
- 新增 `POST /v1/input/cancel` 路由
- `touchWSConn` 写操作加锁（ack / pong / close 不能交错）

## 6. 前端状态机（`desktop/frontend`）

- `Device` 新字段：`inputReady / transportState / transportMode / endpointEpoch`
- 大屏 `ControlModal`：
  - `inputReady=false` → 显示「通道切换中…」遮罩，`interactive=false`
  - 打开时 `POST /api/devices/{id}/pin {pinned:true}`，关闭时 `false`
- 小屏墙：`interactive = smallTouch && inputReady !== false`，未就绪时提示"通道切换中…"

## 7. 状态与故障对照

| 现象 | 状态字段 | 前端表现 |
|---|---|---|
| FRP 隧道建立中 | `inputReady=false, state=switching` | 遮罩「通道切换中…」 |
| 探测失败/重连 | `inputReady=false, state=reconnecting` | 同上，恢复后自动消失 |
| 通道恢复 | `inputReady=true, state=ready` | 正常可操作 |
| 隧道模式 | `transportMode=xtcp_only/xtcp+stcp/stcp` | 遮罩副标题显示直连/中继 |

## 8. 已知边界

- 旧版手机 agent（无 ack）：触控仍可执行（20 字节帧按 16 字节解析，seq 被忽略），
  但待确认队列不会清空，达到 256 帧后丢弃最旧并打日志；需重新烧录新版 agent 才能获得完整可靠语义。
- `cancel-all` 只能释放"agent 自己注入过"的触点；其他来源（ADB input 等）不在此范围。
- XTCP→STCP 的回落由 frp 库内部完成（`FallbackTimeoutMs=1500`），我们只能在
  回落期间做缓冲与重连；实际生效模式通过 `Mode()` 上报（策略级，非实时路径探测）。
