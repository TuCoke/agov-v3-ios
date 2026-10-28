# 条件与第三方工具调用

本说明对应已实现的工具执行链。它覆盖内部 Go 函数、已配置 HTTP API 和外部 MCP 工具；旧手机命令尚未全部迁入统一 Operation。

第10批新增动态设备目标的 device.* 能力、workflow.dispatch 及持久定时调用，主要自动化写路径已接入，尚未编译和运行验收。具体接口、兼容变化及仍未覆盖的入口见 device-execution-safety.md、persistent-schedules.md。

## 对用户需求的对应

可以在流程达到条件后调用第三方 API 或工具。流程的“调用工具”步骤读取注册能力，“条件”读取输入变量或前一步工具输出。三种执行方式均经过统一授权、JSON Schema 校验、持久操作记录、幂等和目标控制权。

参考 [条件流程示例](./examples/conditional-tools.json) 和 [服务端配置示例](../../deploy-server/integrations.example.json)。示例中，读取审核结果后，仅在 approved 等于 true 时提交订单。示例地址不会自动调用；需要管理员配置真实租户、端点及凭据，并显式设置 AUTOGO_INTEGRATIONS_FILE。

## 配置与凭据

AUTOGO_INTEGRATIONS_FILE 指向 JSON 配置文件。每条工具必须指定 tenantId、唯一能力名称、类型、端点、输入 Schema；connectionId 表示共享的外部系统目标，同一租户同一目标串行执行。不填时使用能力名称作为目标。

HTTP 类型只支持固定端点的 GET/POST。调用方不能覆盖主机、路径、认证头或工具所属租户。默认要求 HTTPS；allowHttp 仅用于管理员明确配置的测试/内网端点。禁止自动跟随重定向，避免凭据被转发。GET 输入按参数写入查询字符串；POST 发送 JSON。响应及参数均有大小上限。

凭据使用 credentialEnv 引用环境变量，发送时转成 Bearer 认证头；不在接口能力列表、操作记录或事件中保存明文。配置中不要将凭据放进 URL。配置变更和凭据轮换后需要重启当前服务。

外部 MCP 类型使用 kind=mcp，endpoint 指向 Streamable HTTP MCP 端点，remoteTool 指定远端工具名称。本地 inputSchema 固定暴露输入契约。服务先初始化 MCP 会话再调用工具，错误结果不会被登记成功。当前不支持外部 stdio、SSE 旧传输或交互式 OAuth 授权。

内部 Go 函数通过 integration.RegisterFunction 编译期注册，使用同样的 Definition、Validator 和 Executor。当前内置 system.time 可用作连通性检查。

## 权限

| 权限 | 用途 | 预置角色 |
| --- | --- | --- |
| tool:view | 查看能力及有权访问的操作记录 | 管理员、操作员、只读 |
| tool:invoke | 提交工具操作 | 管理员、操作员 |
| tool:reconcile | 人工核对未知结果并释放目标 | 管理员 |

租户专有工具只能被相同租户调用。普通成员只能读取本人发起且仍有当前能力权限的操作；有 audit:view 的管理员可以读取本租户历史。调用身份来自 HTTP/MCP 认证上下文或后台流程的可信上下文，不从参数中读取 tenantId。

## HTTP 与 MCP 接口

| 接口 | 用途 |
| --- | --- |
| GET /api/capabilities | 当前身份可调用的能力定义与 Schema |
| POST /api/operations | 执行工具；同步返回操作状态及本次输出 |
| GET /api/operations | 最近 100 条有权访问的操作元数据 |
| GET /api/operations?id=ID | 单操作状态 |
| GET /api/operations?id=ID&events=1 | 有序状态事件 |
| POST /api/operations/reconcile | 管理员核对 unknown 操作 |

提交示例：

```json
{
  "capability": "erp.submit_order",
  "target": {"kind": "http", "id": "erp"},
  "input": {"orderId": "order-1"},
  "idempotencyKey": "本次用户提交的唯一键"
}
```

也可通过 Idempotency-Key 请求头提交幂等键。两处同时提供时必须一致。重复请求返回原操作，不重新执行。键与请求指纹按租户隔离；参数、目标、能力版本或发起者不同会冲突。

MCP 新增 list_capabilities、invoke_tool 和 get_operation，在 /mcp?tools=tools 或 full 工具集中可用。invoke_tool 参数为 capability、target_kind、target_id、input 和 idempotency_key。人工核对不暴露为模型工具，避免模型自行解除未知结果控制权。

## 条件与结果绑定

条件支持 eq、ne、contains、gt、gte、lt、lte、exists。不存在的变量除 exists 外会报错，不会被默认当成空串。工具输出通过“保存为”写入本次运行的私有变量；例如审核结果.approved 可用于下一步条件。工具 JSON 参数中的 {{变量名}} 在值层替换，包含引号和反斜杠的内容仍为数据。

工具步骤和标记为“提交”的步骤只执行一次，不使用普通观察步骤的自动重试。旧任务编排也取消了整条流程失败后的自动重播。手动重试仍是新的业务决定，用户必须核对之前产生的外部副作用。

## 结果未知与人工核对

正常路径为 queued → running → succeeded。只读执行失败可记为 failed；有副作用的执行异常、超时、断线和异常输出保守记录为 unknown，不推断第三方未执行。

目标控制权保存在数据库中。unknown 时不释放，后续同目标操作会被阻止；不会通过 TTL 自动抢占未知执行者。管理员先核对外部系统，再提交：

```json
{"id":"操作ID","version":3,"state":"succeeded","note":"已在第三方系统确认生效"}
```

state 只允许 succeeded 或 failed，version 必须等于查询到的当前版本。核对状态、核对人、说明、事件和控制权释放在同一事务提交。

若进程在执行期间退出，遗留 running 和控制权不会自动重放。确认独占数据库且旧进程已停止后，可以使用 AUTOGO_RUN_RECOVERY=exclusive 启动恢复，将遗留运行标为待核对。多实例共享数据库时不能启用该全局恢复选项。

操作元数据和事件不保存输入正文、输出正文或凭据，减少敏感数据留存。因此重复成功请求不会重新返回原输出；需要后续条件依赖输出时，历史结果缺失会中止流程并要求核对。HTTP 返回成功状态码只说明请求已被服务处理，业务调用方仍须检查 operation.state。

## 验证范围与限制

已有测试覆盖真实 HTTP 与 MCP 调用、JSON Schema、参数安全替换、并发幂等、租户隔离、超时和重定向、事件事务回滚、目标控制权及人工核对。当前数据库验证使用 SQLite，MySQL 实库仍需验证。

本次没有把所有旧手机控制、AI、定时器和直接命令迁入 Operation 执行链。流程、MCP 写工具和主要人工入口已接入进程内控制会话；全入口覆盖、Agent 栅栏令牌、完整流程版本快照和整个目标目录迁移仍未完成。不能因工具 API 已实现而宣称整体企业级重构已完成。
