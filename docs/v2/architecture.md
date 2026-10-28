# v2 架构评审与改造范围

> 文档入口：[v2 重构文档](./README.md)。第 5 节为早期目标结构，当前目标目录以[目录规划与迁移映射](./directory-structure.md)为准；本文保留原始评审背景。

> 补充评审：[架构修订建议](./architecture-revision.md)（2026-10-28，待讨论）。其中补充了设备控制权、操作不确定性、流程版本、单机版共享边界及故障验收；评审通过后再合并为统一方案。

> 状态:草案(待评审)
> 范围:`server` 服务 + `agent` 内核(不含 web 控制台重构)
> 基线:`v2` 分支,起点 `feat/autogo-align@8764b19`

---

## 0. 这份文档的可信度分级

写文档最容易犯的错是把"看代码推出来的"和"真机验证过的"混在一起。本文用三个标记:

| 标记 | 含义 |
|---|---|
| **【实证】** | 读过代码、数过行、跑过命令,可以复现 |
| **【推断】** | 从代码结构推出,未真机验证 |
| **【待验证】** | 必须真机/实验才能定,**不排期** |

排期里只出现【实证】和【推断】的项;【待验证】统一放第 10 节。

---

## 1. 结论摘要

1. 现在的系统**能跑,但"成功"不可信**:8 类高频动作没有回执,服务端用固定 `sleep` 当作成功。【实证】
2. 控制台的「试跑」会绕过提交闸,把小红书笔记真的发出去。【实证】
3. 任务体系有 **4 套并存**的实现,全部在内存里,重启即丢,派发链路没有"停止"。【实证】
4. 加一个设备能力要改 **5 处**清单,漏一处是静默错误(已经因此崩过一次)。【实证】
5. 结构上的根因不是"代码烂",是**状态散在进程里、约定散在注释里**。

v2 的目标不是"重构",是把这三件事做实:**状态进表、约定进类型、能力进目录**。

---

## 2. 现状(实证数字)

| 项 | 数值 | 说明 |
|---|---|---|
| `server/` Go 代码 | 21,363 行 / 102 文件 | 不含 web/site |
| 其中 `main.go` | 约 3,000 行 / 71 函数 | 37 条 HTTP 路由 + 2 条 WS 读循环 + 装配 + 业务 |
| `agent/` Go 代码 | 9,608 行 / 63 文件 | 24 个包 |
| agent 命令 | **98** 条(`core.Register`) | 14 条同步 / 84 条自行 `go` |
| MCP 工具 | **79** 个(`add(mcp.NewTool(...))`) | 一份实现 |
| 同一批能力的清单 | **5 处** | agent 98 / MCP 79 / `perm.Tool` 81 / `perm.DangerousCmd` 4 / `isManualAction` 12 |
| 控制面 WS 消息 | 32 种 | `router/` |
| HTTP 路由 | 37 条 | 现全部写在 `main.go` |
| 数据库表 | 13 张 × 2 方言(MySQL/SQLite) | 25 条 `CREATE TABLE` |
| Go module | 16 个 `go.mod` | 含 `android-agent`、`AutoGo-src` 等历史副本 |
| 构建/部署脚本 | 84 个(.bat 36 / .ps1 29 / .sh 19) | 无 CI、无 Makefile |
| 测试文件 | 29 个 `_test.go` | `replay.go`、`core`、`commands` 零测试 |
| 健康检查 / 版本号 | 0 | `/healthz` 全仓 0 命中 |

---

## 3. 已确认的问题

### 3.1 P0(会造成不可逆后果)

