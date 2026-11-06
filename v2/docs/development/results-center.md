# 通用成果中心与数据库归档

## 本轮实现范围

成果中心是平台无关的业务模块，分类由用户创建和维护，Agent 不自动创建分类。正文、结构化 JSON、逐条资料均保存到数据库，不生成服务器端 Markdown 报告文件。

已接入：

- 控制台“成果中心”：分页列表、分类/标签/标题筛选、分类新建/重命名/停用与恢复。
- 成果详情：受控 Markdown 展示、资料来源、JSON 数据、正文编辑及版本冲突保护。
- 工作流内置 JS 模板、定时 AI/JS/设备任务、固定版本工作流：下发时选择归档分类、名称规则、业务对象与标签。
- 任务页“成果”入口按 Run 筛选；未启用归档的历史任务不会虚构一份报告。
- API 与统一工具能力：同一套数据库仓库和租户/所属身份条件。
- 现有任务快照透传归档意图，在任务创建事务中建立成果记录。取消排队任务、中断和重启后仍保留成果；后台每两秒投影持久运行状态，不重跑设备动作。

“汇总分析”当前提供筛选后已加载记录的状态统计和索引导出，明确展示统计范围。不代表已经完成 AI 周报、跨期趋势、业务效果归因或自动经营分析。

## 存储与隔离

三张独立表：

| 表 | 职责 |
| --- | --- |
| result_categories | 用户的通用分类、版本及停用状态 |
| result_reports | 报告元数据、运行关联、归档状态、加密正文和结构化数据 |
| result_items | 逐条来源资料、类型、观察时间、稳定去重键和加密内容 |

所有访问显式绑定 tenant_id 和 owner_id。用户身份使用用户 ID；卡密身份使用 card:凭据标识；本地匿名模式为 anonymous。相同租户不同用户默认互不可见，不自动给管理员开放其他人的私有成果。卡密身份和用户登录身份不会仅因属于同租户就自动合并；外部客户端应使用预期所属用户的登录会话，或接受独立卡密身份的私有空间。

正文和资料复用现有数据库加密设施，信封同时绑定租户、所属身份及成果/资料 ID。多服务实例需使用一致的既有加密配置。数据库支持现有 MySQL/SQLite 两种后端；本轮自动化验证使用 SQLite，不能替代 MySQL 实库验收。

结构化 JSON 不强制统一为某个平台字段；脚本可在 data 中附加 schemaVersion。经常查询的标题、分类、业务对象、标签、时间、运行状态是独立元数据，正文不参与 SQL 全文搜索。资料建议区分 observation、action、analysis；没有采集到的指标保留 null 或缺省，不补成 0。

正文/结构化数据各不超过 256KiB，单条资料各不超过 128KiB，单报告最多 1000 条资料并限制总存储量。大截图不放入 Markdown 或 JSON Base64，使用现有证据引用；证据保留期与长期成果归档需分别管理，不能默认截图永久有效。

## 用户操作

1. 在成果中心创建如“每日工作汇报”“市场调研”“知识笔记”的分类。
2. 在工作流运行窗口或定时任务中启用自动归档，选择分类。
3. 可设置名称规则：{日期}、{业务对象}、{工作流名称}、{设备}。日期使用北京时间；业务对象留空时以设备标识代替，不凭空识别当前账号。
4. 多设备执行分别建立成果，任务页可进入对应 Run 的成果列表。
5. 分类停用保留历史成果，后续新任务必须更换分类或恢复分类。已有已预约任务不因后续分类停用而丢失归档记录。

成果状态 collecting/ready/failed/canceled/interrupted 与执行状态分别保存。ready 仅表示报告已归档；completed、successBy=model 不会被升级成业务效果已验证。

## 脚本返回结果

只需归档最终返回值时，选择归档位置后直接返回通用结构：

```js
export default async ({ tools, params }) => {
  // 业务动作仍调用清单中允许的工具；此处仅展示返回契约。
  return {
    markdown: '## 今日发现\n本次实际核对后的总结。',
    data: { schemaVersion: 1, findings: [], missingMetric: null }
  };
}
```

后台保存 Markdown 正文与 data；普通 JSON 返回值也可归档，会生成包含执行元数据和 JSON 的报告，不会自动调用模型。

`ai.task` 的 `message` 返回模型 `finish(message=...)` 的公开汇报；没有公开汇报时才返回状态提示。`summary` 单独保留这份汇报，`statusMessage` 保持“执行完成／已停止”等状态文字，`ok` 和 `outcome` 仍按实际执行结局返回。汇报不等于已通过业务验收，不保存隐藏推理作为成果。AI 子运行同时持久化公开汇报与 Notes，超过运行输出的 16KiB 限制会标记 `truncated`，不阻断收尾。

只转发 `message` 的既有固定模板无需更改源码或版本；成果正文优先采用 `markdown`，其次展示 `summary`／`message`，并保留完整的小型原始 JSON。大型成果仍应通过 `results.append/update` 分段保存。历史运行若已丢失汇报，不会凭空恢复，也不会自动重新操作手机。

需要分阶段保留资料时，将下列能力及版本 1 加入只读模板 manifest.tools 白名单：

