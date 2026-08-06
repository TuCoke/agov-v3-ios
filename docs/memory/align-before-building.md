---
name: align-before-building
description: "用户偏好——动手前先探讨对齐架构;别用\"Claude手写\"抄近路绕过产品机制(真实用户没有Claude);边做边记设计"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 1184379b-bf61-452b-aff1-ee95bb762775
  modified: 2026-07-24T03:37:24.843Z
---

本项目用户(2026-07-24 多次强调)的工作方式偏好:

1. **动手前先探讨/对齐**:遇到"实现X",先给结论+方案让他拍板,别直接开写。他习惯分阶段讨论把设计想清楚("先探讨一下""先看看可行性")。
2. **别抄近路绕过产品机制**:实现产品能力时,要建**机制**(让内置 LLM/录制/可视编辑器 去产出),而不是**我(Claude)手写产物**。因为"真实用户不可能调用 Claude"——只有 Claude 手动才成立的方案不是产品。典型踩坑:手写 `biz/xhs.go` 小红书流程、给种子 flow.json、让人手改 JSON —— 都被他指出"不太对,应该 LLM 生成"。
3. **边做边把设计决策记进记忆**(常说"先记录这些")。

**Why:** 他在给**小白终端用户**做产品(手机自动化/群控 + 脚本模板)。区分两类活:**建框架/能力**=我该干的;**产品级 authoring(从一句话/操作生成 flow)**=必须由出货的 LLM+录制+可视编辑完成,我只建那套机制。

**How to apply:** 接到"实现X"先判断 X 属于"框架建设"还是"产品authoring";后者只建机制别手写产物。默认先短方案+确认再动大功能。关联 [[admin-console-plan]](三种authoring殊途同归flow.json)、[[framework-business-separation]]。
