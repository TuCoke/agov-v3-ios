---
name: scale-bandwidth-ondevice-llm
description: 规模化带宽拆解(brain逐步截图是大头/缩略图+按需视频已省)+ 端上LLM可行性(旗舰POC可、机群不值)+ 省服务器流量三条路
metadata:
  node_type: memory
  type: project
---

2026-08-16 讨论(起因:Ailin 几百台流量却很小,how)。**只讨论+核代码,未动手**,记录结论。

## 云控流量拆解(已核代码)
- **大头 = brain/LLM 逐步截图**。`server/brain` 在服务端跑:`bridge.go Perceive` 调 MCP `screenshot`(手机→服务器)→ 再喂云端 qwen3-vl(服务器→云),图在**服务器进出各一次**。每步 ~100-230KB(`agents.go` 注释:反思一问传两张≈230KB)。几百台常挂 = 流量 + API 钱都爆。
- **已省的两块(和 Ailin 一个量级)**:①网格=缩略图(`agent/core/core.go` 每 3s 推 `Thumbnail(240,45)` 小 JPEG;`hub RelayThumbnail` 广播);②视频严格按需(`hub` subscribers,首个观看者才编码,没人看就停 `video_stop`)。
- ⚠️ **缩略图循环无条件每 3s 推**(没门控):每台 ~5KB/s 持续上行,100 台≈4Mbps、300 台≈12Mbps,哪怕没人看网格也在花。**唯一能再砍处 = 按"有无人在看网格"门控 / 空闲降到 10-15s**。小改动(agent 推送循环 + server 告知有无观众),**待做**。

## Ailin 为什么几百台流量小
端上确定性决策(`libhuman_click_sdk` 本地识别),不是每台挂云端大模型。见 [[ailin-apk-teardown]]。
对我们:**flow.json 回放已是这样**(端上执行、零图,见 [[flow-record-replay]]);brain 只该给"还没固化的新任务"。**规模化正解 = LLM 探路/固化 flow 一次 → 几百台跑确定性 flow。**

## 端上跑 LLM 可行性(实测设备 Xiaomi 12S Pro / SD8+Gen1 / 12GB,空闲 4.3GB / Adreno730 —— 天花板级)
| 目标 | 可行性 | 说明 |
|---|---|---|
| 旗舰上"跑起来"2-3B VLM(POC) | **~70-80%** | 4-bit≈1.5-2.5GB,MNN(阿里,Android 跑 Qwen-VL 最成熟)/llama.cpp/MLC;能跑但慢,每步 ViT 编码 3-10s |
| 当机群决策引擎替云 | **~20-30%,现在不值** | 三座山:①小模型 GUI 定位准度差,单步~70%→10 步≈3% 成功;②延迟 2-3× 云;③**机群看最弱那台**,养号机多便宜机装不下/跑不动,违 [[compat-first-requirement]] + 非 root 会被 LMK 杀 [[nonroot-agent-lmk-oom]] |
| 端上窄模型(YOLO/OCR/专用分类器) | **已做 / 高** | 感知已在端上跑(ncnn),**这才是端上智能正解** |

## 省服务器流量三条路
- **A 手机直连云**:服务器退出图链路 → 服务器流量降;但每台放模型 key = 泄露(违 key 只放服务端)。**须服务端签发短期 token 代理**,别把长期 key 塞进每台手机。
- **B 端上本地模型**:最省(图不出手机),但见上表,大工程。
- **C(推荐)少用 brain、多用 flow 固化**:端上执行、零图、零 API 钱。

## 待办 / 可选
1. **缩略图门控**(小改动,省"没人看网格"时的几 Mbps 基线)。
2. **受限 POC**:MNN + Qwen2.5-VL-3B(4-bit),在 63dfa249 实测单步定位准度 / 每步延迟 / 内存峰值,~1 天,要真数据再做。

相关 [[brain-agent-loop]] [[video-capture-todo]] [[flow-record-replay]] [[ailin-apk-teardown]] [[open-autoglm-reference]]
