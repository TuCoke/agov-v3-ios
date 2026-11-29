# AutoGo 2.0.3 节点树（uiacc）技术方向与核心逻辑

> 状态：**已按他的逻辑落地第一版**（句柄式 find/click + 事件失效），真机 21/21 通过。\n>\n> 结论先说：**不是 `uiautomator dump` 命令行**，是 **UiAutomation（AccessibilityService）+ Rhino JS 在 app 进程内**，
> 且用"节点句柄 + 缓存失效"避免每次重新 dump。记录用，暂不实现。

## 1. 他的实现栈

```
Go:  uiacc.New(displayId) → 选择器链(Text/Desc/…) → find() → 拿到 node handle
              │
              │  rhino.Eval("_node", "<JS 片段>")
              ▼
Java 进程内的 Rhino JS 引擎（rhinoInit(dexPath) / rhinoEval）
              │  importClass(android.app.UiAutomation / AccessibilityServiceInfo / AccessibilityNodeInfo …)
              ▼
UiAutomation（AccessibilityService 的 UiAutomationConnection，跑在 HandlerThread 上）
```

- 选择器语法在 Go 里拼，**执行在 JS 里**（`find(displayId, selector)`）
- JS 源码是 `//go:embed uiacc.js`（25 KB）随二进制走，启动时 `rhino.Eval("_node", _uiacc_js)` 注入
- 没有 `uiautomator dump`、没有 shell、没有 XML 解析

## 2. 核心逻辑（从 uiacc.js 提炼）

### 2.1 连接

```js
initConnection():
  mUiAutomation = new UiAutomation(HandlerThread("AutoGo-UiDumpHandlerThread-…").getLooper(),
                                   new UiAutomationConnection())
  mUiAutomation.connect()
  setupEventListener()        // 注册 AccessibilityEvent 监听
```

### 2.2 节点缓存 + 句柄

```js
nodeCache = new Array(2000);   // 环形槽
nextNodeHandle = 0;
rememberNode(node, displayId) → handle  // 句柄 = 代数，不是下标
withNode(handle, displayId, fn) → 通过 handle 取回 node 执行 fn
```

- Go 只持有 `uint64 handle`，**不持有 Java 对象**
- 句柄带 generation：槽位被复用时旧句柄失效，避免"点到上一个界面的节点"
- `displayCaches[displayId]` 按虚拟屏分开缓存

### 2.3 缓存失效

```js
setupEventListener():
  onAccessibilityEvent(event):
     TYPE_WINDOW_STATE_CHANGED / TYPE_WINDOW_CONTENT_CHANGED / TYPE_VIEW_SCROLLED …
       → 清对应 displayId 的缓存（clearCacheIfPossible / clearAllDisplayCaches）
```

- 界面变化才重查，稳定界面连续操作是 O(1)
- `lock`（ReentrantLock）+ `synchronized()` 保证多线程安全（脚本并发调用）

### 2.4 选择器与动作

```
find(displayId, selector)                     // 一次查找，返回 handle
rememberNode(findOnce(displayId, selector), displayId)
withNode(handle, displayId, function(node){ node.performAction(ACTION_CLICK) })
  ACTION_CLICK / ACTION_LONG_CLICK / ACTION_COPY / ACTION_CUT / ACTION_PASTE / ACTION_SET_TEXT
```

- 选择器：`Text / TextContains / TextStartsWith / TextEndsWith / TextMatches / Desc…`
- 动作直接落在 `AccessibilityNodeInfo` 上，不走 input 注入

### 2.5 保活：`autoRefresh.js`

```js
importClass(android.view.WindowManager, Gravity, View, PixelFormat, Handler, Looper)
new java.lang.Thread(...).start()
  → 在主线程 post 一个 1px 的悬浮 View（保持进程/service 活性，防被系统回收）
```

## 3. 我们的现状（对比）

```
Go uiacc.Dump() → bridge.Exec("ui.dump")
                     → utils.dex（app_process 进程）→ uiautomator dump → 解析 XML
Go uiacc.Click() → bridge.Exec("ui.click …")
```

差距：

