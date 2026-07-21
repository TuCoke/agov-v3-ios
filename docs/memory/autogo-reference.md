---
name: autogo-reference
description: 参考框架 AutoGo 的 GitHub 源码地址(仿它做设备端 agent)
metadata: 
  node_type: memory
  type: reference
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-20T07:33:10.712Z
---

设备端 agent 参考的 AutoGo(Go 写的安卓自动化框架)源码:
**https://github.com/Dasongzi1366/AutoGo**

用途:遇到能力实现拿不准(尤其**文字输入/IME、剪贴板、无障碍**这类),先看它怎么封装的。本地 `android-agent/AutoGo/` 是它的部分移植,但 `ime/ime.go` 等是空壳桩(未实现),真实现看这个上游仓库。相关:[[agent-framework]]、[[remote-clipboard-todo]]、[[architecture-scope]]。
