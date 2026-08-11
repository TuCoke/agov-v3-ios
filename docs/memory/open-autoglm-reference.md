---
name: open-autoglm-reference
description: "LLM/决策层一律参考智谱 Open-AutoGLM:文本 JSON 动作 + 规则解析,不用 function calling"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-11T09:56:26.657Z
---

**决策(用户 2026-08-08 定):agent 的"脑"层今后一律参考智谱官方 [Open-AutoGLM](https://github.com/zai-org/Open-AutoGLM) 的做法**,不再自己发明。设备/能力层的参考仍是 [[autogo-reference]],这条管的是 LLM 编排那一层。见 [[brain-agent-loop]]、[[prefer-mature-solutions]]。

**Why:** 我们用的就是智谱的模型(glm-4.6v),而**智谱自己做手机 agent 时绕开了自家模型的 function calling** —— 这不是巧合,是因为 FC 在这个场景不可靠。当天实测三条证据:
- `tool_choice:"required"` GLM **收下参数但不遵守**(不报 400,行为与 auto 完全一致);真生效需要厂商做约束解码,智谱没实现。
- 把模型自己的话回灌再问一遍("就照你刚说的做,现在调用工具")**同样叫不动**。
- 真机日志里反复出现:`content="我将点击第一个帖子…"`、`tool_calls` 空、`finish_reason` 不是 length —— 想对了、说对了,就是没调。

根因是**"说"和"做"在 FC 里互斥**:推理模型思考完顺着惯性继续说话,忘了切到 tool_call 的解码模式。Open-AutoGLM 让思考和动作在**同一段文本里连续输出**(先 thinking,再一段 JSON),没有模式可切,也就没有可掉的分支。

**How to apply:**
- 动作空间取**人类操作粒度**且要小 —— Open-AutoGLM 只有 10 个:`Launch/Tap/Type/Swipe/Back/Home/Long Press/Double Tap/Wait/Take_over`(注意它有"请求人工接管")。不要把 MCP 工具直接当动作空间。
- 输出格式:思考文本 + `{"action":"Tap","element":[x,y]}` 这类 JSON;取动作靠**容错的规则解析**(容忍 ```json 包裹、字段大小写、取最后一个 JSON 块),不靠 FC。
- **Tap 的形式按模型分岔(2026-08-11 更新,原先只有 SoM 一种)**:
  - 通用模型(glm-4.6v/qwen-vl)→ **SoM 编号**,由我们枚举查表,不受分辨率/滚动影响;
  - `autoglm-phone` → **官方千分制坐标 `element=[x,y]`**,并且用**官方 prompt 原文**、
    **官方多轮上下文**。它是拿手机界面专训的,喂 SoM 编号 = 让它做没训过的事。
    真机验证:坐标精度 2‰(它给 933,56;搜索按钮真值 935,58)。详见
    [[read-official-source-before-changes]]。
- **MCP 工具层不动**:解析出的动作映射到既有工具(`Tap`→`tap_element`、`Launch`→`launch_app`),对外 76 个工具照常暴露。变的只是 brain 内部怎么跟模型说话 —— 符合 [[framework-business-separation]] 的边界纪律。
- 工具/动作定义**必须精简**:实测 `?tools=agent` 11 个工具 794 token vs `full` 76 个 6910 token;工具越多注意力越稀释("lost in the middle"),FC 退化越明显。