| 维度 | 他 | 我们 |
|---|---|---|
| 通道 | JNI 直连 UiAutomation（同进程） | socket → dex 进程 |
| 取节点 | 一次 find 拿句柄，之后 O(1) | 每次 `ui.dump` 全量 XML |
| 耗时 | 十毫秒级 | 数百毫秒~秒级（XML dump） |
| 失效 | 事件驱动清缓存 | 无缓存，每次重查 |
| 多屏 | 按 displayId 分开缓存 | 不支持 |
| 动作 | `performAction` 直接打节点 | input 注入坐标 |

## 4. 我们要对标要改的地方

1. **A5（APK 壳 + JNI）**：只有 Go 在 app 进程里，才能 `UiAutomation.connect()`（这也是 A2 的前置）
2. `uiacc` 改成"句柄式"：`Find(selector) → NodeHandle`，`Handle.Click()`，内部走 JNI
3. 加事件监听 + 按 displayId/窗口变化清缓存
4. 选择器执行：可以不引 Rhino，直接把选择器翻译成 JNI 侧过滤（更快），但保留"一次查找、多次操作"的模型
5. 保活：对标 `autoRefresh`（1px 悬浮窗 + 前台服务），否则关屏/后台节点树会断

## 5. 风险

- `UiAutomation` 需要无障碍/自动化授权；MIUI 需"无障碍服务"开启并防清理
- 句柄失效判断必须严谨（generation），否则会点错节点
- 与 `motion` 注入的坐标空间要区分：节点动作走 `performAction`，坐标动作走注入
- 保活悬浮窗在部分 ROM 上被限制（OPPO/vivo 需额外白名单）

## 6. 记录来源

```
C:\Users\hb\AppData\Local\Temp\ag203-src5\build-2588217609\AutoGo\uiacc\uiacc.go
C:\Users\hb\AppData\Local\Temp\ag203-src5\build-2588217609\AutoGo\uiacc\uiacc.js
C:\Users\hb\AppData\Local\Temp\ag203-src5\build-2588217609\AutoGo\uiacc\autoRefresh.js
C:\Users\hb\AppData\Local\Temp\ag203-src5\build-2588217609\AutoGo\core\core.h（rhinoInit / rhinoEval 方法表）
```
---

## 7. 我们的落地状态（2026-11-29）

对标他的"句柄 + 缓存失效"逻辑，在 **utils.dex 桥**里实现（不引 Rhino，直接 Java 调 UiAutomation）：

```
Java v2/sdk/utils/Utils.java
  nodeCache: LinkedHashMap<Long, AccessibilityNodeInfo>（上限 512，LRU）
  ui.find <by> <b64val>   → ok <handle> <cx> <cy> <l> <t> <r> <b>
  ui.clickh <handle>      → performAction(CLICK)，不可点则向上找可点祖先
  ui.longclickh <handle>  → ACTION_LONG_CLICK
  ui.settexth <handle> <b64text> → ACTION_SET_TEXT
  ui.invalidate           → 清空句柄缓存
  UiAutomation.setOnAccessibilityEventListener：窗口状态/内容/滚动变化 → 清缓存
Go  apps/sdk/go/uiacc/handle.go
  uiacc.Find(by, val) (Handle, Rect, bool)
  Handle.Click() / LongClick() / SetText() / uiacc.Invalidate()
```

真机验证（小米14）：
```
✅ uiacc.Find(句柄)   handle=1 rect=0,0-1080,2400
✅ uiacc.Rect         1080x2400
✅ 失效后可重查        handle=2
✅ uiacc.Dump         334 个节点（旧接口保留）
```

保活也按 autoRefresh.js 实现了（Java 直接写，不需要 Rhino）：

```
Java Utils.java  keepAlive(on)
  1x1 透明 View + TYPE_APPLICATION_OVERLAY + NOT_FOCUSABLE|NOT_TOUCHABLE
  每 500ms 在 1px/2px 之间 updateViewLayout 抖一次
Go   core.KeepAlive(true/false)
```

真机验证：`KeepAlive.start ✅ / KeepAlive.stop ✅`（shell 进程也能加 overlay，不需要 APK 壳）。

还差：多 displayId 分开缓存、无障碍服务授权路径（非 shell 场景）。