---
name: flow-record-replay
description: biz 录制器/回放器已实现——LLM(或人)规划一次→存flow.json→无LLM确定性免费回放;盲操作免OCR顺带躲OOM
metadata: 
  node_type: memory
  type: project
  originSessionId: 1184379b-bf61-452b-aff1-ee95bb762775
  modified: 2026-07-24T03:36:42.944Z
---

biz/ 已实现"录制→回放"运行时,兑现 [[framework-business-separation]] 里"给可复用确定性流程一个落脚点"的待办。核心 = **LLM(或人)规划一次 → 录成 flow.json → 之后无 LLM、确定性、零 token 回放**("LLM 当编译器,不当解释器")。2026-07-23 A14(63dfa249)真机跑通:开快手+随机滑5次,录成 9 步 flow.json 后确定性回放。

**结构(biz/,独立 module,只经 MCP,不污染框架):**
- `flow.go`:`动作` 类型(JSON tag 中文:动作/值/x/y/秒;字段名必须 ASCII 否则非导出不序列化)。`执行动作(a)` = **唯一执行器**,LLM/录制/回放三条路共用,行为一致。`开始录制/保存流程/回放`。
- `dev.go`:每个"人话方法"里 `d.记(动作{...})` 自录(`d.流程 != nil` 才记)。`随机下滑/随机上滑` 录的是**语义**,回放时**重新随机**(起止点/时长/停顿抖动)→ 每次手势不同、更像真人(防机器识别、养号)。
- `llm.go`:`智能执行(目标,步)` = 观察(OCR当眼睛,省token只发文字)→ DeepSeek 输出动作JSON → `执行动作`。开着录制跑 LLM = 直接得到 flow(这就是"编译一次")。DeepSeek key 只在 gitignored `biz/llm.env`(sk-…),严禁入代码/入库。

**为什么这么设计:** ①省token(跑通一次后免费回放);②盲操作(滑动/按键)不需要边跑边 OCR → 顺带躲开 [[nonroot-agent-lmk-oom]] 的内存击杀;③次数/顺序精确(LLM 数"5次"不可靠)。参见 [[brain-agent-loop]] [[llm-vision-integration]]。

**用法三行:** `设备.开始录制()` → 调若干人话方法 → `设备.保存流程("x.flow.json","目标")`;之后 `设备.回放("x.flow.json")` 永久复用。flow.json 人可读可手改。

**2026-07-24 关键发现(做小红书发文时):**
- ⚠️ **OCR 文字在 `label` 字段,不是 `text`**(服务端 OCR 复用 YOLO 框格式 `{label,score,cx,cy,...}`)。biz 的 `文字块` 原来解析 `text` → 一直取空 → `扫屏/关弹窗/LLM屏幕文字` 全瞎(**之前 DeepSeek "智能执行" 看似成功其实在盲猜常见流程**,不是真看屏)。已修 biz `文字块` 用 `json:"label"`。任何新的 OCR 消费方都要读 label。
- **中文输入**必须走 `输入中文()`=set_clipboard+ui_paste(见 [[remote-clipboard-todo]]);`input text` 打不了中文。
- **小红书纯文字帖**:点"+"→**"写文字/写想法"**,小红书把文字**自动渲染成卡片图**→满足"必须带图",不用真选图。全流程:开App→点+(0.5,0.955固定)→找字点"写文字"→聚焦→输入中文(变量正文)→下一步→下一步→取消(权限框,可选)→发布页→"发布笔记"。**混合 OCR找字(有文字的按钮)+ 固定坐标(图标步)**。种子模板见 `server/flows` 的 `小红书发文字`([[admin-console-plan]] Phase2)。
- **回放前置**:flow 开头必须 **亮屏(+锁屏则上滑解锁)+ 强停App 冷启**,否则在黑屏/锁屏/旧页面上跑必失败(设备闲置会息屏+锁屏;也会让控制台投屏黑=WebCodecs 等不到关键帧)。
