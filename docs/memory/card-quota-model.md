---
name: card-quota-model
description: "卡密名额有三个数(租户配额/卡名额/实际设备数)容易混;发卡界面原来不显示总数与剩余,重新生成在满额时必失败"
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-13T12:02:31.667Z
---

2026-08-13 修的 bug + 这套账目的三个数(改任何"名额"相关代码前先分清)。

**三个数,别混:**

| 数 | 存哪 | 谁能改 | 含义 |
|---|---|---|---|
| 租户配额 | `tenants.max_devices` | **只有上级**(开客户时 / SetTenantQuota) | 卖给这个客户的总台数 = 真正的上限 |
| 卡名额 | `tokens.max_devices` | 客户自己(发卡时分给员工/项目) | 单张卡能装几台,加起来不许超配额 |
| 已装 | `COUNT(devices)` | 装机/移除设备 | 实际占了几台 |

「还能发几台」= 租户配额 − **已发名额**(`IssuedSlots`,活跃卡的 max_devices 之和),
**不是**「配额 − 已装设备数」—— 发了不装的卡照样占名额。

**服务端一直是拦得住的**(`AddTokenWithQuota` 发卡时拦 + `EnsureDevice` 装机时再拦一层),
所以从来没真的超发过。问题全在**界面看不见上限**:
- `/api/me` 原来只给"我进来用的那张卡"的名额,而**登录进来的人没带卡** →
  卡密页和顶栏账号标都是空的,用户不知道总共几台、还能发几台,只能填个数撞
  "超出配额"。已改成一律返回 `tenantMax`/`tenantUsed`/`issuedSlots`。
- 卡密页加了配额条(总名额/已发出/还能发)+ 发卡表单按剩余压 max 和默认值;
  客户页把"卖给他的总数"单列一列(原来只显示卡名额之和,客户吊销卡后显示 0,
  看着像额度没了)。

**三个真 bug(不只是显示):**
1. **「重新生成」在满额账号上永远失败**。前端原来"先发新卡、再吊销旧卡"两步,
   中间两张卡同时有效、名额翻倍超配额 → 报"超出配额"(配额 7 + 一张 7 台的卡就复现)。
   修法 = 服务端 `POST /api/tokens/regenerate` + `store.RegenerateToken`
   在**一个事务**里吊销+新发+把 `devices.token_hash` 挪到新卡(不挪的话新卡显示
   0/7 空着而配额已满)。顺序不能反:先吊销后失败 = 旧的废了新的没有。
2. **到期的卡永久占名额**。过期后 `status` 还是 `active`(没人改它),
   `IssuedSlots` 只按 status 统计 → 配额 7 的客户发过一张 7 台月卡,到期后
   再也发不出卡。已加 `expires_at` 过滤。
3. 超配额返 **500**,被当成"系统坏了"。已加 `store.ErrQuotaExceeded` → 409。

规则固化在 `server/store/token_test.go`(需 `AUTOGO_TEST_DSN` 指向 MySQL 测试库,
本机没有库所以只编译过、没跑过)。相关 [[admin-console-plan]]