| # | 问题 | 证据 | 后果 |
|---|---|---|---|
| 1 | **「试跑」绕过提交闸** | `router/clientcmds.go:238-249` 直接 `flows.Run`,不调 `applyFinish`;模板 `flows/templates/小红书发布-完整.json` 第 32 步 `"禁用":false` | 在流程编辑器点「试跑」= 真的发布;且 `tryRun` 用的是 `devices[0]`,可能发到错误账号 |
| 2 | **8 类动作零回执** | `flows/replay.go:159-190`:`亮屏/强停App/打开App/点坐标/滑动坐标/按键/输入/等` 只 `SendCmd` + `sleep` | 设备离线、点偏、被弹窗挡住,一律报"成功" |
| 3 | **超时 ≠ 没执行** | `hub/query.go:43-47` 超时只删 waiter,不通知设备 | 调用方按失败重试 → 点两次 / 发两遍 |
| 4 | **派发链路无取消** | `dispatch/queue.go` 无 `Stop`;`runFlow` 的 `gate` 恒返回 `nil`(`queue.go:164-170`) | 用户点「停止」,流程照跑 |
| 5 | **C++ 断言跨 cgo 直接 abort** | `agent/images/match.cpp:20-21` `cv::resize` 未防尺寸 0;`cv::Mat::operator()` Rect 越界会 `CV_Assert` | 进程当场消失,无 Go 栈,表现为"莫名掉线" |

### 3.2 P1(会导致错误归因/难排查)

| # | 问题 | 证据 |
|---|---|---|
| 6 | `Query` 写失败不早退,等满超时后报"查询超时" | `hub/query.go:36-43` |
| 7 | 设备掉线不清 waiter,挂着的请求等满超时 | `hub.RemoveDevice` 未处理 `opWaiters` |
| 8 | 全仓仅 2 处 `recover()`,均在 `brain/manager.go` | agent 命令 worker、`flows.Run`、派发队列崩了就是整进程退出 |
| 9 | 无优雅关闭,只有 `ListenAndServe` | `main.go` 无 `signal` / `Shutdown` |
| 10 | 任务/队列全部内存态 | `dispatch/queue.go:64-70`、`tasks` 对 `store` 引用 0 |
| 11 | 流程库全租户共用 | `main.go:304` 注释「(现阶段流程全局)」;`flows.Store` 接口无 tenant 参数 |
| 12 | 素材库无租户概念 | `materials/materials.go` 全文 `tenant` 命中 0 |
| 13 | 重复派发会发两遍 | `Batch.ID` 内存自增,无幂等键 |
| 14 | MCP 调用零审计 | `mcp` 包内 `Audit` 命中 0,而 HTTP 侧有 32 处 |

### 3.3 P2(工程债)

| # | 问题 | 证据 |
|---|---|---|
| 15 | 同一 `Cmd` 定义两份,已出现字段分叉 | `agent/core/core.go:22-65` vs `server/proto/proto.go:56-109` |
| 16 | 两个 `utils.dex` 不同构建 | 35,476B(`8A80ABA7…`)vs 37,364B(`CAA8CFCD…`) |
| 17 | `match.cpp` 两份完全相同,`inject.c` 两份已分叉 | agent 108 行 vs sdk 72 行 |
| 18 | `perm.Tool` 2 个孤儿(`pause_kernel`/`self_uninstall`),`toolGroups` 1 个幽灵(`ui_wait`) | 启动自检只校验一个方向 |
| 19 | 注释与代码不一致 | `store/store.go` 说"SQLite 已去掉"而代码支持双后端;注释引用不存在的 `actproto.go`;`perm.All` 注释称"测试会遍历"但 `perm/` 无测试 |
| 20 | 流程模板 45 个 `等`,占步骤数 44% | 三个模板合计约 103~130 秒纯睡眠 |

---

## 4. 设计原则

任何改动先过这五条:

| # | 原则 | 反面(现状) |
|---|---|---|
| 1 | **状态要有归属**:每个状态只在一处权威 | 设备在线:内存、日志、DB 各一份 |
| 2 | **命令必须有回执**:没有 ack 的调用等于没发生 | 8 类动作 `SendCmd` 后 `sleep` |
| 3 | **契约只定义一次**:其余处靠生成 | `Cmd` 两份、能力五份 |
| 4 | **不可逆动作必须可确认**:能验、能停、能查 | 「试跑」直接发布 |
| 5 | **复杂度按需引入**:不为架构而架构 | 21k 行不套四层 DDD |

