---
name: llm-model-management
description: "模型配置从 llm.env 挪进数据库(多模型/按租户/对话里切/自检按钮);自检的图必须≥224px否则智谱回500伪装成\"网络错误\""
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-15T09:05:40.800Z
---

2026-08-15 实现完成并真机/真库验证。**模型配置从 `llm.env` 全局环境变量挪进 MySQL**。

## 为什么改

原来 `llm.env` → `os.Setenv` → 三处 `os.Getenv` 消费(`brain.ConfigFromEnv` / `agentv2/llm.go` / `mcp/vision.go`)。后果:只能一个模型、换模型必须重启(重启掐掉所有在跑任务)、所有租户共用一把 key。

## 结构

- `store/llmmodel.go` + migrate **v10** `llm_models` 表。`tenant_id=''` = 平台公共模型(所有租户可见只读),同 roles 表的约定。api_key 复用卡密的 AES-GCM(`secret.go`),**接口永不回传完整 key**,只回 `key_tail` 尾四位。
- **`ImportEnvModel`**:启动时若库里一条都没有,把 llm.env 导入成公共模型 —— 否则老部署升上来就变成"没有配置任何模型",而配置文件还在原地躺着。
- `brain.PickConfig(tenantID, modelID)` + 注入钩子 `brain.ResolveModel`(brain 不 import store,cmd/brain 没库也能编)。**`Manager.Start` 改成收 `cfg Config`**,不再自己 `ConfigFromEnv()`。
- `proto.ClientMsg.Model` 按次传;`router/clientcmds.go` 解析后传入,日志带模型名。
- 前端 `Models.tsx` 管理页 + `ChatComposer` 里的下拉(选择存 localStorage `autogov.model`,个人偏好不进服务端)。菜单加 `models`(perm.SettingsEdit),`/api/models` 读用 FlowRun、写用 SettingsEdit。

## 关键规矩(有测试锁,`brain/config_test.go`)

**点名的模型取不到必须报错,绝不悄悄回落**。回落的后果=界面显示 A、日志写 A、实际跑 B,排查零线索。没点名才允许回落 llm.env。

**`ListLLMModels` 的 IsDefault 改成"实际生效的那条"**(排序第一行),不是库里的 is_default 标记 —— 租户默认和公共默认是两个独立标记,直接透出去界面会同时出现两个「默认」。排序必须和 `ResolveLLMCred` 完全一致。

## 自检按钮(`brain/probe.go`)—— 踩到的坑

配错模型四种原因在业务日志里全长一样("AI 执行失败"),所以分阶段报:reach / auth / model / request / quota / server / protocol。

- ⚠️ **测试图必须 ≥224px**。最早用 8×8 纯红 PNG,智谱直接回 **500 且错误文案是"网络错误,请稍后重试"** —— 完全看不出是图的问题,于是把专门看手机截图的 autoglm-phone 判成"不能看图"。实测:同 key 同模型,8×8→500,224×224→200 且准确答"红色"。改用 224×224 **JPEG**(和真实截图同编码)。
- **模型名写错不一定是 404**:智谱回 **400 + `modelCode:不存在`**。只按状态码分会落进兜底桶。改成按响应内容含 `model`/`模型` 关键词判定。
- **视觉三档 yes/no/unknown**:5xx/429/超时算 unknown 不算 no,否则网络抖一下就把好模型标成废的。
- autoglm-phone 是**专训模型**,拿通用问题问它会自言自语几千字(反复说"使用[finish]标签")—— 连通性不受影响,但 Reply 必须截断(按 rune 不按 byte)。

## 未做/遗留

- `mcp/vision.go` 的 `ResolveVision` 钩子**拿不到租户**,只能用公共/首个模型。要按租户分得把身份从 MCP 会话传到工具实现里。
- `agentv2/llm.go` 仍读环境变量(旧路径,没动)。
- 一次 `/api/me` 返回空 model **未能复现**(6 次复测全正常),疑远程 MySQL 空闲连接失效;已在 `defaultModelName` 加日志,原来的静默 `return ""` 正好把它藏住了。

相关 [[brain-agent-loop]] [[autoglm-phone-integration]] [[open-autoglm-reference]] [[llm-vision-integration]]
