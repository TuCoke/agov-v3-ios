---
name: goland-no-crawl-by-claude
description: go_luntan 里 Claude 不跑抓取(run/批量探测/调代理API)，抓取由用户在界面操作；但接新站前必须先少量只读请求看清站点结构再写代码
metadata:
  node_type: memory
  type: feedback
  originSessionId: 2d367a6c-c4e9-48e1-805e-dddf48fdf65b
  modified: 2026-09-26T15:04:56.664Z
---

go_luntan(E:\Code\goland\go_luntan)里，用户 2026-09-26 叫停了我对 bbs.dysbk.com / bbs.dyyjv.com 的探测请求(二分找总页数)，明确说"你不要抓取，我们来写好代码、UI 交互，我们自己来操作"。

**Why:** 抓取节奏、代理消耗(携趣代理按 IP 计费/限时 30 秒)和对目标站的请求量由用户自己掌控。
**How to apply:** 不要对真实目标站发请求(run/check/curl 探测都不要)；验证一律用 httptest 本地模拟 + 单元测试。需要实测时把命令/界面操作步骤写给用户。代理 API 也别替用户调用(会消耗额度)。相关：[[no-go-build-in-goland]] [[goland-no-redis-default]]

**但接新站之前必须先看清站点结构(2026-09-27 用户批评"你都没看具体的就写代码了")：** 我凭搜索摘要说 kkpans 是 Discourse、写了一整个 Discourse 引擎，实际是自研 JSON 接口 /api/resources/public。规矩：接新站前用 WebFetch 看首页/接口返回/详情页，少量只读请求确认程序类型、字段、分页、排序参数(不认识的 sort 值会回落默认，要对比结果确认)，再写配置/引擎；"不抓取"指不跑 run/批量请求，不是不看。