---

## 5. 目标结构

```
autogov/
├── go.work
├── protocol/                  线协议(零依赖)
├── capability/                能力目录(唯一事实源)
│
├── server/
│   ├── cmd/server/            开机:flag → app.Run()
│   └── internal/
│       ├── app/               装配 + 优雅关闭
│       ├── api/               HTTP 资源面(37 路由)
│       ├── wsapi/             控制台 WS(32 消息)+ 权限 PEP
│       ├── mcpapi/            MCP:registry + pipeline + tools/
│       ├── agentapi/          设备 WS + 二进制帧
│       ├── device/            设备会话 + CommandAck + waiter
│       ├── exec/              Job 状态机 + 队列 + 回放
│       ├── scheduler/         定时(Schedule)
│       ├── brain/             AI 编排(本期不动)
│       ├── identity/          perm + 会话
│       ├── store/             持久化
│       ├── media/             素材
│       ├── rtc/               WebRTC SFU
│       └── obs/               日志 / 审计 / 指标 / health
│
├── agent/
│   ├── cmd/agent/
│   └── internal/
│       ├── kernel/            连接 + 分发 + 回执 + 自更新
│       ├── commands/          98 条命令桥
│       ├── platform/          motion/capture/uiacc/images/...
│       └── bridge/            utils.dex 桥 + 内嵌资源
│
├── shell/                     安卓壳(cloud / local 公共 core)
├── sdk/                       对外 SDK
├── business/                  原 biz(只依赖 MCP)
└── deploy/                    构建脚本收敛为 6 个入口
```

### 5.1 依赖规则(可由工具检查)

| 包 | 可以依赖 | 禁止依赖 |
|---|---|---|
| `protocol` / `capability` | 标准库 | 一切第三方 |
| `api`/`wsapi`/`mcpapi`/`agentapi` | 服务层 + `protocol` | 直接 `SendCmd`、直接写 SQL |
| `device` | `protocol` / `rtc` | 入口包 |
| `exec` | `device` / `capability` / `store` | 入口包 |
| `brain` | `device` / `exec` | 入口包 |
| `agent/platform` | 标准库 | `agent/kernel` |
| `agent/kernel` | `protocol` / `capability` | 具体能力包(用接口注入) |

### 5.2 状态归属

| 状态 | 权威 | 其他模块 |
|---|---|---|
| 设备在线 / 前台 App | `device` | 只读 |
| 命令 ack | `device` | 只读 |
| Job 状态 | `exec` | 只读 |
| Schedule 的下次运行时间 | `scheduler` | 只读 |
| 租户 / 角色 | `identity` | 只读 |

**本期不做四层 DDD**,只有三类包:入口(协议翻译)→ 服务(用例)→ 领域模型 + 基础设施。

---

## 6. 四个核心机制

### 6.1 Capability(能力目录)

**解决**:同一批能力被列举 5 处,漏一处静默失效。

```go
type Capability struct {
    Name   string      // "tap"
    Params []Param     // 参数 + 类型 + 是否必填
    Result string
    Perm   perm.Point  // 权限点
    Group  []string    // sense/act/app/vision/...
    Verify bool        // 是否需要验生效
    Danger bool        // 是否不可逆(替代 DangerousCmd)
    Manual bool        // 是否算人工接管(替代 isManualAction)
}
```

三个投影:

| 投影 | 消费者 | 产物 |
|---|---|---|
| ① | `mcpapi` | `tools/list`(带 schema / annotations) |
| ② | `wsapi` | `cmd` 白名单 + 权限点 |
| ③ | `agent/kernel` | 启动自检:注册的命令 ⊆ 目录 |

**本期只做"元数据集中 + 启动自检",不做代码生成。**

### 6.2 CommandAck(命令回执)

**解决**:8 类动作零回执。

```go
type Ack struct {
    ID       string
    State    string  // accepted | running | done | canceled | timeout
    Executed string  // inject_input_event | dev_input | input_cmd
    Effected *bool   // nil = 未验证
    Reason   string  // not_found | not_effective | offline | rejected
}
```

