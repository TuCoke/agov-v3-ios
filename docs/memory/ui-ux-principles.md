---
name: ui-ux-principles
description: 控制台/客户端 UI 准则:①参考市场成熟交互与展示、别乱写;②宗旨=减少人工操作(能自动就别让人点)
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-21T15:47:30.435Z
---

**用户定的 UI/UX 准则(2026-07-21),做控制台/客户端 UI 一律遵守:**

1. **参考市场成熟方案的交互与展示,不要乱写一通。** 用成熟组件库([[react-console]] 现用 Mantine)+ 主流布局/交互范式;不自创奇怪样式。
2. **核心宗旨:减少人工操作。** 能自动化/默认好的就别让用户手点;多设备优先批量/一键;流程尽量少步骤。

**Why**:这是给远程云控多设备用的工具,操作成本直接决定效率;乱写的 UI + 繁琐手动步骤会拖垮规模化使用([[compat-first-requirement]] 是"能力要跨环境",这条是"操作要省人力")。

**How to apply**:①新 UI 先想"这步能不能自动/默认掉";②沿用 Mantine 组件与成熟交互(列表/详情/批量选择/一键操作),别手搓样式;③默认值给到位、少弹窗少确认、支持批量;④移动端也遵循同一准则([[tauri-client]])。
