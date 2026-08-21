---
name: mai-ui-reference
description: 阿里通义开源GUI Agent模型MAI-UI/Qwen-UI-Agent(同赛道);Apache2.0开权重2B/8B、Qwen3-VL底座、OpenAI兼容可自托管进我们模型管理;借鉴点=端云协同+批量动作
metadata: 
  node_type: memory
  type: reference
  originSessionId: 53e474b6-b2dd-460f-8984-2225db44a644
  modified: 2026-08-21T04:41:58.253Z
---

**MAI-UI / Qwen-UI-Agent** —— 阿里通义开源的 GUI Agent **基础模型**(https://github.com/Tongyi-MAI/MAI-UI)。和 [[gelab-zero-reference]] 同类:是"看截图→吐动作"的视觉大脑,**不替代我们的设备层**(投屏/注入/MCP/控制台/flow 仍是护城河),是我们 brain 那颗 LLM 的**候选替代品**。

**硬事实**:
- 开权重 Apache 2.0,已放 `MAI-UI-2B`/`MAI-UI-8B`(标9B参数),底座 **Qwen3-VL**;社区有 GGUF/MLX/4bit;32B/235B-A22B 提到未开。
- 跑法:vLLM/SGLang/transformers,起 **OpenAI 兼容 API** → 能直接进我们 [[llm-model-management]] 当模型端点,和 [[autoglm-phone-integration]] A/B。
- 混合 **GUI+CLI(Bash)动作空间**,**~40% 动作批量**(一次决策吐多个动作)。
- **端云协同**:按任务状态路由,端上 +33%、云调用 −40%。
- 跑分:MobileWorld 82.1 / MobileWorld-Real 92.2 / AndroidDaily 97.5 / OSWorld 79.5 / ScreenSpot-Pro 81.5。100+真机、150+App、万级并行在线RL。

**对我们的三个借鉴点**:
1. 换脑候选:OpenAI 兼容+小号+开源,低风险局部替换现用 qwen3-vl-plus/autoglm。
2. **端云协同 = 我们 [[scale-bandwidth-ondevice-llm]] "flow固化省流量"结论的产品化版**,路由策略值得对照。
3. **批量动作**:我们照 [[open-autoglm-reference]] 是一步一动作+每步截图(流量大头),它批量吐串→直接砍往返。

**冷水**:动作 schema 没在 README/模型卡给全(坐标像素还是0-1000归一化未写)。要接必先读技术报告(arXiv 2607.28227)或模型 chat_template,按 [[read-official-source-before-changes]] 别猜格式。2B 上端有想象空间但需自验。

**下一步(未做)**:自托管 8B→进模型管理→真机 flow A/B autoglm;动手前先扒技术报告拿确切动作空间。