**生效判据用现有零件拼,不引入新 API**:

```
动作前: uiDump()                       ← 已有
动作:   注入
动作后: waitForIdle(400, 2000)         ← 已有(Utils.java:482)
        uiDump()                       ← 已有
判据:   两次 dump 的签名(可见文本 + 关键坐标)是否变化
```

理由:`waitForIdle` 与 `uiDump` 都是**已在生产验证**的路径;不改变 `UiAutomation` 的连接方式,没有"事件收不到"的风险。

**只对不可逆动作开**(发布 / 删除 / 卸载 / 清数据 / 推内核),日常点击不加,避免每条 +100~300ms。

> 事件方案(`UiAutomation.executeAndWaitForEvent`)理论上更省,但能否在现有反射构造的连接上收到事件**未知**,见第 10 节。

### 6.3 Job(任务状态机)

**解决**:四套任务实现并存、重启即丢、停不下来。

```
Campaign(一次派发)
  └── Job(一台设备跑一条流程)   ← 可取消 / 可重试
        └── Step(一步)          ← 存在 job_events 里
              └── Attempt
```

```
queued → running → succeeded
             ├──→ failed
             ├──→ needs_human
             ├──→ canceling → canceled
             └──→ interrupted(重启时)
```

规则:
- 取消只在**步边界**生效,不发 SIGKILL
- 重试是 **Step 级**,不整条重跑
- 重启后 `running` → `interrupted`,**不自动续**,由人决定
- `jobs.state` 是缓存,`job_events` 是真相

### 6.4 Schedule(定时)

**解决**:需要定时触发,且不能让"到点生成"和"执行"耦合。

```
schedules(cron + timezone + overlap + misfire + next_run_at)
   └── 到点 → schedule_runs(唯一键幂等)→ 生成 Campaign
```

三条必须的语义:

| 策略 | 默认 | 理由 |
|---|---|---|
| `overlap` | `skip` | 上一轮没跑完又起一轮,同一块屏幕被两个流程抢 |
| `misfire` | 窗口内补一次 | 全补会在重启后造成"补跑风暴" |
| `next_run_at` | 从**上次计划时刻**推进 | 从 `now` 推进会累积漂移 |

---

## 7. 数据模型(新增 4 张表)

```sql
CREATE TABLE jobs (
  id          VARCHAR(40) PRIMARY KEY,
  tenant_id   VARCHAR(64) NOT NULL,
  campaign_id VARCHAR(40),
  device_id   VARCHAR(64) NOT NULL,
  flow_name   VARCHAR(128) NOT NULL,
  params      TEXT,
  state       VARCHAR(16) NOT NULL,
  step_no     INT DEFAULT 0,
  total_steps INT DEFAULT 0,
  attempts    INT DEFAULT 0,
  idem_key    VARCHAR(96) NOT NULL,
  err         TEXT,
  created_at  BIGINT, started_at BIGINT, ended_at BIGINT
);
CREATE UNIQUE INDEX uq_jobs_idem ON jobs(idem_key);
CREATE INDEX idx_jobs_pick ON jobs(device_id, state);

CREATE TABLE job_events (
  job_id  VARCHAR(40),
  seq     INT,
  type    VARCHAR(24),   -- claimed/step_started/step_result/cancel_requested/finished
  step_no INT,
  attempt INT,
  payload TEXT,
  at      BIGINT,
  PRIMARY KEY (job_id, seq)
);

CREATE TABLE schedules (
  id          VARCHAR(40) PRIMARY KEY,
  tenant_id   VARCHAR(64) NOT NULL,
  name        VARCHAR(128) NOT NULL,
  cron_expr   VARCHAR(64) NOT NULL,
  timezone    VARCHAR(64) NOT NULL,
  flow_name   VARCHAR(128) NOT NULL,
  params      TEXT,
  device_ids  TEXT,
  overlap     VARCHAR(8)  DEFAULT 'skip',
  misfire     VARCHAR(12) DEFAULT 'once',
  window_sec  INT DEFAULT 300,
  jitter_sec  INT DEFAULT 0,
  enabled     TINYINT DEFAULT 1,
  next_run_at BIGINT NOT NULL,
  last_run_at BIGINT,
  created_by  VARCHAR(64),
  created_at  BIGINT
);
CREATE INDEX idx_sched_due ON schedules(enabled, next_run_at);

CREATE TABLE schedule_runs (
  schedule_id  VARCHAR(40),
  scheduled_at BIGINT,
  fired_at     BIGINT,
  campaign_id  VARCHAR(40),
  status       VARCHAR(16),
  PRIMARY KEY (schedule_id, scheduled_at)
);
```

