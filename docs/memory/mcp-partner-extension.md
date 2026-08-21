---
name: mcp-partner-extension
description: "第三方如何扩展我们的MCP而我们不开源:四层扩展模型(并置/Webhook注册/flow配置/SDK空壳);探讨定案未实现,后面要用"
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-18T00:35:09.640Z
---

**问题**:别人如何扩展我们的 MCP,同时我们不开放源代码?(2026-08-18 探讨,只讨论未实现,"后面要用")

**核心认知**:不开源和让别人扩展不矛盾——扩展发生在【边界】上,不在我们代码里。**MCP 天生就是这个边界:工具 schema(名字+参数)是公开合约,实现是黑盒。** 别人对着合约扩展,永远碰不到实现。

**四层做法(按扩展深度)**:
- **A. 并置 MCP(最原生,零接触我们代码)⭐** — 对接方跑他自己的 MCP server(装他的工具),宿主同时挂我们的+他的,一个对话两套工具都能用。我们只端一个二进制 MCP 端点(现 `/mcp` 就绪),他加他的。最省事、最标准。
- **B. Webhook 注册工具(把他的工具"扩进"我们这一个 MCP)** — 对接方登记 `{工具名+参数schema+回调URL}`,我们 MCP 门面把它列进 `tools/list`,调用时转发到他的 URL。工具"长在我们 MCP 里"但逻辑跑他服务器上,我们照样闭源。比 A 多写一个注册表+转发。适合"终端 agent 只连一个端点"。
- **C. 配置层(flow.json)** — 用我们的 MCP 工具当积木拼 flow(今天这套),纯数据不写代码。见 [[framework-business-separation]]:MCP 工具集=冻结 API 边界,业务只在其上不下沉。已通。
- **D. SDK 空壳(给写 Go 原生能力的深度开发者)** — 公开空壳 SDK(只接口/import 路径)+闭源真身(同 import 路径)+独占 go-mod-replace 重编。见 [[closed-sdk-stub-model]]。门槛高,给深度合作方。

**我们已站得很好**:MCP server + 工具集分组 `?tools=`(能给对接方一个冻结的 partner 子集)+ perm RBAC + 多租户 token(见 [[mcp-server-integration]]);flows(C 层)已通;SDK 空壳(D)已设计。

**建议**:A 打底 + B 补齐覆盖 99%。只想加自己工具→A(零改动);要统一进我们 MCP→B(加注册表+转发);深度 Go 才上 D。

**待拍板(实现前须定)**:①"别人"是谁——终端用户/对接方开发团队/写原生代码的深度合作方;②"扩展"是哪种——加他自己的工具(并置 A)还是塞进我们这一个 MCP 门面(注册转发 B)。
