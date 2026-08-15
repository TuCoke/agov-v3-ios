---
name: uitree-scale-plan
description: "无限下拉不会撑爆控件树(真机实测数据);真风险在WebView/waitForIdle/MCP裸吐全树;四条改动计划已排序,未动手"
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-13T12:57:00.697Z
---

2026-08-13 用户提出"无限下拉加载会不会把控件树读爆"。**已真机量过:不会。** 计划列好了,
按用户要求先不改代码。

## 实测(63dfa249 / A14 / 小红书 · `uiautomator dump` 兜底路)

| 场景 | 节点数 | XML 字节 |
|---|---|---|
| 小米桌面(基线) | 127 | 44 KB |
| 首页信息流连滑 **10 屏** | 126→117→123→108→108→105→104→123→114→117 | 38–46 KB |
| 笔记详情页评论区连滑 **8 次** | 72→150→160→155→162→147→144→144 | 26–59 KB |

滑到第 10 屏和第 1 屏一样大,**一路平的**;WebView 节点 0。

**机制**:`getRootInActiveWindow()` 拿的是【当前挂载的 view 层级】,不是"加载过的全部内容"。
RecyclerView 回收复用 → 树里永远只有"可见 + 少量预取"。数据在 App 内存里涨(adapter 的 list),
**控件树不涨**。这是安卓自带的护栏,不是我们做对了什么。

**顺带纠正一处误记**:流式是投屏 H264 和日志通道;**控件树是一次性单帧**
(`Utils.java uiDump()` 全树 DFS 拼一个 JSON 字符串,长度前缀分帧,上限 32MB),
**没有节点上限、没有深度上限、没有分片**。现在没出事全靠上面那个护栏。

## 真风险在别处(不是无限下拉)

1. **WebView 页面** —— 无障碍树摊平整个已加载 DOM,而 **DOM 不回收**,那里"无限加载"是真会线性涨。
   小红书这几页没有(实测 0),但 H5 商详/活动页/闲鱼大量是 WebView。**目前零数据**。
2. **`waitForIdle(400, 3000)`**(`Utils.java:340`)—— 无限下拉页最难 idle(一直拉数据/解码/动画),
   400ms 静默窗口等不到就白等满 3s。**这才是"卡"最可能的真实来源,和节点数无关。**
3. **MCP `ui_dump` 把整棵树原样吐给宿主**(`server/mcp/tools.go` 的 `NewToolResultText(string(nodes))`),
   无截断。45KB ≈ 1.2 万 token 一次,连调几次宿主上下文就满。**唯一裸着的消费端** ——
   brain 已截到 4000(`brain/agents.go`)、phone 协议不发清单、控制台压根不渲染树。
4. `observe` 的过滤在 **Go 侧**,整棵树仍完整走了一遍 binder+JSON+socket 才被扔掉。

## 计划(排好序,未动手)

- **第 0 步 量**(只读,30 分钟):生产路径(走桥,不是 `uiautomator dump`)取树耗时 p50/p95 ×
  三类页面(信息流/详情页/**一个 WebView 页**);`waitForIdle` (400,3000) vs (200,800) 各 20 次比方差。
  后面的阈值全靠它定。
- **① MCP `ui_dump` 加过滤+截断**(纯 server 侧、零设备风险、半小时,**先做这个**):
  默认去掉纯布局壳(无 text/desc/id 且不可交互,砍 60-70% 不丢定位信息)+ `max_chars` 默认 2 万
  超了明说 + `raw=true` 逃生口。
- **② 桥 walk 加保险丝 + 可见性剪枝**(半天):节点上限 3000 / 深度 40(纯保险丝)+
  `isVisibleToUser()` 剪离屏子树。
- **③ `waitForIdle` 参数化**,默认值按第 0 步数据定(和 ② 一起发)。
- **④ observe 下沉进桥** —— 看第 0 步数据再决定。**收益比一开始说的小**:桥里过滤照样要 walk 整棵树,
  binder 往返一次都省不掉,省的只是 JSON 构建+传输+解析(几十 ms)。

**不做流式控件树**:分片不减少任何总成本(binder 往返/JSON 构建/消费端 token 一样多),
只是把一大帧拆成小帧;真正的省法是"不传没人看的东西"。

## 动手时的四个坑(写在前面)

- **剪枝判据必须是「自身不可见 **且** bounds 与屏幕矩形无交集」** —— 只看父节点剪子树会出事:
  容器 bounds 常是 0×0 而子节点在屏内。屏幕矩形取 root 的 `getBoundsInScreen()`,
  别在 app_process 里反射 WindowManager 拿 DisplayMetrics。
- **回归底线 = 小红书发图文流程要原样跑通**:`PickGridItem` 认缩略图形状、`selectedCount` 认「下一步(3)」,
  剪掉相册网格节点就全废(见 [[ui-click-false-success]])。
- **utils.dex 是 `//go:embed` 进 agent 的,所以协议可以放心改**(版本永远同步);
  但**部署时 dex 和 bin 必须一起推** —— 只推一个 = 新 Go 解析老 dex 回执失败、静默回退到
  `uiautomator dump`,表现是"突然变慢"却查不出原因。
- **④ 的归一化必须留在 Go 侧**:现在用 `ctx.W/ctx.H`,桥里只有 root bounds,
  有状态栏/导航栏/多窗口时两者不一致 → 所有坐标整体偏移,最难查的那类 bug。

## 一个反直觉数据(别拿它当优化依据)

**整个小红书信息流里 `clickable="true"` 的节点只有 1 个。** 谁要是想用"只保留 clickable"来剪枝,
首页会只剩 1 个元素 —— `uiacc_cmds.go` 里"有文字也要"那段注释是对的,这次又验证一遍。

相关:[[agent-framework]] [[ui-click-false-success]] [[mcp-server-integration]] [[read-autogo-source-first]]
