# 设备执行与未知结果隔离

> 第 10 批代码说明。本批未运行测试、静态检查、构建、前端打包或真实数据库升级，不能据此认定已验收。

## 调用链

流程、MCP、视觉兜底、HTTP shell、发布素材预处理及内核更新使用 `Hub.CommandContext`。写命令进入 `device.<命令>` 能力，执行前复核能力权限、租户、设备当前分组、控制会话和持久隔离。驱动原语 `QueryContext` 负责请求 ID、实际发送和回执配对。

`capability.Definition.dynamicTarget` 只供明确登记的动态目标能力使用。设备能力的目标是 `{kind:"device",id:"实际设备ID"}`，不是把设备藏在普通工具参数中。动态目标能力缺少目标授权器时默认拒绝。外部 HTTP、MCP 和函数能力仍可绑定各自的业务系统目标。

每次设备写命令在发送前保存 `device_execution_holds.pending`。收到正常回执后按本次 token 和版本清除；超时、断线、发出后取消及执行异常保留 unknown。结果登记失败时保留 pending 并安装内存闸门。不会通过延时、重连、创建新任务自动解除。

Operation 结果未知或终态保存失败也会隔离设备，防止在驱动回执之后发生的审计/持久化故障被当成正常完成。取消请求和结果未知同时出现时，运行保留 interrupted，不能显示成安全取消。

## Agent 回执兼容

新 Android Agent 注册时声明 `action_ack_v1`。tap、touch、swipe、key、long_press、pinch、wake、sleep 在动作函数返回后按请求 ID 回执。回执说明动作函数已返回，不能证明发布、付款、页面内容等业务效果成功。

自动化在发送这些基础动作前检查能力声明；旧 Agent 不支持时拒绝调用，不能先执行再假报成功。手工实时控制保留旧协议。iOS 和其他设备端未声明能力前同样不能假定支持，仍需适配和真机验收。

输入法收尾只允许持有本次控制会话的内部执行器调用 `ime_off`，可以绕过设备隔离和未知 Operation 的目标锁以恢复键盘；它不解除隔离，不允许借此执行其他命令，仍检查权限并记录审计。输入法开启结果未知时立即结束自动任务。

## 人工核对接口

- `GET /api/devices/hold?deviceId=ID`：需要 device:admin，并检查当前租户/分组及历史隔离归属。返回状态、版本、命令、RunID、OperationID，不返回内部 token。
- 关联 Operation 为 unknown 时，先使用 `/api/operations/reconcile` 按版本填写核对结果和依据，需要 tool:reconcile。设备 Operation 查询和核对也检查设备当前范围。
- `POST /api/devices/hold`：`{"deviceId":"ID","version":持久版本,"memoryVersion":查询返回的内存版本,"confirmed":true}`。版本过期、pending、关联 Operation 尚未核对时拒绝。解除动作和审计在同一事务保存，内存版本也按条件解除，旧确认不能清掉新的隔离。

存储故障可能留下仅在内存中的隔离。查询通过 memoryOnly=true 标明，仍需核对现场；恢复存储后，管理员可携带两个当前版本明确确认，服务端同时补审计。该场景可能返回持久 version=0，不能省略 memoryVersion。迟到的已核对 Operation 通知不会重新生成同一操作的持久隔离。

任务页增加隔离状态、关联操作核对和明确确认。管理员必须核对原动作已结束；此接口不能取消手机中仍在运行的旧进程。解除后不自动重跑旧任务。

服务崩溃后的 pending 不自动过期。仅运维确认没有其他执行实例时，使用已有 `AUTOGO_RUN_RECOVERY=exclusive` 将遗留记录转为 unknown，再逐项核对。不要对共享执行数据库盲目启用独占恢复。

## 结果与入口变化

- 固定流程及旧 tasks 完成步骤后记录 completed，界面显示待验证。没有业务证据时不再调用发布成功回调或增加发布成功记录。历史 succeeded 保留原值，不追改历史事实。
- 内核更新检查整批设备范围、去重和数量，要求 device:admin。更新任务进入派发队列，立即返回 batchId；逐设备执行状态通过运行记录查询，不再把整批发送当成功。收到更新回执也仍需验证重连及实际版本。
- HTTP shell 接入 Operation，执行超时上限改为 120 秒；较长维护任务需要专门受控执行能力。前端源代码同步上限。
- `GET /api/runs?events=1&id=ID&page=1` 返回 items、nextSequence、throughSequence、hasMore。后续页传 afterSequence 和首次返回的 throughSequence，limit 为 1～500，默认 100。旧数组接口也限制页大小，不再无界读取全部事件。
- 运行列表支持 `page=1&beforeAt=时间&beforeId=ID&limit=数量`，返回分页游标；游标来自原始页，权限过滤后空页仍可继续。

## 尚未覆盖

进程控制会话不是跨实例设备栅栏；独立命令的 SQL 预约不能防止多实例在同一条流程的命令之间交错。原始手工实时 WS、旧实验包和部分控制信令仍保留直接驱动路径，不能据本批宣称全部入口已统一或全部 Agent 命令都支持持久回执。

设备端命令取消、执行结果查询、连接代次和栅栏令牌尚待实现。跨租户移交有未核对隔离的设备仍需要维护流程，不能通过转租清除历史动作的不确定性。业务验证器、证据存储及业务成功确认后的发布记录闭环仍待实施。
