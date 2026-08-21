---
name: gelab-zero-reference
description: "阶跃星辰开源手机GUI Agent gelab-zero,和我们同赛道;MIT代码+开源4B模型,几处设计值得抄(COMPLETE带status/stop_reason枚举/INFO问答通道/summary滚动历史/yadb免装IME中文输入)"
metadata: 
  node_type: memory
  type: reference
  originSessionId: 53e474b6-b2dd-460f-8984-2225db44a644
  modified: 2026-08-19T00:54:11.847Z
---

2026-08-19 拉下来读了代码。GitHub `stepfun-ai/gelab-zero`(阶跃星辰 StepFun-GELab),README 自称"银河最强 GUI Agent"。和我们做的**是同一个东西**。已克隆分析过。

**授权:代码 MIT(可商用)**。模型 GELab-Zero-4B-preview 权重授权要另查模型卡(README 没写)。AndroidWorld 75.86% 成功率,4B 能本地跑(Ollama/vLLM),也有 StepFun 云 API。模型走 **OpenAI 兼容**接口(`/v1`+api_key),理论上填个 base_url 就能接进我们的 [[llm-model-management]] 试。

**架构和我们根本不同:纯 PC 端 + ADB,没有设备常驻 agent**。全程 PC 上跑 uiautomator2 + adb shell + yadb 驱动设备。所以它没有"免root激活/看护/热更新/离线自主"这些我们的护城河 —— 断了 PC 就停。感知是**纯截图**(0-1000千分制坐标),完全不用控件树。Python,~34 文件。server/client 分离:agent 逻辑在有状态 server(session 可续),client 只 capture→send→act。

**几处设计直接呼应我们的待办,值得抄**:
1. **COMPLETE 带 `status: SUCCESS|FAILURE`**(action_tools.py)—— 正是我给 brain 提的"finished≠success"结构化字段,这里有个训练过的模型真在输出它。
2. **`stop_reason` 枚举**(mcp_agent_loop.py):TASK_COMPLETED_SUCCESSFULLY/TASK_ABORTED_BY_AGENT/MAX_STEPS_REACHED/MANUAL_STOP_SCREEN_OFF/INFO_ACTION_NEEDS_REPLY/NOT_STARTED —— 和我给的 outcome 枚举设计几乎一样,印证方向对。见 [[brain-agent-loop]]。
3. **INFO 问答通道**:agent 能反问用户,4 种 reply_mode(auto_reply 用第二个模型扮演用户自动答/manual_reply人工/pass_to_client)。比我们的 Take_over 强(双向问答,不只是交还)。
4. **summary 滚动历史**:prompt 里每步让模型输出 `summary:` 重写历史总结,下一轮回灌 —— 和我们的 Note 进度记账解决同一问题([[open-autoglm-reference]]),但它是"重写总结"我们是"追加条目"。
5. **yadb 免装 IME 中文输入**:`com.ysbing.yadb`(github.com/ysbing/YADB)push 到 /data/local/tmp,`app_process -Djava.class.path=…yadb com.ysbing.yadb.Main -keyboard "中文"` 直接输入,**不装输入法、不切IME**。和我们 utils.dex 桥同款 app_process 技术,但中文输入这块比我们 ADBKeyBoard 方案简单(我们要装IME+按需切+切回,见 [[remote-clipboard-todo]])。同 exe 还有 -touch 注入。

**动作空间**:CLICK/TYPE/SLIDE/LONGPRESS/HOT_KEY(ENTER/BACK/HOME)/AWAKE(唤醒App)/WAIT/INFO/COMPLETE/ABORT/DOUBLE_CLICK。prompt 是中文,输出 `<THINK>…</THINK> explain:…\taction:…\tsummary:…` tab分隔(有多个parser变体,也有JSON变体)。

**结论**:不是威胁是免费参照系。护城河它没有。真正价值=①那个开源4B模型值得自托管接进来跑小红书对比 ②yadb免IME中文输入 ③COMPLETE/status + stop_reason 直接落我们 brain 的结果结构。克隆在某session的scratchpad,已删可重拉。

相关:[[brain-agent-loop]] [[open-autoglm-reference]] [[autoglm-phone-integration]] [[scale-bandwidth-ondevice-llm]] [[architecture-scope]]
