---
name: reply-in-chinese
description: "用户要求所有回复用中文,不要夹日文/英文"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 53e474b6-b2dd-460f-8984-2225db44a644
  modified: 2026-10-10T16:26:36.694Z
---

面向用户的所有回复一律用**简体中文**,包括解释、推理、结论、表格标题。不要夹日文或英文整句。

**Why:** 用户多次明确要求(「中文回答我」「都中文回答我」),此前我夹了日文导致被反复纠正。2026-10-11 部署排错时我又整段用英文回复,再次被纠正 —— 长对话、上下文压缩之后也要守住。

**How to apply:** 正文、思考给用户看的部分、清单标题都用中文;代码标识符仍用英文(见 [[code-naming-english]])、注释用中文;技术术语/URL/命令原样保留。面向用户说「卡密」要改「token」见 [[say-token-not-kami]]。
