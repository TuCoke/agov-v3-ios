# 新增运行契约

## 设备执行

注册增加 `sessionId`、`commands` 和 `command_journal_v1`。连接代次由 Agent 随会话生成，命令开始前核对；服务端替换连接时关闭旧连接，并将回执绑定来源连接对象。

`command_result` 根据 `requestId` 查询原命令；`command_cancel` 仅取消尚未开始的命令。查询超时或取消等待不会被当作设备没有执行。

管理员可使用 `GET /api/devices/receipt?operationId=...` 查询本租户已登记设备操作的回执，不允许任意 ID 读取历史。此查询不会自动修改 Operation 结论或解除隔离。

## 凭据

`GET /api/credentials` 返回引用、版本、启用状态及更新时间，不返回明文。`POST` 接收 `ref`、`version`、`enabled`、`secret`，更新与审计在同一事务。工具配置使用 `credentialRef`；旧式 `credentialEnv` 保留兼容，但不能同时填写。

执行时读取当前版本，撤销和更新影响后续调用。已经发出的网络请求无法因撤销而被假装撤回。这里实现的是业务凭据更新，尚未实现加密主密钥全量轮换。

## 证据与事件

`/api/artifacts?runId=...` 查询或上传运行证据，`?id=...` 下载。大小上限 16 MiB，当前支持 PNG、JPEG、JSON 和纯文本。下载前复核 Run 和设备范围，并核对内容摘要；文件作为附件返回。

证据默认 7 天后不可查询，后台保留服务按批清理文件和索引，删除失败会留待重试。审计及运行历史的归档和完整保留政策仍需继续实现。

`GET /api/runs/stream?runId=...` 提供 SSE，`Last-Event-ID` 是该 Run 的事件序号。事件来自数据库，连接期间持续复核当前身份和设备范围。

成功 Operation 的输出加密保存，与终态和事件同事务提交。相同幂等请求可读取已保存结果继续变量绑定；旧历史没有采集的输出不能凭空恢复。

## 人工与回调

流程新增 `创建等待`、`等待事件`、`人工确认`。等待配置放在 `等待节点`，不复用原来的数字型 `等待` 字段。

- `创建等待` 用 `kind=callback|human`、`saveAs`、`timeoutSeconds` 生成持久节点。
- 回调节点将 ID、令牌写入当前运行私有变量 `saveAs.id`、`saveAs.token`，可绑定给后续第三方工具。
- `等待事件` 通过 `reference` 读取原节点 ID；`人工确认` 合并创建与等待。
- `/api/workflow/waits?runId=...` 提供受授权查询及带版本的人工确认。
- `/api/callbacks/workflow` 接收 `Authorization: Bearer <节点令牌>` 和 JSON 结果；只允许对应的有效回调节点结束一次。

等待结果加密保存，确认与审计同事务。运行结束、过期或版本变化拒绝确认。当前等待由活跃执行器轮询；重启后的自动恢复、人工操作期间的控制权挂起和补偿尚未形成完整闭环。


## 业务结果人工核对

`GET /api/runs/verifications?runId=ID` 返回最近 100 个核对版本，按版本倒序。读取要求 audit:view 和当前设备范围。

`POST` 同一路径，JSON 字段：`version` 为上次核对版本（首次 0）、`verdict` 为 confirmed/rejected、`note` 为非空说明（最多 2000 字节）、`evidence` 为 1 至 20 个当前运行的有效证据 ID。

只允许实名用户在拥有 audit:view、flow:run、device:control 时签署，且运行必须为 completed。租户、核对人、运行版本和证据摘要由服务器装配，客户端不能自报。并发修正返回 409；核对历史追加，不覆盖旧结论。说明与证据引用加密存储，核对与操作审计处于同一事务。

核对只记录人工判断，不改写原执行状态，不登记自动发布成功，不解除未知动作隔离，不自动重跑。证据按保留策略删除后仍保留当时的 ID 与 SHA256；摘要本身不证明业务目标已经达到。平台自动核对器及业务发布登记闭环仍需另行实现。
