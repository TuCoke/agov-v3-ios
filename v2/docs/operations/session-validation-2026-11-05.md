# Session 执行链修复验证记录

日期：2026-11-05。时间表使用服务器记录，时区 Asia/Shanghai。设备为用户指定的 `mgk-6301f9c4`，型号 `2211133C`，Android 14。

## 修复内容

- 队列领取租约后，为整次设备执行建立控制会话；解锁、AI 与本地 MCP 继承同一会话。
- AI 新增 StartContext，保留根任务身份、租约及取消信号；独立异步 Start 的原接口保留。
- 资源清理、运行记录保存及运行占位移除完成后，才通知调用者。
- 取消通过本次上下文传播，最多等待 15 秒确认 AI 收尾；不再按设备/时间范围取消其他会话。
- 明确失败与未知分开：批次不再将 Failed 转为 ErrUncertain；普通取消和超时不直接触发未知隔离。
- 停止中的有效租约仅允许可信输入法收尾；不能使用清理标记下发任意写命令。
- ControlSession 返回关联根 runId，便于定位占用任务；完整 UI 与跨请求会话工具仍待后续阶段。

## 构建与自动化回归

Linux amd64、CGO_ENABLED=0 服务端构建成功：

```text
GOWORK=off GOOS=linux GOARCH=amd64 CGO_ENABLED=0
go build -mod=readonly -trimpath -o <工作区制品路径> ./server/cmd/server
```

9 项新增回归测试通过：

1. 根任务 AI 继承租约/会话，连续启动时完成通知晚于清理。
2. 根上下文取消传到 AI 桥接器。
3. 拒绝借用其他租户的设备租约。
4. 操作 Failed 与 Unknown/Running/Queued 分类不同。
5. 队列明确失败、取消、超时与未知分类，后续任务继续调度。
6. 数据库明确失败后交接，不留下隔离，旧租约失效。
7. 数据库取消阶段允许受限清理，拒绝普通写入和伪装清理写入。
8. AI 准备失败不转未知，真实设备未知仍转未知。
9. ai.task 取消后等待清理通知，不提前返回。

执行命令：

```text
go test -v ./core/ai ./core/operation ./core/execution/dispatch ./adapters/persistence/sqlstore ./server/internal/app -run 'TestManagedAI|TestExecutionErrorKeeps|TestAITaskDoesNot|TestAITaskWaits|TestSessionDefinite|TestCancelingSession|TestDefiniteSession' -count=1
```

另外运行了 core/devices、core/ai、core/operation、dispatch、sqlstore、server/internal/app、adapters/mcp 的完整测试。devices、operation、mcp 通过；其他目录出现既有加密装配、状态断言及恢复处理器重复注册等失败。使用 `git archive 207ba07 v2` 建立独立基线，在基线复现相同失败项，未将这些失败隐瞒或通过改变业务逻辑绕过。完整测试集尚未全部通过。

## 真实设备结果

通过一次性定时计划触发现有 automation.dispatch，测试仅回到桌面、观察、截图和输入法正常清理，不发布内容、不发送业务消息。

| 场景 | 根运行 ID | 服务器时间与结果 |
| --- | --- | --- |
| 定时 AI 回到桌面并确认 | bYABY55KBMZ3TCFJHTZR4UBGJOZ-1 | 21:33:14.606–21:33:25.047，completed |
| AI 期间排队的 HOME | bDQDB4WGIUIMVKIZ6URKVSALNUZ-1 | 21:33:25.055–21:33:26.944，completed |
| 指定不存在模型的准备失败 | bCPK6U2CWGZP3JFS6PDJCSR3QLF-1 | 21:33:29.648–21:33:31.385，failed，未隔离 |
| 明确失败后的 HOME | bQTZDBU762E46ERHP6R5TVIRZON-1 | 21:33:35.652–21:33:37.717，completed |
| 模型阶段主动停止 AI | bFL4Q5654OCZPMGLNMWSGXWOMHI-1 | 21:34:28.606–21:34:39.693，canceled |
| 取消期间排队的 HOME | bZDLZZIJHZADRAWQDUZPDOMUJ7R-1 | 21:34:39.701–21:34:41.601，completed |

