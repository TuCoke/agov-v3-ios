---
name: say-token-not-kami
description: "面向用户的文案/UI 一律叫 token,不要叫「卡密」;用户已强调多次"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-18T02:09:03.622Z
---

面向用户的文案、UI、落地页、注释里一律用 **token**,**不要写「卡密」**。用户已纠正多次(2026-08-18 明确"叫 token 不叫卡密 说几遍了")。

**Why**:对外统一术语,和 `Authorization: Bearer token` / MCP 接入口径一致;「卡密」是内部旧叫法,对外显得业余。

**How to apply**:写落地页/控制台 UI/文档/示例注释时用 token(如"你的 token""token 授权""token 制计费")。代码内部标识符/历史注释里的 kami/卡密暂不强制改(那是 [[code-naming-english]] 的范畴),但**新写的面向用户文本必须是 token**。注意:真实产品控制台侧栏当前仍显示"卡密"——若要产品内也统一成 token 需单独改(未做)。见 [[mcp-partner-extension]] 的 token 授权口径。