> `schedule_runs` 的主键 `(schedule_id, scheduled_at)` 是幂等的全部秘密:重启后重复扫到同一个计划时刻,插不进去就说明已生成过。

---

## 8. 三条链路

### A. 控制台点一下

```
wsapi 收到 {"type":"cmd","cmd":"tap"}
  → capability 查权限点 / 是否需要验生效
  → identity   判角色
  → device     建 Ack(id) → agentapi 下发
  → agent/kernel → platform/motion 注入
  → ack{executed, effected}
  → device 命中 waiter → wsapi 回前端
```

### B. 手动派发

```
api /api/dispatch
  → exec.CreateCampaign(flow, materials, devices)    ← 唯一入口
  → jobs(每设备一行, queued)
  → worker: claimNext(device) → 跑 Step
       每步: append job_events → 经 device 下发 → 拿 ack → 更新 step_no
  → succeeded / failed / needs_human
```

### C. 定时到点

```
scheduler(10s ticker)
  → 抢到点的 schedules
  → 插 schedule_runs(唯一键挡重复)
  → 按 overlap / misfire 判断
  → exec.CreateCampaign(...)                          ← 与链路 B 同一个函数
  → next_run_at = cron.Next(上次计划时刻)
```

---

## 9. Q2 范围

### 9.1 目标

> **设好的时间能准时发,发出去了能确认,出错了能查,中途能停,不会发两遍。**

### 9.2 六项(含边界)

| # | 做什么 | 最小可用版本 | 明确不做 | 工期 |
|---|---|---|---|---|
| 0 | **止血** | `flow_run` 接提交闸 + 3 处 `recover` + `/healthz` | 不做全量 panic 治理 | 2 天 |
| 1 | **Job 地基** | `jobs` + `job_events` + worker(同设备串行、全局 5) | 不拆 Step/Attempt 表;不做优先级队列 | 2 周 |
| 2 | **能停能续** | `Gate` 接取消 + `Stop(jobID)` + 手动"从第 N 步继续" | 不做暂停后原样恢复;不做步内即时打断 | 1 周 |
| 3 | **回执** | agent 统一 ack(15s 超时补)+ 5 个动作验生效 | 不给 98 条全加;不做 L4 业务验收 | 1.5 周 |
| 4 | **幂等 + 频控** | `idem_key` 唯一索引 + 每账号每天上限 | 不做滑动窗口;不做按平台细规则 | 1 周 |
| 5 | **定时** | `schedules` + ticker + 三个策略 + 列表 UI | 不做秒级;不做 DAG | 1 周 |

### 9.3 明确不做(本期)

| 不做 | 何时 |
|---|---|
| 设备租约(一台设备同时一人用) | 有第二个操作员时 |
| Capability 代码生成 / 三投影 | Q3 |
| 拆 `main.go` | Q3 |
| MCP annotations / outputSchema / 审计 | Q3(或接外部客户时) |
| 设备池 / 能力匹配 / 坏机隔离 | 设备超 50 台 |
| 配额 / 计量 / 计费 | 开始按量收费 |
| flows / 素材租户隔离 | 有第二个真客户 |
| 工作流版本化 / SLA / 灾备 / OAuth / MCP 网关 / 微服务 | 不做 |

