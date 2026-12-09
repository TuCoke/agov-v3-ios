# 05-1. iOS 三进程宿主架构 (`AutoGoRunner` + `agoverlayd` + `floatball`) 与 IPC 协议

本章基于对 `20261209-native-samples/archive-03/platforms/ios/shell/AutoGoRunner.app/` 中三个 Mach-O 二进制（未剥离符号）及 `STKit.h` 的静态分析，还原 AutoGo 2.0.9 iOS 运行时的完整三进程架构。

---

## 1. 三进程职责拆分全景

AutoGo 2.0.9 在 `AutoGoRunner.app/` 下部署了 3 个协同可执行文件，彻底解耦了**用户界面、特权守护与悬浮球**：

```text
┌─────────────────────────────────────────────────────────────────────────┐
│ 1. AutoGoRunner (439 KB, 主 App UIKit 进程)                              │
│  • 主界面 (AGCreateRootViewController) 与文件/配置管理                   │
│  • apkctl 控制服务端 (AGAppCtlStartServer, 127.0.0.1:8989)              │
│  • WebUI 容器 (AGAppCtlOpenScriptUI, 响应 com.autogo.webview.show/close) │
│  • 远程调试服务 (默认端口 8820: AGADBSpawnProcess / AGADBKillProcess /   │
│    AGADBSignDylib 动态签名推送上来的脚本或 libgoeval.dylib)              │
│  • 通过 STKit.spawnAsRootWithWatchdog 拉起并守护 agoverlayd 与 floatball │
└──────────────────────────┬──────────────────────────┬───────────────────┘
                           │                          │
      Unix Socket IPC      ▼                          ▼  Darwin Notify / IPC
┌────────────────────────────────────┐   ┌────────────────────────────────┐
│ 2. agoverlayd (447 KB, Root 守护)   │   │ 3. floatball (241 KB, 独立进程) │
│  • 监听 /tmp/autogo_overlay.sock    │   │  • 独立系统级悬浮球             │
│  • 宿主虚拟屏管理器 (AGVDisplayHost) │   │    (AGFloatballAppDelegate /   │
│  • 动态 BoardServices UI 初始化服务 │   │     AGFloatballSceneDelegate)  │
│    (AGVUIInitServer)                │   │  • 由 agoverlayd 通过          │
│  • FrontBoard 场景创建与 Presenter  │   │    SBSAccessibilityWindow-     │
│  • Virtual Digitizer (IOKit HID)    │   │    HostingController 托管呈现   │
│  • 透明输入代理面板 (AGVInputPanel)  │   │  • 节点助手与跨 App AX 遍历     │
│  • 跨 App 文本输入 (AX insertText:) │   │    (AGNodeaidHandle /          │
│  • 按需快照服务 (unix-media/1)      │   │     AXSweepNodesJSON)          │
│  • 托管 floatball 窗口到系统顶层     │   │  • 开关本地/远程调试与脚本启停   │
└────────────────────────────────────┘   └────────────────────────────────┘
                           ▲
                           │ 业务脚本进程 (独立 ELF / libgoeval.dylib)
                           │ 通过 libSTKit.a 直连 /tmp/autogo_overlay.sock
```

---

## 2. `/tmp/autogo_overlay.sock` 双通道 Unix IPC 协议

脚本进程（通过 `STKit`）与 `agoverlayd` 之间建立了**控制 + 媒体双连接**架构：

### 2.1 控制通道（单连接串行 JSON）
- **路径**：`/tmp/autogo_overlay.sock`（`AF_UNIX`, `SOCK_STREAM`）。
- **请求结构**：必须包含 `version: 1`、正整数 `id`（不允许并发重复 in-flight ID）、字符串 `op` 以及操作参数字段；客户端单次调用总超时 **20 秒**（含排队时间），**严禁在主线程调用**，失败不自动重试。
- **所有权绑定（Ownership）**：每个连接通过 `SO_PEERCRED` / `LOCAL_PEERPID` 绑定客户端 PID；一旦连接断开，`agoverlayd` 自动取消该连接所有进行中手势并**销毁该进程拥有的全部虚拟屏**（防止脚本崩溃残留孤儿场景）。
- **支持的全部 12 个操作 (`op`)**：

