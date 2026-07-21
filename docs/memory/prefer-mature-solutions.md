---
name: prefer-mature-solutions
description: "遇到有标准/成熟库的领域,先查现成方案再动手,别手搓轮子"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-20T06:02:00.673Z
---

用户明确要求:**做某个功能前,优先调研市面上成熟、经过迭代的方案/库,而不是自己从零手搓。** 起因是接 MCP 时我先手写了一版 stdlib 的 JSON-RPC 子集,用户纠正应直接用 mark3labs/mcp-go。

**Why:** 成熟方案经过多轮迭代,协议边角/兼容性/传输细节都磨过;自己新写的量一大就不完善,尤其是"标准互操作"类的东西(协议还在演进),手搓 = 反互操作。

**How to apply:**
- 属于**标准/生态**的层(协议、SDK、序列化、鉴权等)→ 先查成熟库,默认用库。
- 属于**自研护城河**的层(设备端 agent、跨 ROM 注入、闭源规避)→ 才自研。判据见 [[architecture-scope]]:只自研编排+控制台+LLM,其余能用现成就用现成。
- 动手前先给结论+依据(库名/版本/依赖体积/落点),让用户拍板,再写。
- 具体案例见 [[mcp-server-integration]]。