### 9.4 排期(12 周)

| 周 | 内容 |
|---|---|
| 1 | 止血三项 |
| 2–3 | `jobs` / `job_events` + worker 接上现有 dispatch |
| 4 | 状态机 + `Stop` + `Gate` 接取消 |
| 5–6 | agent 统一 ack + 5 个动作验生效 |
| 7 | 幂等 + 频控 |
| 8–9 | `schedules` + 调度循环 + UI |
| 10 | 事件查询 UI(哪一步失败、当时证据) |
| 11–12 | 联调 + 真机回归 + 缓冲 |

### 9.5 验收(能演示这 8 条即为达标)

1. 设"每天 09:00,3 台设备各 2 条",到点自动生成 6 个 job
2. 界面能看到排队 / 执行中 / 第几步
3. 点「停止」→ 3 秒内在**步边界**停下,状态 `canceled`
4. 重启服务端 → 未完成的变 `interrupted`,不自动重跑
5. 点「从第 12 步继续」→ 前 11 步不重放
6. 一条失败能点开看:第几步、命令、回执、错误分类
7. 重复点「立即派发」不会多发一条
8. 某账号当天第 21 条 → 标"超频,已跳过"

---

## 10. 待验证(不排期)

| # | 问题 | 怎么验 | 影响 |
|---|---|---|---|
| V1 | 现有反射构造的 `UiAutomation` 能否收到 `AccessibilityEvent` | 写临时命令调 `executeAndWaitForEvent(filter=全部, 3s)`,看是否返回 event | 决定"事件确认"这条路能不能走;走不通就用 `waitForIdle` + dump 签名 |
| V2 | `uiDump()` 单次耗时 / JSON 大小 | 真机埋点 | 决定"动作后多 dump 一次"是否可接受 |
| V3 | 「试跑」误发的实际触发条件 | 真机点一次,看笔记是否公开 | 确认 P0-1 的严重度 |
| V4 | `keepalive` 等同步命令最长阻塞时长 | 真机计时 | 决定 agent 是否必须改成"命令级并发" |

> V1/V2 决定第 9.2 节第 3 项的**实现方式**(不是做不做)。没有 V1/V2 的结论,不要动引擎。

---

## 11. 附录

### 11.1 业界参考(仅作对照,不照搬)

| 参考 | 借鉴什么 |
|---|---|
| DeviceFarmer / STF | 设备会话、占用、断线重连 |
| AWS IoT Device Shadow | `desired` / `reported` / `version` / `delta` |
| Temporal | 状态机 + 事件历史(抄模型,不抄产品) |
| K8s CronJob | `concurrencyPolicy` / `startingDeadlineSeconds` |
| W3C WebDriver / Appium | 每条命令同步返回 + 错误码分类 |
| Playwright / Espresso IdlingResource | "断言-重试"与"等界面稳定",替代固定 `sleep` |
| MCP 规范 | `annotations` / `outputSchema` / `progress` / `cancellation` |

### 11.2 证据索引

| 结论 | 位置 |
|---|---|
| 提交闸被绕过 | `server/router/clientcmds.go:238-249`、`flows/templates/小红书发布-完整.json` |
| 8 类动作零回执 | `server/flows/replay.go:159-190` |
| 超时不发取消 | `server/hub/query.go:36-49` |
| 派发无取消 | `server/dispatch/queue.go`、`:164-170` |
| C++ 断言 | `agent/images/match.cpp:20-21` |
| 仅 2 处 recover | `server/brain/manager.go:68,174` |
| 无健康检查 | 全仓 `healthz` 0 命中 |
| 双份 `Cmd` | `agent/core/core.go:22-65`、`server/proto/proto.go:56-109` |
| 双 dex | `agent/resources/utils.dex`(37,364B)vs `agent-sdk/sdk/internal/bridge/utils.dex`(35,476B) |
| `waitForIdle` 已存在 | `agent/utils/Utils.java:456,482` |
| UiAutomation 反射构造 | `agent/utils/Utils.java:412-431` |
