# 05-4. iOS Virtual Digitizer 触摸、隐藏预览投递、跨 App AX 与离屏取帧

本章拆解 `agoverlayd` 与 `uiacc_ax_ios.m` 中四条最核心的交互与数据管线。

---

## 1. Virtual Digitizer 虚拟触摸设备（`_AGVBootHID` + `_AGVEmitContacts`）

### 1.1 IOKit 虚拟设备注册属性（实测 `native-cfstrings.txt` L292-308）
`_AGVBootHID` 必须在主 RunLoop 运行（`digitizer must belong to the main run loop`），动态加载 `IOKit` 创建虚拟触控板/触摸屏服务，注册字典精确包含：
- `Product`: `"AutoGo SceneFloat digitizer"`
- `Transport`: `"Virtual"`
- `PrimaryUsagePage`: Digitizer (`0x0D`) / `PrimaryUsage`: Touch Screen (`0x04`)
- `DeviceUsagePairs`: `[{DeviceUsagePage, DeviceUsage}]`
- `DisplayIntegrated`: `true` / `Built-In`: `true`
- `MaxContacts`: `10`
- 实现 5 个 HID 服务回调：`_AGVHIDNotify`、`_AGVHIDCopyProperty`、`_AGVHIDSetProperty`、`_AGVHIDCopyEvent`、`_AGVHIDSetOutput`。

### 1.2 全局 10 指状态机与严格防卡死保护
- **全局上限**：所有虚拟屏共享 **10 个物理 HID 触点**（`scriptedTouchContactLimitScope = "all-displays"`，`all 10 physical HID contacts are in use`）；
- **串行与排斥规则**：
  - `fingerId` 范围 `0..9`，`action` 范围 `0=DOWN, 1=UP, 2=MOVE, 3=CANCEL`；
  - 同一指 `DOWN` 未确认完成前拒绝下一条触摸（`DOWN is still pending`），已按下再 `DOWN` 报错，未按下发 `MOVE`/`UP` 报错；
  - `DOWN`/`MOVE` 校验源像素坐标严格落在 `[0, width)` × `[0, height)`；`UP`/`CANCEL` 忽略外部传入坐标，始终使用宿主记录的最后触点坐标；
  - 手势进行期间锁定屏幕布局（`display layout changes / preview/launch changes are unavailable during a scripted gesture`）；
  - **熔断保护**：一旦 `UP` 或触点复位被 Virtual Digitizer 拒绝，直接熔断并禁用脚本输入直到 `agoverlayd` 重启（`virtual digitizer UP/reset failed; scripted input is disabled until overlay restart`），绝不留下幽灵按压触点污染整机！

---

## 2. 隐藏/最小化预览下的透明输入代理面板（`AGVInputPresentation`）★ 核心巧思

iOS 的 HID 事件最终要经过 BackBoard 命中屏幕上的图层（`CALayerHost`）才能路由到目标 App 进程。如果虚拟屏当前处于**隐藏或最小化**状态，直接向屏幕发 `IOHIDEvent` 会点到主屏或其他 App！

`agoverlayd` 的解决方案（`_AGVAttachInputPanel` + `_AGVMapTouch` + `_AGVPointHitsPresentation`）：
1. **寻找无遮挡区域**：扫描当前物理屏幕，避开 `floatball` 和已有可见 overlay 控件的触摸区（若找不到安全矩形则报错：`no on-screen input rectangle is clear of floatball/overlay touch regions`）；
2. **挂载全透明镜像视图**：在系统级 overlay 窗口的该安全区域临时挂载 `AGVContextMirrorView`（`AGVInputPresentation`），设置其 `CALayerHost.contextId` 镜像目标副屏的 `contextId`；
3. **视觉完全隐身但可命中**：使用 CoreAnimation 私有 **`CAFilter("colorMatrix")`** 设置全透明 **`inputColorMatrix`**（注意：不是 `alpha = 0` 或 `hidden = YES`，因为 `alpha < 0.01` 会被 BackBoard 忽略命中！用 `colorMatrix` 把 RGBA 乘以 0 既完全看不见，又保留完整 Hit-Test 命中能力！）；
4. **精确坐标映射与安全校验**：`_AGVMapTouch` 将源像素 `(x, y)` 映射到该透明面板的物理屏幕坐标，先执行 `_AGVPointHitsPresentation` 校验该点确实命中透明面板且未被遮挡，再调用 `_AGVEmitContacts` 发射 HID 事件；手势 `UP`/`CANCEL` 结束后调 `_AGVHideInputPanel` 立即撤除面板！

---

## 3. 虚拟屏文本输入（`input-text` + `_AGVRememberEditor`）

不依赖主屏系统键盘焦点，完全基于私有 `AXRuntime` / `AccessibilityUI`：
1. **自动记忆编辑器**：在虚拟屏执行触摸点击后，`_AGVRememberEditor` 通过 `_AGVAXApplication(pid)` 构造目标 App 的 `AXElement`，查询 `firstResponderForFocus` 并检查 `hasTextEntry`，记住当前可编辑控件与选区范围（`_AGVAXRange` / `selectedTextRange`）；
2. **输入与校验闭环**：收到 `input-text`（`<= 65536 B` UTF-8）后：
   - 校验目标 App 与编辑器仍有效（`_AGVAXEditorValid` / `_AGVTextSessionValid`）；
   - 若失焦则调 AX `press` 重新激活并恢复 `setSelectedTextRange:`；
   - 读取当前 `value` 快照，调用 AX `insertText:`；
   - **二次确认**：比较插入前后 `value` 或 `selectedTextRange` 确实发生变化才返回成功（否则明确报错 `target did not confirm a text/selection change; input was not retried`，避免重复输入双份文本！）。

---

## 4. 跨 App 控件树快照（`uiacc_ax_ios.m` + `uiacc_axcore.inc` + `uiacc_ax_snapshot.inc`）

- 一次批量拉取目标进程（主屏前台 PID 或虚拟屏 `VdisplayNodeTarget.PID`）的 AX 快照字典树，**仅在本地遍历快照字典**，不在遍历节点时反复发起跨进程 IPC（避免 iOS AX 卡顿/超时）；
- 将 `UIAccessibilityTraits` 34 个位标志解码为可读竖线分隔字符串（`Button|Selected|TextEntry|...`），校验坐标有限性（剔除 `> 1e7` 或空 rect 的异常框架节点），统一转换为与截图一致的像素坐标行格式供 Go `uiacc` 选择器过滤。

---

## 5. 虚拟屏双轨取帧管线

| 路径 | 触发方式 | 底层机制 | 适用场景 |
|---|---|---|---|
| **轨道 A：源 Context 直采（首选，极速）** | Go 调 `capture-target` 拿 `contextId` → 调 `STKit.virtualCaptureInto:...contextID:` | 进程内直接 `CARenderServer` 渲染 `contextId` 到 `IOSurface` 并转 straight-RGBA8888 | 日常高频找图、找色、OCR、YOLO（**无 Unix Socket 像素传输开销**） |
| **轨道 B：宿主快照兜底（`capture-now`）** | 客户端注册 `frames:true` + `unix-media/1` → 调 `capture-now` | `agoverlayd` 调 `FBScene.createSnapshot` → `UIImage`/`CGImage` → 转 straight-RGBA8888 → 经媒体 socket 发 40B `AGVF/1` 头 + 像素 | 源 Context 直采受限或 CLI 远程 `screenshot` 兜底参考 |