观察到第二任务为 waiting，开始时间晚于第一任务结束；活动 Session 的 runId 与根任务一致。各组结束后活动会话为空，设备 hold 为 released。取消日志确认输入法清理结束后才记录任务取消。

原有外部 MCP 调用无需增加会话参数，也验证通过：

- `invoke_tool -> ai.task`，仍使用原 target_id=ai.task：操作 `oTBB3JEQWRX5JJNAIQC7R4TZKB4` succeeded，AI finished，1 步。
- 随后立即调用 `device.key`：操作 `oMEILD5P2YLRHB2MCDRZHRXQ7J5` succeeded。
- MCP screenshot 返回 JPEG，89,177 字节；人工查看截图为手机桌面。
- 最终 hold 为 released，活动会话为空。没有手工解除隔离。

completed 表示执行结束，不提升为独立验证器确认的业务成功。

## 部署与边界

已备份线上程序并更新 autogo-server.service，健康检查 HTTP 200。本次没有更换手机内核、修改投屏前端或新增数据库结构迁移。验证后删除了本次创建的 6 个已结束一次性测试计划，保留设备任务执行记录；未修改用户原有计划。

部署程序 SHA256：`510529b9bac80be8589c00edef176efffbe41fbcd40372e3984d77c71889a980`。

回退程序：`/opt/autogo-server/backups/autogov-server.before-session-20261105T132723Z`。

未覆盖：真机在途回执丢失、进程强杀、跨实例竞争、热更新、多设备压力和完整持久等待回归。没有据一次真机验证宣称所有异常路径已验证。完整扩展规划见 [设备执行会话方案](../proposals/device-execution-sessions.md)。

## 补充：可见操作与抖音连续搜索

用户要求追加可见动作验证。独立 MCP AI 操作 `oZCNN4CPN2XGLOXAKDEYE54WA45` 实际打开系统设置，2 步完成，截图确认设置主页面。本次操作未修改设置。

随后同时创建 3 项一次性计划，分别搜索杭州天气、番茄炒蛋、西湖日落。实际执行顺序按队列接收时间为番茄炒蛋、杭州天气、西湖日落，服务器记录如下：

| 搜索词 | 根运行 | 开始—结束 | 页面验收 |
| --- | --- | --- | --- |
| 番茄炒蛋 | bVNAZHK76OM6YP4PUPVIUHL2LVO-1 | 21:42:09.703—21:43:14.869 | 截图显示关键词及菜谱视频结果 |
| 杭州天气 | b6MBR2GLIYZ46QPQFUJC3GKCD7C-1 | 21:43:14.875—21:44:00.578 | 截图显示关键词及杭州天气结果 |
| 西湖日落（手动重提） | bU2EHTCW3OMUAHQEAUQF5IG2F4J-1 | 21:44:47.629—21:45:38.352 | 截图显示关键词及西湖日落内容 |

观察到后一项 waiting，实际执行没有时间重叠。结束后 hold=released，活动会话为 0，没有手动解除隔离。测试仅搜索和查看结果，没有点赞、评论、关注或发布。清理了本组创建的 4 个已结束计划，保留任务运行记录。

### 新发现：入队条件与执行条件尚未分离，未修复

本组不能标为全部通过：西湖日落的原始触发 `tickEC63AOEIBOHF5EW6JIORTL5WXM` 在进入队列前失败，对应操作 `o7SVCLNKOOGGPLJ2L6E2MPLVBOF` 为 failed/execution_failed，没有创建设备批次。设备空闲后显式新建一次计划，才得到上表中的第三项运行；不是原触发自动成功。

源码存在明确误判点：`server/internal/app/automation_dispatch.go` 在入队前调用 `CheckDeviceHold`，而 `sqlstore/device_hold.go` 将所有非 released 状态都视为阻止，包括正常命令执行中的 pending。本次失败时序与首任务开始并产生 pending 预约重合，符合该路径；操作记录只保存通用 execution_failed，未保存底层详细错误，历史根因仍应结合命令记录核对。