| `op` | 方向 / 用途 | 关键参数 / 返回字段 |
|---|---|---|
| `capabilities` | 查询宿主能力协商 | `ready`, `maxDisplays (8)`, `imageFrameProtocol ("AGVF/1")`, `imageFrameTransport ("unix-media/1")`, `scriptedTouchMode ("virtual-digitizer")`, `scriptedTouchMaxContacts`, `launchCompletion` |
| `create` | 创建逻辑虚拟屏 | `width`, `height` (`1..8192`, 总像素 `<= 33,554,432`), `frames: true`（可选）；返回 `displayId`, `_connectionEpoch`；单会话上限 **8 屏** |
| `list` | 列出当前连接拥有的虚拟屏 | 返回 `displays: [{displayId, topPackage}]` |
| `launch` | 在指定虚拟屏启动外部 App | `displayId`, `bundleId`；15 秒超时，完成后进入 `source-context-ready-preview-hidden` 状态 |
| `preview` | 控制副屏预览窗 | `displayId`, `command (1..5)`, `title (<=1024B)`, `a`（源像素百分比尺寸）, `b`（屏幕像素坐标 `-1000000..1000000`） |
| `destroy` | 销毁指定虚拟屏 | `displayId`；先取消输入手势，再释放 Presenter 与 Scene |
| `touch` | 虚拟屏脚本触摸 | `displayId`, `action (0=DOWN, 1=UP, 2=MOVE, 3=CANCEL)`, `fingerId (0..9)`, `x`, `y`（DOWN/MOVE 传源像素坐标；UP/CANCEL 使用宿主缓存坐标） |
| `input-text` | 虚拟屏向已点击的输入框填文本 | `displayId`, `text`（UTF-8 `<= 65536 B`） |
| `capture-target` | 获取直采目标元数据（**零跨进程像素拷贝**） | `displayId` → 返回 `contextId`, `sceneId`, `bundleId`, `pid`, `width`, `height`, `scale`, `generation`, `contextSource ("FBScene.presenter.presentationView.CALayerHost")`, `hostFrameSequence` |
| `capture-now` | 触发宿主按需快照（兜底路径） | `displayId` → 通过媒体通道发 1 帧，返回 `sequence`, `prepareMS`, `captureConvertMS`, `nativeReadyMS` |
| `media-token` | 申请一次性媒体通道令牌 | 返回 hex `mediaToken` |
| `media-attach` | 在第二条 `AF_UNIX` 连接上挂载媒体流 | `token`（宿主严格校验第二条连接的 Peer PID & UID 与控制连接一致） |

### 2.2 媒体通道（`unix-media/1` + `AGVF/1` 40 字节二进制头）
- **帧头**：固定 **40 字节 `AGVF/1`**，载荷为直通道 **`RGBA8888-straight`**（`stride == width * 4`）。
- **三种帧事件 `kind`**：
  - `kind = 0`：正常像素帧（`sequence` 按屏/连接严格单调递增）；
  - `kind = 1`：失效事件（断开连接时发送 `displayId = -1, sequence = connectionEpoch, kind = 1`）；
  - `kind = 2`：采集失败清空事件。
- **背压与不丢帧契约**：客户端 FIFO 队列上限为 **8 个事件或 128 MiB 像素**（外加 1 个执行中的回调），满时阻塞媒体读线程施加背压，绝不静默丢帧，也不阻塞控制通道与触摸事件。

---

## 3. 设备端动态签名与远程调试 (`AutoGoRunner` 8820 端口)

从 `AutoGoRunner` 与 `floatball` 符号表（`_AGADBSignDylib`、`_AGApplySigningMode`、`_AGProbeSigningMode`、`_AGSignFileUnlocked`、`_AGADBSpawnProcess`）可见：
- PC 端 `autogo` CLI 通过 `:8820` 推送编译好的脚本二进制或 `libgoeval.dylib` 后，**设备端宿主自带动态签名能力**（自动探测 TrollStore / 越狱签名模式并就地补签），随后由 `_AGADBSpawnProcess` 拉起执行。
- 对比我们 v3 当前仅靠 PC 端 `go-ios` 推送 ZIP 给单一 `AGScript.app` 进程，拆分出常驻 `agoverlayd` 与独立 `floatball` 是实现“主 App 退后台副屏不掉、悬浮球常驻控脚本、脚本崩了不带崩宿主”的根本前提。
