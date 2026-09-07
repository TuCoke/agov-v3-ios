---
name: diagrams-local-not-artifact
description: "用户偏好:流程图/示意图一律做成本地 HTML 文件,不要发布成 claude.ai artifact"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 739e04b7-727b-460b-b9a0-5ef38e713df4
  modified: 2026-09-01T08:13:26.826Z
---

**任何流程图 / 架构图 / 示意图,一律写成本地文件(HTML 存进项目里,浏览器直接打开),不要用 Artifact 发布到 claude.ai。**

**Why:** 用户明确表态(2026-09-01):做了个 artifact 流程图后要求删掉,并说"以后我们任何流程图都在本地来做"。他不想把图放到云端。

**How to apply:** 需要画图时,直接 Write 一个 `.html`(或按内容用 mermaid/SVG)到项目目录(如 `agent-esp32S3/docs/`),把本地路径给用户,别调 Artifact 工具。补充:Artifact 工具没有"删除已发布 artifact"的动作,只能用户在 claude.ai/code/artifacts 图库或终端 `/artifacts` 里自己删;artifact 默认私有。相关:[[reply-in-chinese]] [[act-dont-ask]]