```js
await tools.call('results.append', {
  item: {
    key: '稳定的来源编号',
    kind: 'observation',
    title: '资料标题',
    source: '可复核的来源链接或定位描述',
    author: '实际读取的作者',
    observedAt: Date.now(),
    markdown: '实际观察的摘要',
    data: { schemaVersion: 1 }
  }
});
```

已启用自动归档的内部任务可以省略 reportId，由可信 Run 上下文解析本任务成果。外部调用需要提供自己的 reportId。同一资料 key 重试必须传相同内容（包括 observedAt），否则返回冲突，不能每次重试重新生成时间戳或换 key 来规避去重。

工具：

| 能力 | 参数和用途 |
| --- | --- |
| results.create | categoryId、title、markdown、data 等，返回 reportId；独立创建成果，不冒充关联设备任务 |
| results.append | reportId（内部任务可省略）、item；稳定键追加资料 |
| results.get | reportId（内部任务可省略）；读取正文、数据与资料 |
| results.update | reportId、version、markdown、data；按版本更新正文，不覆盖原始资料或设备任务状态 |

results.create/append/update 需要 result:edit，get 需要 result:view；统一工具入口另检查 tool:invoke。参数、归属和版本冲突明确判定为拒绝，不将这些情况升级为未知写入占用。外部 MCP 通过现有 list_capabilities / invoke_tool 调用，目标为 function，target_id 为对应能力名。

## HTTP API

全部接口使用现有认证，不开放匿名公网写入；不要从请求正文指定租户或所属用户。

- GET /api/result-categories：当前身份的分类。
- POST /api/result-categories：创建或按 id + version 更新分类；archived=true 停用，false 恢复。
- GET /api/results：分页查询；支持 categoryId、q、tag、state、runId、limit、before、beforeId。
- POST /api/results：创建；Idempotency-Key 请求头必填，同键不同内容返回 409。
- GET /api/results?id=...：读取成果详情。
- POST /api/results?id=...&action=append：请求体为一条资料。
- POST /api/results?id=...：按 version 更新 markdown/data。
- GET /api/results?id=...&format=markdown：从数据库即时输出下载，不在服务器磁盘创建报告文件。

前端 Markdown 为受控子集，支持标题、列表、代码块、表格、加粗和 HTTP/HTTPS 链接；不执行原始 HTML，不自动加载外部图片。JSON 导出在用户浏览器生成。

## 尚未实现及验收边界

- 初次实现的本地验证不代表线上端到端验收；部署后的诊断及修复记录见下文。
- 未实现跨用户共享授权、全文检索、独立指标时序表、自动 AI 汇总、消息渠道通知和长期截图迁移。
- 手机端 AI 内部另用的租户卡密不是原用户登录身份；本轮由任务返回值归档到提交者名下，不通过租户卡密替他写入私有报告。未来需要 AI 直接阶段写入时，必须补充受限的任务身份委托，不能接受客户端伪造 owner_id。
- 从固定版本工作流编辑器启用归档时使用现有 workflow.dispatch 契约，流程需有可用固定版本；关闭归档时保留原有运行入口。

## 本地验证（2026-11-06）

- SQLite 专项通过：租户/用户隔离、密文归属绑定、同键重放与冲突、资料去重、版本冲突、任务与归档原子创建、取消保留资料、Markdown 返回契约及不提升模型验证等级。
- HTTP 与统一工具专项通过：分类与成果读取/写入、只读角色拒绝、伪造租户字段拒绝、Markdown 即时导出、无效分类明确失败后后续正常调用不被锁住。
- 真实 Node + SQLite + 现有队列专项通过：固定 JS 返回沿原运行记录保存，并投影到用户的数据库成果；未连接手机。
- 派发快照作用域与自动化下发相关专项通过。
- 前端 TypeScript 检查及生产构建通过；Vite 提示单个包超过 500kB，构建未失败。
- Linux amd64 服务端交叉构建通过。

构建验证不代表已部署或线上页面已更新，也不替代 MySQL 实库与浏览器完整交互验收。

## 部署后结果回传诊断（2026-11-06）

- 线上用户的成果分类与天气报告可读取，页面和数据库归档链路已工作。任务 `b2ETMQMHUQXT2MAUB47ZFEU4SX6-1` 已完成，报告中原始返回仅为城市、`message: 执行完成`、16 步及空 Notes。
- 同次设备日志保留了 AI `finish(message=...)` 的完整北京天气汇报，证明正文在编排器结果转换时丢失，原因是先前 `RunResult` 没有最终答复字段，`ai.task` 又只返回 `Human()` 状态。
- 修复范围是公开答复的解析、编排器结果、AI 运行持久化、`ai.task` 回传和通用成果正文投影；不修改已发布固定模板，不改变会话、设备队列及报告归属。
- 本次线上诊断只读查询并查看报告，未重新执行手机任务，未回填或覆盖原有成果。代码修复与线上部署状态须分别确认。
- 修复后专项通过：公开汇报经过真实动作解析、编排器和 SQLite 运行记录保存；无公开答复时不把思考内容当成果；超长答复和 Notes 显式截断；通用正文投影、原始数据保留、用户隔离及既有 AI 收尾专项均通过。
- 使用 Node 加载未经修改的 `weather-search@1.0.0`，模拟工具的最终汇报返回，确认模板原样传出汇报；这项验证没有连接真实手机或线上模型。Linux amd64 服务端交叉构建通过，尚未部署此修复。
