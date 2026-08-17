---
name: flow-ai-selfheal
description: "回放引擎的AI自愈层——控件步失败→AI关弹窗/按语义找;已建成真机验证(P0),P1验真/P2人工+写回未做"
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-17T10:54:49.763Z
---

固定回放太脆(App改版/随机插屏弹窗/false-success 会整条崩),用户拍板走**成熟范式:flow 为主 + AI 兜底**(不是 AI 主驾)。参考 RPA(UiPath Unified Target 定位降级阶梯)+ Agent(ReAct/reflection),映射见 [[material-dispatch-chat-design]]。**2026-08-17 建成 P0 并真机验证通过**。

**逻辑**:每个控件步先跑确定性老办法(text/desc 找控件点);失败才叫 AI —— ①看屏幕有没有【与任务无关的】弹窗/插屏挡路(版本更新/活动/评分引导),有就点它的「稍后再说/取消/×」类按钮关掉→重试老办法(最多3轮,可能叠着好几个);②没弹窗就按语义把目标找出来点(应对改版挪位/改名)。都不行→保留原始失败交外层。**顺的时候一次模型都不调;可选步骤(s.Opt)不兜底**(草稿提示/权限框本来就可能缺席,别白花钱)。

**落点**:`flows/assist.go`(注入接口 `AIAssist.Recover(deviceID,goal)→"dismiss"|"tap"|""`;flows 不依赖模型,和 Gate 一个路子)、`flows/replay.go`(`withAIFallback` 包住「控件点」「控件点坐标」;控件步闭包做"找+点"整体,避免 AI 点过了又点一次)、`flows/flows.go`(Step 加 `Note`=备注,当 AI 目标描述用,备注里的消歧信息如"两个全部里的顶部下拉"正好喂模型)、`mcp/vision.go`(抽出 `visionAsk` 复用;加 `visionBlocker` 弹窗判断)、`mcp/flowassist.go`(`FlowAssist` 实现,截图→visionBlocker/visionLocate→下发 tap)、`main.go`(`flows.Assist = mcp.NewFlowAssist(h)`)。goal = 值+备注。

**验证**:造了 `ai兜底-演示` flow,最后一步故意用控件树没有的文字去点→老办法必失败→日志 `🛟 AI 兜底:按语义找到并点了「…『+』加号按钮」`→发布菜单弹出。真机 63dfa249 通。

**坑/注意**:①本地 server 连生产库时解不开生产模型密钥(token.key 不同),测试改用 llm.env 的 **qwen3-vl-plus**(autoglm-phone 是动作协议模型,不好好吐 {found,x,y} JSON,别用它做定位)。②弹窗守卫提示词只认「放弃类按钮」(稍后/取消/关闭/跳过/×),明确排除任务本身的对话框(相册选择/授权),免得误关。

**未做**:P1=关键点 AI 验真(抓 false-success,固定回放自己发现不了);P2=救不回转人工(Take_over)+ AI 学到的走法写回 flow(自愈→自我进化)。点网格图暂未接兜底(弹窗通常在更早的控件步就被拦下)。见 [[flow-record-replay]] [[ui-click-false-success]] [[open-autoglm-reference]]。
