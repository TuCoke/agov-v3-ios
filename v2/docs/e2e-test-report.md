# v2 端到端测试报告

> 日期：2026-10-29
> 环境：Windows + v2 工作区（commit `a4e3b4a` + 本次本地修复，未提交）
> 设备：雷电模拟器 `ld-5556`（x86_64 / Android 9 / 无 root），v2 agent 自编
> 服务端：本地 SQLite `127.0.0.1:19093`（`AUTOGO_V2_ALLOW_ANONYMOUS=1`）
> 目的：不只看表象，把四类命令通道、拒绝路径、隔离状态一并验证

## 1. 结论速览

| 通道 | 结论 | 证据 |
|---|---|---|
| 实时输入（touch 帧） | ✅ **通过** | 单击/拖动 30 帧/连点 ×10/长按 600ms 全部无拒绝、且**不产生操作记录** |
| 只读（screenshot/ui_dump/…） | ✅ 服务端放行，设备侧确有执行 | agent 日志出现 `[uiacc] dump 70 nodes`，无拒绝 |
| 业务动作（tap/swipe/key） | ⚠️ **第一个成功，之后必失败** | 间隔 200ms/1s 均失败；间隔 3s 成功 |
| 拒绝路径 | ✅ 通过 | 未知命令、坐标越界均被明确拒绝 |
| 设备隔离（hold） | ⚠️ **无自动恢复，且控制台无入口** | 隔离期间所有写命令毫秒级失败 |

**一句话**：本次修复把"触摸帧误入动作管道"这条根因解决了（输入通道 4/4 通过），
但暴露出第二个独立缺陷——**同一个控制会话上的第二次写操作必然失败**。

## 2. 测试方法

三层，从静态契约到真机行为：

1. **契约测试（单元）**
   - `TestDeviceCommandClass`：`touch→input`、只读点→observation、其余→action
   - `TestEveryDeviceCommandHasClass`：`perm.DeviceCommand` 全表 105 条命令都必须能分类，
     且只读命令不得被分到写类别
   - `TestRecordPointerTracksPressed`：按下/移动/抬起/重复抬起的指针记账

2. **协议矩阵（黑盒 WS）**
   模拟控制台连接 `/client`，按四类通道逐条下发命令，收集 `log(level=err)`、`op_result`、`result`，
   断言"该报错的报错、该静默的静默"。

3. **状态取证（数据库）**
   只读打开 `autogov.db`，核对 `operations`（状态+错误码+时间戳）、`operation_events`（状态迁移）、
   `device_execution_holds`（隔离），用**时间戳间隔**区分"排队超时"与"立即拒绝"。

## 3. 结果明细

### 3.1 契约测试

```
ok  autogov1/v2/adapters/agentws   TestRecordPointerTracksPressed
ok  autogov1/v2/server/internal/app TestDeviceCommandClass
ok  autogov1/v2/server/internal/app TestEveryDeviceCommandHasClass
```

### 3.2 矩阵一（短序列：screenshot → current_app → tap → 触摸）

```
✓ screenshot        无拒绝
✓ current_app       无拒绝
✓ tap               op_result ×1（走 Operation）
✓ touch down+up     无操作记录、无拒绝
✓ 拖动 30 帧         无操作记录、无拒绝
✓ 未知命令被拒        设备命令未登记或不允许透传: no_such_command
结果: 6/6
```

### 3.3 矩阵二（全序列，含 5 个只读 + 连续动作）

```
✓ key HOME          operation 1
✗ tap               操作未确认完成: 设备命令未执行(execution_failed)
✗ swipe             操作未确认完成: 设备命令未执行(execution_failed)
✓ 单击/拖动/连点×10/长按   无操作记录、无拒绝
✓ 未知命令 / 坐标越界      明确拒绝
结果: 7/14（5 个只读项为探针无法解析只读回执，非失败）
```

### 3.4 间隔实验（定位缺陷边界）

| 两次 tap 间隔 | 结果 |
|---|---|
| 200 ms | ✗ 第二次失败 |
| 1 s | ✗ 第二次失败 |
| 3 s（超过控制会话空闲 2s） | ✓ 两次都成功 |

