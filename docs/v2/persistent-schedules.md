# 持久定时调用

> 第 10 批代码说明，尚未编译、测试、运行数据库升级或重新生成前端静态制品。

## 定义与触发

新增 `core/scheduling`，数据库保存 schedules、schedule_creation_keys、schedule_occurrences。调用输入、创建者执行身份与固定能力版本使用现有 AES-GCM 密钥加密，并绑定租户和调度 ID。数据库和密钥需要同时备份；共享数据库的实例需要使用同一受控密钥。

支持单次和固定间隔：everySeconds=0 为单次；循环最小 60 秒，最大 366 天。nextAt 使用 Unix 毫秒，省略则默认一分钟后。循环从实际认领时间计算下一次；错过多次不补发历史动作。本批没有 cron、工作日历、时区规则及节假日补偿。

领取时通过版本条件更新，并在同一事务写入唯一触发及推进时间。同一调度有 claimed 时不再并发领取。每次触发使用持久触发 ID 生成 Operation 幂等键，不因进程重启重新调用未知动作。worker 当前每进程最多同时处理 4 项。

执行前重新读取创建者当前身份、能力权限、目标设备范围、能力版本和调度版本。修改或停用使旧版本预约失效；当前进程也协作取消在途调用，不能保证已经发往外部系统的副作用被撤销。调用失败、权限撤销及结果未知会停用对应版本的后续触发；旧预约的迟到结果不会覆盖用户已经编辑的新版本。外部目标锁和设备隔离仍约束新版本。

崩溃遗留 claimed 不自动恢复或按租约超时重播。运维明确独占时，`AUTOGO_RUN_RECOVERY=exclusive` 将其转为 unknown 并停用定义，供人工核对。原始触发幂等键可关联已经创建的 Operation。

## API

`GET /api/schedules` 需要 tool:view，返回当前租户可见的最近 200 个定义元数据；canManage 表示创建者可停用。管理员的历史查看仍检查设备当前分组。

`GET /api/schedules?id=ID&definition=1` 仅创建者可读取包含调用输入的完整定义。`occurrences=1` 查询最近 100 次触发，并复核关联 Operation 的可见范围。响应不允许缓存。

创建或修改使用 `POST /api/schedules`，需要 tool:invoke 和实际能力权限。新建省略 id 且 version=0；修改需要 id 和当前 version。固定能力的 target 必须和能力登记一致；设备能力可指定经授权的实际设备 ID。request.idempotencyKey 不能由调度定义填写。

创建时推荐提供 `Idempotency-Key`，同租户同键同创建者同定义返回原调度，同键不同定义拒绝。此键只处理创建；修改使用版本条件。定义中的 JSON 原文差异也可能导致幂等冲突。

```json
{
  "name": "每小时查询订单",
  "version": 0,
  "enabled": true,
  "everySeconds": 3600,
  "request": {
    "capability": "erp.check_order",
    "target": {"kind": "http", "id": "erp"},
    "input": {"orderId": "业务订单号"}
  }
}
```

上例目标以 `/api/capabilities` 实际登记为准，不会凭示例自动创建外部连接。

停用使用 `POST /api/schedules`：`{"action":"disable","id":"调度ID","version":当前版本}`。创建者即使已失去调用权限，只要仍可访问工具目录，也可停用自己的预约；不能停用他人的任务。在途副作用仍需核对。

任务页新增调度元数据、触发记录和停用入口；完整创建配置使用上述 API，本批没有可视化编排编辑器。

## 预约完整流程

新增内置函数能力 `workflow.dispatch`，目标 `{kind:"function",id:"workflow.dispatch"}`，需要 flow:run、device:control，以及调用入口要求的工具权限。

```json
{
  "capability": "workflow.dispatch",
  "target": {"kind": "function", "id": "workflow.dispatch"},
  "input": {
    "flow": "流程名",
    "revision": "从流程查询取得的固定内容版本",
    "deviceIds": ["设备ID"],
    "params": {"正文": "业务内容"}
  }
}
```

可将该 request 放入调度定义。预约前检查全部设备范围、持久隔离和流程内容版本，拒绝草稿；随后进入原派发队列，保存 Run 和输入快照。版本变化需要明确修改调度，不会自动改跑新脚本。输出 batchId 表示预约成功，不代表流程或业务成功；实际结果通过 `/api/runs` 查询。定时触发的 succeeded 只代表本次预约调用返回，不等待子批次业务验证。

触发历史保存预约返回的 batchId，便于查询和单独停止。停用调度只取消后续触发及当前调用；已经预约的流程批次需使用 `/api/dispatch/stop` 单独停止。

当前禁止已运行流程内部再次调用 workflow.dispatch，避免没有持久深度约束的递归派发。

## 实施边界

事务认领和触发去重已编写，尚未进行 MySQL/SQLite 验收。它们不等于跨实例设备栅栏、可恢复整个业务流程或严格一次副作用。能力服务的外部目标锁、设备隔离及禁止未知重播仍然生效。

调度参数目前在定义中加密保存，尚无统一凭据引用与运行时重新绑定契约；不要将短期令牌当成长生命周期调度配置。仍需配额、公平轮转、历史分页与归档、凭据轮换、可视化创建及更完整的工作流生命周期。
