---
name: code-naming-english
description: "代码标识符一律英文,不要中文命名(用户 2026-08-09 明确要求)"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-10T03:10:21.817Z
---

**用户要求:代码里的标识符一律用英文** —— 函数名、变量名、字段名、方法名都不要中文。

**Why:** 用户 2026-08-09 直接纠正过一次("不要中文 英文")。此前 `biz/xhs.go` 里是
`发小红书文字(d *Dev, 标题, 正文 string)` 这种中文命名,新代码不要再跟着写。

**How to apply:**
- 标识符英文:`PostNote(d *Dev, title, body string)`,不是 `发小红书文字`。
- **注释仍用中文**(项目一贯如此,解释"为什么"要讲透)。
- flow.json 这类给人看的数据字段暂不受影响(现有 `"动作"/"值"` 是中文 key),
  但新设计的结构优先英文 key,除非是直接展示给终端用户的配置。
- 遇到既有中文命名的代码,不主动大改;新增/重写时按英文来。
