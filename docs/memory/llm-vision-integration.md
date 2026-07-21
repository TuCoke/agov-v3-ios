---
name: llm-vision-integration
description: "LLM视觉决策已接通;模型选qwen3-vl-plus,locate-adapter适配,自然语言→截图→坐标→点击真机验证通过"
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-19T11:21:25.051Z
---

LLM 视觉"看屏→决策点击"链路已跑通并真机验证(2026-07-19,MI5X)。

架构:`locate-adapter/`(Flask :8010,OpenAI 兼容)收 `{instruction,image_b64,width,height}` → 调视觉模型 → 回归一化 `{found,x,y,label}`;server `LLMRecognizer`(automation.go)按 `AUTOGO_LLM_URL` 启用,`RunTask` 截图→Locate→归一化坐标 tap。坐标全程 0..1,分辨率无关。

**模型选 qwen3-vl-plus**:实测 GUI 定位对比,qwen3-vl-plus x 精确 y 差~11px 且格式规范;gui-plus 会把 y 返成像素且 x 偏;qwen-vl-max 略糙。已设为 adapter 默认 `LLM_MODEL`。

端点=用户私有阿里云百炼工作区 `https://ws-77nln2p1pjjpvdbz.cn-beijing.maas.aliyuncs.com/compatible-mode/v1`。**API key 是用户私有凭据,只放启动 env,绝不写入库/记忆/外发。**

验证:`mock/task -ins "打开应用商店" -rec llm` → 命中(0.384,0.682)→ 点击 → 开 com.xiaomi.market。与端上 OpenCV [[agent-framework]] findtap 互补:高频固定图标走 OpenCV,语义/没见过界面走 LLM。
