---
name: flow-ai-authoring-b
description: "B方案(AI写flow:brain跑一遍→编译成语义flow→入DB→回放+自愈)已实现真机测;机制通但纯AI从零跑不通30步发布=引导难题,解法=种子已验证flow+AI维护"
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-17T14:40:46.684Z
---

**B 方案 = "AI 写 flow,人不维护 JSON"**。用户否掉了"人维护固定 flow"(改版就得改 JSON,烦),要 AI 从意图学出流程、自己维护。见 [[material-dispatch-chat-design]] [[flow-ai-selfheal]]。2026-08-17 **全部实现 + 真机测**。

**逻辑**:挂素材 + 意图 → `POST /api/dispatch{intent}` → `handleAIPublish`:①确定性下载素材图到 flowImage(不劳驾 AI)②`flows.FindByIntent(平台,意图)` 查库:命中已验证 flow → 展开+回放+自愈;未命中 → `brain.RunOnce` 让 AI 现场做(autoglm-phone,坐标协议)+ 边做边记轨迹 → `flows.Compile` 把轨迹编译成语义 flow(坐标点→NodeAt 反查控件→控件点坐标 by=desc/text;输入命中标题/正文→变量)→ **回放验证通过才** `flows.Save` 入库。

**改动落点**(9 处,只 1 个新文件,follow store 惯例):store/migrate.go(flows 表 v12)、**store/flow.go(新)**、flows/flows.go(Store 注入,磁盘→DB,Get/Save/List/Delete/FindByIntent)、flows/selector.go(NodeAt)、flows/replay.go(TraceStep+Compile)、brain/state.go(Trace)、brain/orchestrator.go(记轨迹+lastTrace 免改签名)、brain/manager.go(RunOnce)、main.go(flowStoreAdapter+handleAIPublish+aiDownloadImages)、webapp ChatPanel/MaterialPicker(挂素材→带 intent 走 AI,去掉选流程)。

**真机实测结论**:机制全通(下载✓ 查库路由✓ AI坐标驱动+记轨迹✓ 验证闸门:没跑成正确地没入库✓ 流程库进 MySQL /api/flows 读得到✓)。**但纯 AI 从零没跑通**:autoglm-phone 第10步卡住(连续无进展),且拐错路进了「写想法」纯文字帖而非「图文」。→ **引导难题:B 要"学一次"但纯 AI 连一次 30 步发布都难稳定完成**(正是当初做确定性 flow 的原因)。

**解法(已实施+真机验证通过 2026-08-17)**:别让 AI 从零发明,也别让它在岔路口猜。用户拍板的关键思路——**挑素材时先选发布类型(📷图文/📝文字/🎬视频),类型定死走哪条【已知走对】的流程**,AI 不再决定入口(之前正是它把"图文"点成了"写想法")。

落地(全用现成机制,没重造):
- 前端 `MaterialPicker` 加类型 SegmentedControl;`ChatPanel` 按 `TYPE_FLOW`(图文→`小红书图文`/文字→`小红书发文字`/视频→未就绪)把类型映射成流程,走**普通 `/api/dispatch{flow}`**(确定性回放,不走 intent/AI 现学)。
- 把已验证的图文流程(发笔记禁用=停发布页)POST 进 DB 当**种子**`小红书图文`。
- 回放卡住 → 早先做的**自愈层**兜(关弹窗/按语义找);正常回放一次模型都不调。
- **AI 现学(handleAIPublish/intent)退为兜底**,只给没种子的新类型/新平台用。
- **实测**:挑素材选「图文」+雪山→回放→走对路(从相册选择,非写想法)→到发布页(3图+标题正文),✅。

顺带修的 UI:🖼素材入口从底部发送键行挪到**输入框上方**(不抢发送键);**全部停止**从「识别」弹层拎回**常驻底部栏**(红⏹,AI 跑飞一眼够得着)。

**仍待**:视频类型的种子流程([[xhs-video-publish]] 已探明差异);"真发布"开关(现默认停发布页);种子的插槽/发笔记由 dispatch 现成展开,没问题。

**测试环境坑**:本地 server 连生产库解不开生产模型密钥(token.key 不同)→ 用 llm.env 的模型跑;**编译器要坐标必须用 autoglm-phone**(通用模型走 SoM 编号 tap_element 无坐标,NodeAt 反查不了);而自愈层 visionLocate 要 JSON 定位、autoglm-phone 不擅长 → 两条路想要不同模型,现共用 LLM_* 冲突,待解耦。设备学习时反复要把 srvdata 的素材 item 补回(materials 仍磁盘,没进 DB)。
