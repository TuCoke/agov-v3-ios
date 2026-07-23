---
name: flow-record-replay
description: biz 录制器/回放器已实现——LLM(或人)规划一次→存flow.json→无LLM确定性免费回放;盲操作免OCR顺带躲OOM
metadata: 
  node_type: memory
  type: project
  originSessionId: 1184379b-bf61-452b-aff1-ee95bb762775
  modified: 2026-07-23T15:05:27.926Z
---

biz/ 已实现"录制→回放"运行时,兑现 [[framework-business-separation]] 里"给可复用确定性流程一个落脚点"的待办。核心 = **LLM(或人)规划一次 → 录成 flow.json → 之后无 LLM、确定性、零 token 回放**("LLM 当编译器,不当解释器")。2026-07-23 A14(63dfa249)真机跑通:开快手+随机滑5次,录成 9 步 flow.json 后确定性回放。

**结构(biz/,独立 module,只经 MCP,不污染框架):**
- `flow.go`:`动作` 类型(JSON tag 中文:动作/值/x/y/秒;字段名必须 ASCII 否则非导出不序列化)。`执行动作(a)` = **唯一执行器**,LLM/录制/回放三条路共用,行为一致。`开始录制/保存流程/回放`。
- `dev.go`:每个"人话方法"里 `d.记(动作{...})` 自录(`d.流程 != nil` 才记)。`随机下滑/随机上滑` 录的是**语义**,回放时**重新随机**(起止点/时长/停顿抖动)→ 每次手势不同、更像真人(防机器识别、养号)。
- `llm.go`:`智能执行(目标,步)` = 观察(OCR当眼睛,省token只发文字)→ DeepSeek 输出动作JSON → `执行动作`。开着录制跑 LLM = 直接得到 flow(这就是"编译一次")。DeepSeek key 只在 gitignored `biz/llm.env`(sk-…),严禁入代码/入库。

**为什么这么设计:** ①省token(跑通一次后免费回放);②盲操作(滑动/按键)不需要边跑边 OCR → 顺带躲开 [[nonroot-agent-lmk-oom]] 的内存击杀;③次数/顺序精确(LLM 数"5次"不可靠)。参见 [[brain-agent-loop]] [[llm-vision-integration]]。

**用法三行:** `设备.开始录制()` → 调若干人话方法 → `设备.保存流程("x.flow.json","目标")`;之后 `设备.回放("x.flow.json")` 永久复用。flow.json 人可读可手改。
