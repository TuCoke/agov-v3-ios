---
name: diagrams-local-not-artifact
description: "用户偏好:流程图/示意图/对比页一律做成本地 HTML 文件并保留+自动打开,不要发布成 claude.ai artifact"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 739e04b7-727b-460b-b9a0-5ef38e713df4
  modified: 2026-09-23T15:32:28.940Z
---

**任何流程图 / 架构图 / 示意图 / 对比页,一律写成本地文件(HTML 存进项目里),不要用 Artifact 发布到 claude.ai。**

**而且产出 HTML 之后要两件事:①文件保留下来**(别放临时目录、别用完就删)**②直接帮他打开**(Windows 下 `Start-Process <path>`),不要只把路径贴给他让他自己点。用户 2026-09-23 连说两遍("每次输出完 html 都帮我保留下来。同时打开")。

**Why:** 用户明确表态(2026-09-01):做了个 artifact 流程图后要求删掉,并说"以后我们任何流程图都在本地来做"。他不想把图放到云端。2026-09-23 补充保留+自动打开 —— 他要的是「打开就能看」,不是「给我个路径」。

**How to apply:** 需要画图/出对比表时,直接 Write 一个 `.html` 到项目目录(如 `agent-esp32S3/docs/`、`MeliBuilder.Imaging/`),然后 `Start-Process` 打开,再把路径告诉他。
⚠ HTML 若要读数据,用 `<script src="data.js">` + 全局变量的形式(`MeliBuilder.Imaging/viewer.html` 就是这么做的),**别用 `fetch('x.json')`** —— `file://` 下会被 CORS 拦,双击打不开。
补充:Artifact 工具没有"删除已发布 artifact"的动作,只能用户在 claude.ai/code/artifacts 图库或终端 `/artifacts` 里自己删;artifact 默认私有。相关:[[reply-in-chinese]] [[act-dont-ask]]
