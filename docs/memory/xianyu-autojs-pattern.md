---
name: xianyu-autojs-pattern
description: "闲鱼 AutoJS 发布脚本的业务层设计(已验证跑通),是我们 flow.json 该对标的结构"
metadata: 
  node_type: memory
  type: reference
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-10T02:08:01.906Z
---

**位置**:`E:\Code\vscode\yuyuApp\fish-assistant\project\test.js`(1638 行,AutoJS,闲鱼自动发帖,已实跑)。
它回答了我们纠结的"业务逻辑放哪" —— 见 [[framework-business-separation]]、[[flow-record-replay]]。

**主流程**:服务端下发 JSON → `httpGetJson` → 启动 App(`initApp` + `initAppFallback` 兜底)→
处理草稿弹窗 → 下载图片 → **加水印** → 把步骤数组里的图片占位替换为本地路径 →
**深链直达发布页** → `publish(步骤数组)` → 清理。

**核心结构 = 数据为主 + 代码钩子兜特例**(这是我们该抄的):
```js
{ query: { key: "text"|"desc"|"id", value: "…", data: "click"|"all", isRandom: true },
  mark: "价格设置" }        // mark 既是日志标签,也是挂特殊逻辑的钩子
```
`publish(arr)` 是纯解释器,统一负责重试、随机延时、定位降级;`arr` 才是业务。
特例(如"价格设置"控件树点不到)按 `mark` 分支改走图片匹配 `findImgClicSync`。

**四个值得抄的做法**:
- **深链绕导航**:`fleamarket://simple_post/?desc=…` 直达发布页,省掉五六步导航 = 少五六个失败点。
- **每步重试 6 次 + 定位降级**:控件选择器点不到就退图像识别。我们的 flow 回放一步失败整条挂。
- **拟人化渗透每一步**:`randomSleep(1050,1319)` 满篇都是,区间错开。
- **图片水印**:不是美化,是**反平台去重**(同图重复发会被识别)—— 属业务策略,我们完全没有。

**我们 flow.json 相比它缺的三样**(改造方向):
① 选择器类型化(text/desc/id/图片),现在只有笼统的"找字点";
② 每步重试 + 定位降级;③ `mark` 语义标签。
另外它没有的、我们有的:LLM 决策层 + 多设备编排 —— 别丢掉这个差异化。