结论：**只要两次写操作落在同一个 ControlSession 内，第二次就失败**；
间隔超过会话空闲、各自新建会话时正常。这不是时序竞争，是**确定的逻辑缺陷**。

## 4. 已修复（本次）

| # | 问题 | 修法 |
|---|---|---|
| 1 | 触摸帧被当成业务动作进 Operation，抬起帧被目标独占挤掉 → 设备端长按 | `capability.Class` 引入四类；`touch → ClassInput`；服务端 `sendInput` 直发、不建操作、不等回执、移动帧可丢、按下/抬起必达 |
| 2 | 设备端同样把触摸帧当动作，要求请求标识 → 全部拒收 | `protocol.IsInputFrame` 单一判定；agent 对"无标识的手势帧"直发，保留连接代次校验；带标识的 `device.touch` 仍走完整回执 |
| 3 | 失败一律显示"设备命令未执行"，真实原因被吞 | 错误消息带错误码：`设备命令未执行(execution_resource_unavailable)` 等 |
| 4 | 失败的写命令也记"下发 xxx"，日志误导排查方向 | 只有真正发出后才记"下发" |

## 5. 未解决缺陷

### D1（严重）同一控制会话上的第二次写操作必失败

**现象**：连续两个 tap，第二个返回 `execution_failed`；间隔超过会话空闲则正常。

**已排除**：不是排队超时（失败是毫秒级）、不是隔离（隔离记录为 `released`）、不是设备拒绝（agent 未收到）。

**已定位范围**：`server/internal/app/shared_controls.go` 的 `ensureSharedControl` +
`core/devices` 的控制会话复用路径。诊断显示第二次调用会重新 `create` 共享控制条目，
随后在 `QueryContext` 入口处 `ctx.Err() = context canceled`。

**建议**：把"控制会话 → 共享控制租约"的生命周期绑定到会话而不是单次写操作，
并为"同一会话第二次写"补一条集成测试（当前测试集里没有这个场景，所以它能一直存在）。

#### D1 根因（2026-10-29 已定位并修复）

不是"上下文被取消"，是**控制租约被标记了取消**，却用 `context.Canceled` 冒充：

```
控制台每发一条人工指令
  → consolews/router.go:134  Queue.CancelDeviceRequests(...)     本意：取消该设备上的自动任务
  → CancelDispatchesForDevice
  → UPDATE execution_device_leases SET cancel_requested=1
        WHERE ... AND run_id LIKE 'control:%'                    ← 把自己的控制租约也标记了
  → 下一条指令 BeginDeviceCommand
  → checkDispatchAccessTx 读到 cancel_requested≠0
  → return context.Canceled                                      ← 语义错位，把所有人引向"谁 cancel 了 ctx"
```

**为什么是"第一个成功、第二个必失败"**：第一条指令执行时该设备还没有控制租约行，
`CancelDeviceRequests` 无行可标记；指令执行完租约留下，第二条指令先把它标成取消，
自己再写就必然被拒。

**排查代价**：这个错误值让我们先后排除了 `Manual()` 抢占、`CancelSession`、`acquire` 释放、
`BeginDeviceWrite`、上游 ctx 取消、会话复用、租约续期失败、`execCtx` 提前取消共 9 个方向，
全部无效——因为取消根本不存在，只是错误值被借用。

**修复（两处）**：

1. `sqlstore/dispatch_cancel.go`：人工接管只取消**自动派发**的租约
   （`run_id NOT LIKE 'control:%'`），不再标记控制会话自己的租约。
   控制会话的互斥由 `core/devices.Controller` 负责，不该在这层重复。
2. `sqlstore/dispatch.go`：把 `return context.Canceled` 换成
   `execution.ErrDispatchLeaseLost` + 具体说明，让错误值回到它该有的语义。

**验证**：

```
连续两次 tap         3/3 轮全部成功（修复前 0/3）
连续 6 个混合动作    key/tap/swipe/key/tap/key 全部成功
```

复现方式（修复前）：单连接连发两次 `tap`（间隔 400ms），3 轮全部失败——第 1 次 `succeeded`、第 2 次 `failed`。

已用插桩逐项排除（插桩代码已全部移除）：

