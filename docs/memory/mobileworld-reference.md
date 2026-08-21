---
name: mobileworld-reference
description: 通义MobileWorld开源评测环境(Apache2.0):201跨app任务/Docker rooted AVD/snapshot复位/程序化验证/模拟用户;可当我们缺的V评测层;COMMON_APP_MAPPER~200真实中文app包名表可抄
metadata: 
  node_type: memory
  type: reference
  originSessionId: 53e474b6-b2dd-460f-8984-2225db44a644
  modified: 2026-08-21T05:22:37.304Z
---

**MobileWorld**(https://github.com/Tongyi-MAI/MobileWorld,通义,Apache2.0)—— MAI-UI 团队的**评测环境/基准**(不是产品)。201 任务/20 app,主打长程+跨app+人机协作+MCP。299 py(~200 是任务定义)。本地全量克隆分析过。

**五层架构**:runtime(controller.py=ADB截图/执行动作、client.py、mcp_server.py、app_helpers每后端app查库)/ core(runner.py评测循环、eval_server验证、user_task_runner人机)/ agents(registry.py 9个可插拔agent+base.py)/ tasks(BaseTask+201定义)/ models.py(JSONAction+Observation)。

**核心循环**(runner.py):`obs=env.initialize_task(载snapshot复位)→ while: agent.predict→env.execute_action→ 直到 finished/answer/max_step → env.get_task_score(程序化验证)`。joblib多容器并行+auto_retry+scan_finished_tasks断点续跑。

**三个对我们有用的设计**:
1. **注册表+9agent**(mai_ui/gelab/qwen3vl/ui_venus/gui_owl/seed/memgui/planner_executor/general_e2e):统一 `BaseAgent.predict(obs)→(str,JSONAction)`,坐标统一成**像素 JSONAction**,每agent自己把方言(MAI 0-999等)转过来。**坐实"per-model驱动+注册表=标准答案",印证我建议的 Dialect 注册表**([[mai-ui-reference]])。base.py 每模型API怪癖集中 if model + 内建 token usage 记账(补我们 harness 的 usage 洞)。
2. **可复现环境**:BaseTask(app_names/goal/snapshot_tag/is_successful程序化查库) + load_snapshot复位 + 自建后端(mattermost/mastodon/mall)。**=我们 V评测层完全没有的**([[agent-harness-design]] 说 V=0)。
3. **模拟用户做人机协作**:agent 发 ask_user → 另起LLM扮用户按relevant_information回答不许编。=我们想做的 INFO 双向问答的评测侧。

**两个白捡**:①拿它当评测台——把 brain 包成 BaseAgent(predict里转 JSONAction 像素)丢进 registry,跑201任务拿程序化分,A/B 我们vs MAI-UI vs gelab。②**COMMON_APP_MAPPER(models.py)~200真实中文app 包名↔名字大表**(微信/抖音/小红书/美团/高德/淘宝/拼多多/B站…),[[open-app-direct]] 的 apps.go 可直接对照扩充。

**架构同构**:它 agent(registry)→JSONAction→env HTTP→controller(ADB)→AVD/真机+独立verifier;我们 brain→Action→MCP→agent→device。差别=它评测导向(snapshot/verifier/模拟用户/并行/续跑)、我们生产导向(多租户/投屏/保活/固化flow)。互补极强。

**本地克隆**:scratchpad/mwfull(sparse blobless,src+docs+scripts)。待精读:planner_executor.py(跨app显式规划)、controller.py(ADB设备层逐行对比)、memgui_agent.py(外置记忆)。
