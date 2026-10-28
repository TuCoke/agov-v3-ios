---
name: agent-harness-design
description: "harness(脑层执行框架)现状盘点 + Run/Step 记录、token 记账、程序化 reward、checkpoint 四个设计方案;只探讨未实现,六个决策点待拍板"
metadata:
  node_type: memory
  type: project
---

2026-08-16 探讨,**一行代码没写**。用户:"先看设计方案和解决方案,先不写代码"。

## 市面上这层的共识分层:ETCLOVG

出自 [Agent Harness Engineering: A Survey](https://picrew.github.io/LLM-Harness/)(七层,前四层结构 / 后三层控制面):
**E** 执行环境 / **T** 工具协议 / **C** 上下文记忆 / **L** 生命周期编排 ‖ **O** 可观测 / **V** 验证评测 / **G** 治理安全。

配套 [CAR 框架](https://sciety.org/articles/activity/10.20944/preprints202603.1756.v2) 的核心论断值得记住:
**"报出来的 agent 提升,相当一部分是 harness 敏感的,不纯是模型带来的"** —— 所以他们要求发论文时附 HarnessCard(把 harness 配置一起报)。
这句话直接决定了我们的优先级:我们过去半年的每个 harness 改动(换 autoglm-phone、加 SoM、加 Note、砍反思 agent)**一次都没量过**。

## 逐层对照我们(2026-08-16 查证)

| 层 | 我们 |
|---|---|
| **T** 工具协议 | ✅ **领先**。MCP + 77 工具 + 租户守卫;brain 只挂 24 个(`?tools=agent`),36KB/16.5k token → 5.3k(−68%) |
| **G** 治理安全 | ✅ **领先**。RBAC/多租户/审计/卡密。综述里这层是"生产才有",研究项目基本空白 |
| **C** 上下文记忆 | 🟡 一半。History 记结果不记打算、Notes 记账、LastEffect;但窗口硬编码(historyWindow=8 / maxPhoneTurns=30),无模板缓存 |
| **L** 生命周期 | 🟡 形状有、全在内存 |
| **E** 执行环境 | ❌ 真机 = 生产环境,**不可回滚**(这是物理约束,不是没做) |
| **O** 可观测 | ❌ 见下 |
| **V** 验证评测 | ❌ **完全是 0** |

## 现状:四份半成品,互不相通(都查证过)

| 链路 | 记录 | 存哪 | 毛病 |
|---|---|---|---|
| **brain** | ❌ 无 | — | `grep db\.` 在 brain/ 里零命中;跑完只剩 error/nil,Notes 随内存消失 |
| **dispatch** 回放 | Item/Batch 状态机 | 内存 | `queue.go` 注释明写"不碰持久化" |
| **发布记录** Publication | ✅ | **JSON 文件** | 按 `素材×设备` **覆盖式**(发三次只留最后一次)、**无 tenant 字段** |
| **日志** | 300 条 | 全局内存环形(`hub/log.go`) | 一次 40 步任务 ≈ 200+ 行,**一次任务冲光**;而设备详情「会话」tab 就靠解析它生成 |

还有:`brain/model.go` **根本没解析 `usage`** —— OpenAI 兼容响应自带 token 数,我们直接扔了。

## 不做的代价(按严重度)

1. **改动全是盲的**。改一句 notesGuide 掉 20% 成功率,没有任何东西会告诉我们。对客户也答不出"成功率多少"。
2. **不知道烧谁的钱**。多租户+卡密,客户跑 100 台账单记我们头上,分不出租户/设备。
3. **发版即失忆**。重启后在跑的任务静默消失,设备停在半路(草稿页/相册页),没人知道停哪儿、停几台。
4. **失败只能整单重来,而真机重来有副作用** —— 第 30 步炸了重跑可能发出两条笔记。所以我们现在实际策略是"放弃"不是"重试"。
5. **brain 接不进派发流水线**,拿不到"10 条素材哪几条真发出去了"。

## 四个方案

### A. 统一 Run / Step(P0)
一个概念覆盖两条链路。**`state` 和 `verdict` 必须分开**:`state=done` 只是"循环正常结束(模型自称)",`verdict=pass` 才是"程序验过" —— 17% 那个算术要的是后者。

```
Run: id/tenant_id/device_id · kind(brain|flow) · goal 或 flow+params · source · batch_id/material_id
     state · started/ended · steps_done/total · result_json(Notes/完成条目/失败原因)
     model_id/prompt_tokens/completion_tokens/cost · verdict + verdict_by(program|model|human)
Step: run_id/idx/ts · action+args · result/error · screen_changed · latency_ms · tokens
```

### B. token 与成本(P0)
解析 usage → 累加到 Run → 按 tenant/day 聚合;`llm_models` 加输入/输出单价算钱。

### C. 程序化 reward(P1)
抄 [AndroidWorld](https://arxiv.org/pdf/2405.14573)(116 任务/20 App,程序化 reward + setup/success-check/teardown)的三段式,但**写在 flow.json 里不写 Go** —— 写成 Go 就又变成"只有会编程的人能加用例"(见 [[align-before-building]])。
断言复用现成 MCP:`current_app` / `ui_contains` / `element_exists` / `ocr_contains`。
**铁律:判定必须在设备上可查,不能采信模型自称完成。**

### D. checkpoint(P2)
State 已是纯数据,每步存快照。**必须先澄清:恢复 ≠ 重放。** 真机不可回滚,正确做法是"重新感知 + 灌回 History/Notes + 让模型判断我在哪" = **带记忆的重新开始**。写成重放会重复副作用。

### 顺带修好三件事
会话记录换数据源(修 300 条环形冲光)/ Publication 降级成 Run 的投影(补租户+留历史)/ dispatch 兑现持久化。

## 六个决策点(**都还没拍板**,下面是我给的默认答案)

| | 问题 | 建议 |
|---|---|---|
| A | step 落不落库(10 万行/天) | 落,**分级保留**:成功只留摘要,失败留全部;30 天 |
| B | 存不存截图 | 只存失败那步 ±1 张。全存太贵,不存没法复盘;这些图也是"AI 探路→固化"的原料 |
| C | Publication 怎么办 | 降级成 Run 的投影,不再是独立真相 |
| D | 要不要 token 配额 | **先只统计不设限** —— 阈值现在纯靠猜 |
| E | 评测的副作用 | 先只评可撤销/只读链路(搜索/浏览/点赞);发布类只做 setup+check,人工清理 |
| F | 评测跑真机还是模拟器 | **模拟器优先**(雷电 x86 整套已通),能快照回滚,正好绕开"真机不可回滚",顺带补上 E 层 |

## 分期

1. Run/Step 表 + 双写 + token 统计 → 看得见跑了多少/谁烧的钱/失败在第几步
2. 会话·发布记录换数据源 → 修三个现存 bug,**零新 UI**
3. check 断言 + 一条链路用例集(模拟器)→ **第一次能回答"成功率多少"**
4. checkpoint(带记忆重启)

1+2 不大,且**没有它们 3 无从谈起**。P3 级的优化(模板缓存 token↓60×、分层记忆)刻意排最后:**没有评测就做优化 = 赌博**,而那正是过去半年在做的事。

## 其它可抄的现成做法

- [GUI-Agent-Harness](https://github.com/Fzkuji/GUI-Agent-Harness):组件模板缓存,检测开销 ↓5×、**token ↓60×**。我们"35 步里 30 步在同一 App",收益更大
- Mobile-Agent-v3.5 的 **Notetaker** 角色 —— 我们的 Note 动作就是它的单模型版,方向已对
- [LangGraph](https://docs.langchain.com/oss/python/langgraph/overview) checkpointer:**只在 node 之间存,node 内部不存**
- OpenAI Agents SDK 的 `output_type`(带类型的最终产物)+ trace span(agent/tool/model/token)

## 改造路线探讨(同日,**结论存疑,别照着做**)

顺带查出来的硬事实 —— **执行链路有 7 条**:

| 链路 | 入口 | 控制台调吗 |
|---|---|---|
| brain / flow_run / **tasks** / **dispatch** | WS `brain`·`flow_run`·`task_create` / HTTP `/api/dispatch` | ✅ 四条都在用 |
| agent / agentv2 / task(automation.RunTask) | WS 同名 | ❌ webapp 零引用 |

⚠️ **但"控制台不调"≠"死代码"**:`agentv2` 是 `server/agentv2/` 一整个包 + `mock/av2/` 离线测试 + WS 路由挂着。我第一版说它"死了可以删",是只 grep 了 `webapp/src` 就下结论 —— 错的。

**`tasks` 和 `dispatch` 是同一件事的两份实现**(这条查证扎实):

| | tasks | dispatch |
|---|---|---|
| 模型 | Job → Task(设备×内容) | Batch → Item(设备×素材) |
| 状态词 | pending/running/ok/fail/paused | waiting/working/done/failed |
| 自动重试 / 人工接管 / 全局并发 | ✅ ✅ sem=5 | ❌ ❌ ❌ |
| 发布记录 | ❌ | OnDone → Publication |
| 持久化 | ❌ | ❌ |

**我给的改造顺序很可能是反的**(用户:"看着不太对"):我把第一步定成"删三块、合并两块",于是**风险全落在现在能跑的功能上,而收益(评测/记账)要等到第 3、4 阶段才兑现**。更稳的顺序应该是先加地基(runs 记录只多写一笔、回滚就是置空),让数据长出来,再回头谈收敛。**未定论,下次接着聊。**

真实风险(这几条无论怎么排序都成立):

1. **写库不能同步等** —— 35 步 × 100 台,决策循环里只能 chan send + 异步批量 flush;一次 DB 抖动卡死的是正在操作真机的任务
2. 表膨胀 → 分级保留(决策点 A)
3. 记录层改造期间**一个字都别改 prompt** —— 否则第一份基线数据没法归因
4. 不引入 LangGraph/Temporal(Python 生态 + 我们循环只有一层);不动 MCP 工具边界(冻结的 API 边界)

相关 [[brain-agent-loop]] [[open-autoglm-reference]] [[autoglm-phone-integration]] [[admin-console-plan]] [[material-dispatch-chat-design]] [[device-detail-chat]] [[flow-record-replay]] [[prefer-mature-solutions]]
