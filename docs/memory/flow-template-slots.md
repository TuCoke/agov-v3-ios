---
name: flow-template-slots
description: "流程该做成\"固定JSON模板+插槽\",UI交互生成动作片段插入指定位置;不要在Go代码里拼装步骤"
metadata: 
  node_type: memory
  type: project
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-10T14:45:24.781Z
---

用户 2026-08-10 提出的架构方向,纠正当前做法:

**固定的做成 JSON,动态的用交互 UI 生成后【插入到 JSON 的对应位置】。**
例如上传图片:在素材库编辑好素材 → 界面上生成对应的动作步骤 → 插入到模板 JSON 里预留的位置,从而做到动态生成。

**Why:** 现在 `server/flows/expand.go` 是用 Go 代码拼装步骤(`ExpandImages` 里 for 循环 append Step),等于把编排逻辑焊死在代码里 —— 换个平台、改个顺序都要改代码重编译,而且用户在界面上看不见也编不了。模板+插槽把"流程长什么样"交还给 JSON 和界面,代码只负责执行。这也接上了 [[workflow-authoring-todo]] 里"authoring 要由界面完成、不能靠人手写"那条。

**How to apply:** 流程 JSON 里留具名插槽(如 `{"插槽":"图片"}`),素材/内容在界面上编辑,前端按素材生成该插槽的动作片段(下载 N 张 + 切文件夹 + 勾选 N 次)并替换进去,后端只管按步执行。`ExpandImages` 那套代码拼装应逐步退成"生成插槽片段"的一个实现,而不是唯一路径。

现有可复用件:`server/data/flows/小红书发布-完整.json`(已跑通的骨架)、`点网格图`/`控件点坐标` 等原子动作、[[ui-click-false-success]] 记的定位坑。
