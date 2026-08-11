---
name: autoglm-phone-integration
description: autoglm-phone 接入现状(已通)+ 四项待办:控件树取舍/敏感操作确认/Note+Call_API接种草/时序配置化
metadata: 
  node_type: memory
  type: project
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-11T10:16:26.530Z
---

2026-08-11 接入智谱 `autoglm-phone`(手机 GUI 专训模型)。**已跑通,四项待办挂起**。

## 已完成
- `llm.env` 切 `LLM_MODEL=autoglm-phone`(同一个 BigModel endpoint,限时免费)
- 按模型名分岔协议 `usePhoneProtocol()`:phone 走千分制坐标 `element=[x,y]`,
  通用模型(glm-4.6v)仍走 SoM 编号 `element=14`。两套并存,解析器都认
- `brain/phoneprompt.go` 官方 prompt 原文;`brain/phoneturn.go` 官方多轮上下文
- max_tokens 2048(官方文档写明的上限);phone 模式不发元素清单
- 真机验证:坐标精度 **2‰**(模型给 933,56;搜索按钮真值 935,58)

## 修掉的两个真 bug
1. `tool 'tap' not found` —— `act` 工具组当初按"不让模型算坐标"设计,只有
   `tap_element`(点编号),没有坐标版 `tap`。已补 `tap`/`long_press`
2. **launch → tap → launch 无限震荡** —— 我们每步开一段全新对话,
   assistant 回答从不入列,模型看不见自己上一步。已改成官方的累积上下文

## 待办(用户 2026-08-11 说"先记录,后续再看")
1. **phone 模式弃用了控件树** —— `obs.Elems` 被完全丢弃(照官方:它只喂截图)。
   但控件树是我们有、官方没有的护城河。折中方案:平时不给(保持模型在训练分布内),
   坐标点击失败时拿控件树兜底,或用它把模型给的坐标**吸附**到最近的真实可点控件
2. **敏感操作确认** —— 官方有 `do(action="Tap", element=[x,y], message="重要操作")`,
   涉及财产/支付/隐私时触发 `confirmation_callback`(默认命令行 Y/N)。我们**完全没有**,
   模型点"立即支付"就直接点了。**待拍板**:无人值守时是「一律拒绝」/「推控制台等人工
   +超时拒绝」/「白名单放行」—— 这个选择决定实现形态
3. **Note + Call_API 接种草话术** —— 官方这两个动作是空占位
   (`Implementation depends on specific requirements`),用途是"记录页面内容 → 总结/评论"。
   正好补上种草现在只能用**固定话术**(素材正文)的短板:看完笔记 → 生成针对性评论
4. **时序配置化** —— 官方 `config/timing.py` 每个延迟都能用 `PHONE_AGENT_*_DELAY`
   环境变量覆盖,我们硬编码 1.5s/2.5s。对应低配机卡顿问题

## 关键界线(已写进 phoneprompt.go 注释,别再犯)
官方 prompt 里两类内容要区别对待:
- **模型接口**(输出格式、动作签名、坐标系、18 条规则)→ 一字不改,训练时定死的
- **描述设备端怎么实现的话** → 必须按我们的实际改,照抄=给模型喂假信息

实例:官方 Type 说"查看屏幕底部是否显示 'ADB Keyboard {ON}'" —— 那是官方的实现
(装 APK + ime set + 广播)。我们是 utils 桥,屏幕上永远没那行字,照抄会让模型
按规则 14 去找、找不到就判定输入失败、重试绕路。已改写。

反向的一例:官方"输入前自动清除原有文本"这句**没改 prompt,改了实现** ——
中文走 `ACTION_PASTE` 原本是【追加】,已在 `input_text` 里补"粘贴前先清空"
(给 `ui.input` 传空串走 `ACTION_SET_TEXT`;桥的 `split(" ", -1)` 保留尾部空串所以解得出)。
顺带堵了真 bug:搜索框残留上个关键词、正文框残留草稿都会被悄悄拼成"旧+新"。

相关:[[read-official-source-before-changes]] [[open-autoglm-reference]] [[xhs-seeding-probe]]