后续应分离“能否排队”与“能否执行”：正常在途写操作允许后续任务排队，真正未知继续保护；开始执行时仍须校验租约、预约与设备结果，不能直接删除隔离检查。还应保留入队失败的具体原因，避免所有异常都只显示 execution_failed。

另外，独立定时计划由并发 worker 派发，计划创建顺序不保证等于入队顺序；现有队列按实际接收顺序串行。若产品要求严格按计划触发时间排序，需在调度准入层补齐。本组仅追加真机测试和记录，未修改或部署新的业务代码。

## 补充：相同触发时刻的三任务复测

使用服务端 system.time 取得时间，3 项计划通过并发请求创建，并全部固定到 `2026-11-05 22:03:30.867 +08:00`。本轮不重提任何失败任务。

| 任务 | 结果 | 服务器记录 |
| --- | --- | --- |
| 杭州旅游 | 完成，截图确认抖音搜索结果 | bBMLQLKB6TWVVPUPSSGZBRMDDBH-1，22:03:31.259—22:04:17.584 |
| 上海天气 | 排队接续并完成，截图确认结果 | bHQEKR47D34SQ7QJB4NMW7SYG2B-1，22:04:17.588—22:05:04.535 |
| 可乐鸡翅 | 入队前失败，未操作手机 | tickDGUW3XWJRAKRLNTTUBAA7SGKLK，操作 o6ORGIJXMU5OQRRAUSFRPR6AAIG，failed/execution_failed |

本组整体不通过：仅两项进入设备队列。已进入队列的任务无执行重叠，最终设备 released、活动会话为 0。再次复现并发准入缺陷，而不是证明三项同时提交已可靠。已清理本组 3 个结束的一次性计划，未解除隔离或重放失败任务。

## 补充：跨应用功能验证

先通过 MCP list_apps 过滤确认本机存在设置 `com.android.settings`、浏览器 `com.android.browser`、天气 `com.miui.weather2`。为区分功能与并发准入，本组逐项调用 automation.dispatch，上一项结束后再提交下一项，不能作为同时入队成功的证据。

| 场景 | 根运行 | 服务器时间 | 截图验收 |
| --- | --- | --- | --- |
| 设置进入我的设备 | bGZRWKMRTHIGSHG2FAFDBRN3N2F-1 | 22:07:27.277—22:07:52.233 | 显示我的设备、Xiaomi 13、MIUI 14.0.5 等信息 |
| 浏览器搜索杭州天气 | b3NEVF3QWY3JTARYM3HGYHHRRC2-1 | 22:07:55.910—22:08:46.323 | 浏览器搜索栏及杭州天气结果可见 |
| 天气应用查询杭州 | bFON4EIUMJEOKXDWMDW7SWJJJQ6-1 | 22:08:50.781—22:09:29.712 | 天气应用显示杭州市及天气数据 |

三项均 completed，各自结束后会话为空、设备 released。任务经真实页面操作完成，截图逐张查看；业务验收为本次人工截图核对，不伪称已接入自动验证器。

### 新发现：已返回失败的命令被错误描述为未下发，未修复

天气启动阶段，设备回执提示“拉起 com.miui.weather2 后前台仍是 com.miui.securitycenter”，说明实际尝试过启动，但被系统安全页面拦截。AI 随后继续观察、点击并到达杭州天气页，最终功能完成。

日志却紧接着输出“命令未下发: 操作未开始执行”，与已经收到设备失败回执的事实不符。源码 `server/internal/app/device_operations.go` 将明确失败回执包装为 ErrNotExecuted，随后非未知错误又统一打印“命令未下发”，并在返回时丢失具体原因。

后续应将“发送前拒绝”“设备明确执行失败”“结果未知”分别处理；明确失败使用 ErrExecutionFailed 等已确认失败语义，保留回执原因。不能因为本次 AI 最后恢复成功，就将中间错误提示视为正确。本组仅测试、记录，不修改业务代码。