| 假设 | 验证方式 | 结论 |
|---|---|---|
| 设备被隔离 | `/api/devices/hold` 查询 | 排除：`state=released`，`memoryVersion=0` |
| 排队超时（5s） | 失败耗时 | 排除：毫秒级，且事件为 `queued→running→failed` |
| `Manual()` 抢占取消会话 | 在 manual.go 的 `active.cancel()` 前打点 | 排除：未触发 |
| `CancelSession` 被调用 | 在 `CancelSession` 打点 + 栈 | 排除：未触发 |
| `acquire` 释放会话 | 在 release 闭包打点 | 排除：未触发 |
| `BeginDeviceWrite` 失败 | 在 `ensureSharedControl` 打点 | 排除：两次都 `ready`，且只建过一次租约 |
| 上游取消（路由 ctx） | `ExecuteDeviceCommand` 用 `context.WithoutCancel` | 排除：仍失败 |
| 会话复用本身 | 每条动作结束会话（强制新建） | 排除：仍失败 |
| `execCtx` 被提前取消 | `context.AfterFunc` + 全 goroutine 栈 | 排除：取消来自 `Execute` 正常返回的 defer，非执行中 |

**现状**：失败点在 `adapters/agentws/query.go` 的 `QueryContext`，
`cmd` 已通过入口检查与 `BeginDeviceWrite`，随后 `ctx.Err()` 返回 `context.Canceled`
（`type=*errors.errorString`），但同一 ctx 在前一行的日志里仍为 `nil`，
且没有任何已知取消点被触发。

**下一步建议**：用 `dlv` 在该行下条件断点（`ctx.Done()` 已关闭时触发），
直接看取消该 ctx 的 goroutine；或给链路里每个 `context.WithCancel` 换成
`context.WithCancelCause`，让 `context.Cause` 指出是谁取消的。
在定位前不要再用"猜一个改一个"的方式改代码。

### D2（严重）设备隔离没有出口，控制台也没有入口

**现象**：任一操作结果未知 → `device_execution_holds` 记为 `unknown` → 之后**所有写命令毫秒级失败**，
错误为 `execution_resource_unavailable`。只有两步人工操作才能恢复：

```
POST /api/operations/reconcile  {id, version, state, note}   # 先终结关联操作
POST /api/devices/hold          {deviceId, version, memoryVersion, confirmed:true}
```

**问题**：v1 控制台没有这两个入口，操作者只看到"设备命令未执行"，无法自愈。
本次测试就是先手工调 API 才恢复的。

**建议**：
- 控制台补"设备隔离"面板（现状 + 关联操作 + 核对/解除）
- 隔离时主动往控制台推一条可见提示，而不是只回一句"未执行"
- 为"写命令被隔离拒绝"单独一个错误码（现在混在 `execution_resource_unavailable` 里）

### D3（待确认）只读命令的回执可观测性

矩阵中的 `screenshot`/`ui_dump` 等服务端放行且设备确有执行（agent 日志 `dump 70 nodes`），
但探针没有收到可识别的回执消息。需要确认 v2 是否仍在 `/client` 上回 `result`，
以及控制台能否拿到截图——这一条本次**未能证实**，不下结论。

## 6. 复现步骤（D1）

```powershell
# 服务端
$env:AUTOGO_V2_DATA_DIR="<dir>"; $env:AUTOGO_V2_MYSQL_DSN="file:<dir>\autogov.db"
$env:AUTOGO_V2_ALLOW_ANONYMOUS="1"
v2-server.exe -addr 127.0.0.1:19093 -web <web目录>

# 客户端：连 ws://127.0.0.1:19093/client，1 秒内连发两条 tap
{"type":"cmd","deviceId":"ld-5556","cmd":{"cmd":"tap","x":0.5,"y":0.5}}
{"type":"cmd","deviceId":"ld-5556","cmd":{"cmd":"tap","x":0.5,"y":0.5}}
# 第二条返回：操作未确认完成: 设备命令未执行(execution_failed)
```

## 7. 备注

- 本次所有诊断代码已移除，仓库只留 4 项修复 + 3 个测试。
- 探针未入库；如需长期回归，建议按第 3 节矩阵补成 `tests/e2e`（目录规划里已预留）。
- `interaction_events` 对每个触摸帧都记一条 `cmd.touch`（`RecordRequest` 层），
  30 帧拖动即 30 行。按手势聚合是下一项该做的收敛。
