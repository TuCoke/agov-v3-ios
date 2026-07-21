---
name: brain-agent-loop
description: "server/brain 自然语言→qwen→MCP→真机的多agent循环,已端到端跑通"
metadata: 
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-20T08:04:32.991Z
---

**"脑"层已建成并端到端跑通**:命令行输入一句话 → qwen3-vl-plus 经 MCP 工具 → MI 9 真机执行。方案 B(规划/决策/反思三角色,仿 Mobile-Agent-v2)。见 [[mcp-server-integration]](手/工具层)、[[prefer-mature-solutions]]。

**位置**:`server/brain/`(config/model/bridge/state/agents/orchestrator)+ `server/cmd/brain/main.go`(CLI)。纯新增,与 automation/agentv2 并存。

**关键实现**:
- 模型层 `ModelClient` = OpenAI 兼容(阿里 MaaS compatible-mode);换模型只改 `llm.env`(LLM_API_KEY/BASE_URL/MODEL)。**qwen3-vl-plus 已确认支持 function calling**(返回归一化坐标)。
- MCP 桥用 `mark3labs/mcp-go` 的 **client**(NewStreamableHttpClient→Start→Initialize→ListTools→CallTool)连自己的 `:9091/mcp`。
- 工具分两桶:screenshot/ui_dump/list_devices=感知(编排器直接调);其余=动作(作 function 定义喂决策)。额外注入合成工具 `task_done` 让模型收尾。
- device_id 由编排器注入,模型不碰。多模态:截图作 image_url 喂决策+反思。
- 循环:感知(复用上步"动作后"截图)→规划→决策→执行→反思(correct推进/ineffective重试/erroneous按返回键回退)。护栏:MaxSteps=15、卡死检测。

**首跑结果(打开设置)**:5 步完成;前 2 步模型爱"看图点图标"失败→反思判无效→第3步自己改用 launch_app 成功→task_done。**自纠错生效,B 的价值验证**。

**待优化(prompt 提质,非 bug)**:①决策应优先 launch_app 直接开 App,少绕弯;②规划 Agent 进度更新不准(目标达成后仍说"下一步点图标"),要让它据截图真实更新【已完成】;③日志小瑕疵:reflect note 重复词、decide 的 tool_call 时 reason 空。

**运行**:服务 `:9091` 起着(带 /mcp);`cd server; go run ./cmd/brain -device <id> -env ..\llm.env`,stdin 输入任务。用本机 `C:\Program Files\Go\bin\go.exe`(go 不在 PATH);mcp-go 锁 v0.48.0(v0.49+ 需 go1.25.5>本机1.25.1)。

**已接进控制台(端到端验证过)**:控制台"🤖 AI 执行(MCP·多步)"区(多行大输入框 + 执行/暂停/停止 + 周期勾选)→ WS 发 `{type:"brain",deviceId,instruction,periodic}` → router `routes["brain"]`(clientcmds.go)→ `brain.Manager.Start` goroutine,brain 环回连 `:9091/mcp`;每步经 `hub.Logf` 打到"本机日志"。main.go 启动读 llm.env + 设 MCP_URL。与旧 agent/agentv2 并存未删。

**任务控制(已加,端到端验证过)**:`server/brain/manager.go` 的 `Manager`——一台设备同时只一个任务(占用则拒);`Start/Stop/Pause`。`RunControlled(ctx,task,opts,pausedFn)` 支持 ctx 取消(停止)+ 每步查暂停 + `RunOptions.Periodic`。routes:`brain_stop/brain_pause/brain_resume`;状态回 `brain_state`(running/paused),收尾回 `brain_result`(完成/失败/已停止)。前端 `web/index.html`:`aiPeriodic` 勾选 + `aiRun/aiPause/aiStop` + `setBrainUI` 状态联动。
- **卡死判定改造**:原来"连续同工具同坐标"误杀周期动作;改为**看反思**——`correct` 清零、`ineffective/erroneous` 累加,连续 3 步无进展才停;**周期模式(periodic)完全不因此中止**。已验证反复 swipe 全 correct 不被杀。
- 周期模式 MaxSteps=1000(靠手动停);`service.go` 已删(RunTask 由 Manager 取代)。
