---
name: framework-business-separation
description: "框架(能力层)/业务(编排层)要分离防污染;MCP工具集=框架对外契约,业务只在其上;学AutoGo的分离纪律不抄它rhino"
metadata: 
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-23T15:06:08.885Z
---

**用户提的架构关切(2026-07-21):像 AutoGo 那样先做一个"框架"再在上面扩业务,别让业务写完把框架污染了。讨论结论——我们其实已经是"框架+业务"分层,不用再造框架,要做的是把边界显式化 + 给业务一个独立的家。**

**我们的分层(现状,见 [[agent-framework]] [[backend-layering]] [[architecture-scope]]):**
- **框架/能力层**:agent = `core`(会话/分发) + `commands`(命令名→能力桥) + 能力包(motion/images/capture/yolo/device…,纯净通用);server = `proto/hub/router/automation`。纪律:**加能力=加文件、不动核心**。
- **框架对外契约 = MCP 工具集**(+ agent 命令集)。这是冻结的 API 边界。
- **业务/大脑层**:LLM 编排 + MCP 工具组合(+ 未来 workflow/prompt 库)。业务待在**契约线之上**。

**和 AutoGo 的真正区别 = 业务层形态不同,不是"没框架"**:AutoGo 业务 = rhino **JS 脚本**;我们业务 = **LLM+MCP 编排**(护城河,[[brain-agent-loop]] [[mcp-server-integration]])。**故意不抄 rhino**;抄的是它"框架/业务分离"的纪律。

**防污染铁律**:①新**能力**→扩框架(能力包+命令+MCP工具,通用、无 app 专属逻辑);②新**业务**→只在 MCP 之上组合(prompt/workflow),框架一行不动。反例(=污染):把"点设置里账号那行"这种具体流程写进 agent/commands/core。**判断标准**:凡是"某 app 某步骤"的具体流程,都属业务、不许下沉到能力层。(例:刚修的 touch `input` 回退是**补框架能力**,不是污染。)

**待办**:①把边界写成约定文档(agent命令集+MCP工具集=冻结API)。②"可复用确定性流程"落脚点——**已交付**:不是 server/workflows,而是独立 module `biz/`(只经 MCP、不污染框架),内含遥控器(dev.go 中文人话方法)+ DeepSeek 编排(llm.go)+ **录制→回放**(flow.go,见 [[flow-record-replay]])。补 LLM 不确定性、完全在框架之上。
