# 脱机版(单机自动化)APK —— 方案与可行性

> 目标:一台手机装一个 APK,自己说话、自己看屏、自己点,**不需要我们的服务端**。
> 现有 `agent/`、`server/`、`AutoAgent/` 一律不动主干,只加新文件 + 新 Android 工程(本目录)。

## 0. 先把"脱机"的界线划清

| 层 | 能不能脱 | 说明 |
|---|---|---|
| 我们的云服务端(hub/MySQL/控制台/WebRTC) | ✅ 全脱 | 本方案的主要工作 |
| 电脑 / adb | ✅ 脱 | 复用 AutoAgent 已有的"免电脑激活"(通知 RemoteInput 配对 + 内置 libadb) |
| 公网(大模型 API) | ❌ 不脱 | AutoGLM / Qwen-VL 在云上,每步一张截图上行 |
| 端上模型(真·断网) | 🅿️ 另立项 | MAI-UI 2B/8B、gelab-zero 4B 可跑,但延迟/准度/机型是另一场仗 |

**所以本方案交付的是"无服务端版",不是"无网络版"。** 若要真断网,见 §8 P3。

## 1. 现状盘点:能直接搬过去的资产

| 资产 | 行数 | 脱机版里的角色 | 要改吗 |
|---|---|---|---|
| `agent/`(13 能力包 + cgo OpenCV/YOLO/PP-OCR + C 触控注入 + UiAutomation 桥) | — | 手:干活的还是它 | **零改**(只加一个 build-tag 文件) |
| `server/hub`(1653) | 1653 | 设备状态中枢 + 命令往返 | 零改(TenantResolver 不注入 = 单租户放行) |
| `server/mcp`(1754,79 工具) | 1754 | 工具面 | 零改(注入 allow-all 的 `Authorize`) |
| `server/brain`(3543,含 autoglm-phone 方言) | 3543 | 脑:多轮上下文 + 动作解析 + 自愈 | 零改 |
| `server/flows`(2752) | 2752 | 确定性回放(白送的能力,不烧 token) | 零改 |
| `AutoAgent/`(2687 行 Java:激活/部署/看护/悬浮窗) | 2687 | 壳的模板 | **不动它**,复制一份到本目录改 |

**AutoGLM 的 10 个动作 → MCP 工具的映射早就做完了**(`brain/dialect_openautoglm.go:284+`:launch/tap/type/swipe/back/home/wait/takeover/note/callapi),千分制坐标真机实测 2‰ 精度。

⚠️ 一个必须说清的事实:**AutoGLM 看不见 MCP 工具**。它是"思考 + JSON 动作同段文本"协议,不吃 function calling。
"MCP 结合 AutoGLM" 在我们的架构里成立,但形态是:模型吐文本动作 → `actproto` 解析 → 打到 MCP 工具 → hub → agent。
MCP 在这里是**内部执行面 + 对外生态接口**,不是喂给 AutoGLM 的东西。别指望换个模型就能"直接调 MCP"。

## 2. 架构

### 推荐:方案 A —— 单二进制(`-tags local`)

```
┌─────────────────────── 一台手机 ───────────────────────┐
│                                                         │
│  APK(com.gomaton.local,uid=app)                        │
│    · 激活(无线调试配对 / root)   ← 复用 Activator      │
│    · 任务输入框 + 悬浮窗(步骤流 / 暂停 / 停止)         │
│    · 模型设置(BaseURL / Key / 模型名)                  │
│         │  loopback HTTP + WS(127.0.0.1:9099,带随机 token)
│         ▼                                               │
│  agent.bin(shell 或 root 身份,单进程)                  │
│    ├─ localapi   ← 新写 ~150 行:开始/停止/暂停/事件流    │
│    ├─ brain      ← 原样:autoglm-phone 多轮上下文        │
│    │     └── HTTP → 127.0.0.1:9091/mcp?tools=agent      │
│    ├─ mcp(79 工具)← 原样                               │
│    ├─ hub         ← 原样                                │
│    │     └── WS  ← 127.0.0.1:9091/agent                 │
│    └─ agent 主循环 ← 原样(它自己连自己的环回)          │
│                                                         │
└──────────────── 只有模型调用出公网 ────────────────────┘
```

**为什么是单二进制**:
- agent 是 cgo 构建(NDK),**DNS 靠 cgo 解析器**。纯 Go 静态二进制在 Android 上 `/etc/resolv.conf` 不存在,域名解析会翻车 —— 合进 agent 就天然绕开这个坑。
- 一个进程 = 少一份 RSS。非 root 机被 LMK 杀 agent 是**已经踩过的事故**(见 `nonroot-agent-lmk-oom`),不该再多一个进程去挤内存。
- agent 主循环、命令分发、看护、自更新**一行都不用改**:它照样连 WS,只是对端在同一个进程里。

**代价**:`agent/go.mod` 要 `replace autogov1/server => ../server`。用 build tag 隔开,云端那份 agent 编出来不带任何 server 代码。

### 备选:方案 B —— 双进程(agent.bin + agovlocal.bin)

改动更小(server 侧加一个 `cmd/localserver`,agent 侧零改),但要解决 Android 上纯 Go 的 DNS、多一个看护对象、多一份内存。
**只在"A 的 replace 把模块关系搞脏了不能接受"时才选它。**

### 不要的东西(单机版一律砍掉,省体积省内存)

WebRTC/SFU、投屏、MySQL/store、鉴权与多租户、React 控制台、素材/派发/发卡、UDP 发现。

## 3. 新写清单

### Go 侧(约 600 行,全是新文件)

| 文件 | 行数估 | 干什么 |
|---|---|---|
| `agent/localmode/boot.go`(`//go:build local`) | ~200 | 装配:`hub.New()` → 挂 `/agent` `/mcp` → 注入 allow-all `Authorize`、`TenantFromCtx=""` → `brain.Manager` → 起 `127.0.0.1:9091` |
| `agent/localmode/api.go` | ~150 | 给 APK 的本地 API:`POST /task` `/task/stop` `/task/pause`、`GET /events`(SSE,吐 brain 的 `log(kind,msg)`)、`GET/POST /config` |
| `agent/localmode/store.go` | ~80 | 模型配置落地(App 私有目录 JSON),替掉 `brain.ResolveModel` 的 MySQL 那条 |
| `agent/main_local.go`(`//go:build local`) | ~30 | `-local` 时先起 localmode,再走原来的 `-server 127.0.0.1:9091/agent` |
| `agent/main_nolocal.go`(`//go:build !local`) | ~5 | 空实现,保证云端构建不变 |

**server 包一行不改** —— `Authorize` / `TenantFromCtx` / `ResolveModel` / `TenantResolver` 本来就是注入点。

### Android 侧(`locaAgent/`,从 AutoAgent 复制后改)

| 复用(几乎原样) | 新写 |
|---|---|
| `Activator` / `AdbConnectionManager` / `WirelessPairing`(免电脑激活) | 任务页:输入框 + 预设任务 + 开始 |
| `AgentDeployer` / `Assets` / `KernelVersion`(释放内核到槽) | 悬浮窗改造:步骤流(第N步 + 思考 + 动作)+ 暂停/停止(=截图里那个面板) |
| `AgentService` / `AgentLauncher` / `BootReceiver`(前台常驻 + 看护) | 设置页:模型 BaseURL / Key / 模型名 + 连通性自检 |
| `Shell` / `OverlayService` 骨架 | 本地 API 客户端(HttpURLConnection + SSE 长连) |

包名换 `com.gomaton.local`,和 AutoAgent 可**同机共存**(方便对比测试)。

## 4. 预算

**体积(arm64-only APK)**
- 全能力(带 OpenCV/YOLO/PP-OCR + 模型):素材 64MB 原始 → APK **约 35~40MB**
- 精简(纯大模型驱动,砍掉找图/YOLO/OCR):**约 15MB**,但需要给 agent 出一个无 cgo-vision 的 build tag 变体 —— 二期做

**内存**:agent 现状峰值 + hub/mcp/brain 约 +15~25MB RSS(截图 buffer 是大头)。前台服务 + 看护 + `FreeOSMemory` 已有。

**每步耗时/流量**:截图上行 100~300KB,模型 2~5s,执行 0.5~2s。**一次 15 步任务 ≈ 2~4MB 流量、1~2 分钟。**

## 5. 风险 / 坑(按严重度)

1. **激活是前提,且重启会掉**。免 root 靠无线调试授权,重启后要重激活(root 机无此问题)。单机版没有"电脑兜底"这条退路 —— 引导流程必须做得比 AutoAgent 更傻瓜。
2. **loopback 端口 = 同机任意 App 都能点你的手机**。必须:只绑 127.0.0.1 + 启动时生成随机 token,由 APK 用命令行/env 传给内核,API 全校验。
3. **LMK**(见 `nonroot-agent-lmk-oom`):重 App 前台 + 反复截图 → 静默被杀。单进程 + 前台服务 + 看护重启,并把"任务被中断"如实报给用户。
4. **Key 放哪**。内嵌我们的 key = 可被反编译提取(拆 Ailin 时我们就是这么拿到的)。默认让用户填自己的;要包模型就得走短期 token 中转,那条又需要服务端 —— 与"脱机"冲突,得先拍板。
5. **DNS**:方案 B 必踩;方案 A 规避。
6. **成功率**:纯 AI 从零跑 30 步跑不通(已实测,见 `flow-ai-authoring-B`)。**脱机版必须把 flows 回放一起带上**:固定链路走确定性脚本、AI 只在岔路兜底,否则单机版会显得比云版还笨。好消息是 flows 已经编进去了,只差 UI 入口。

## 6. 里程碑

- **P0(2~3 天)** Go 侧装配跑通:`agent.bin -local` 在手机上自问自答完成一个"打开设置并搜索 WLAN",全程无服务端。**用 adb 验证,先不做 APK。**
- **P1(2~3 天)** APK:复制壳 → 任务页 + 设置页 + 悬浮窗步骤流 + 暂停/停止,端到端跑通。
- **P2(2 天)** 打磨:开机自启、任务预设、flow 回放入口、失败自愈、流量/耗电实测。
- **P3(另立项)** 端上模型(真断网)、精简内核(15MB APK)、手机上的 MCP 对外暴露(给别的宿主用)。

**到能演示大约 1~1.5 周。**

## 7. 待拍板

1. **"脱机"到哪一档**:无服务端(推荐,1~1.5 周)/ 真断网端上模型(另立项)。
2. **单二进制(A,推荐)还是双进程(B)**。
3. **模型 key**:用户自填(推荐,零服务端)/ 我们内置(要中转服务,破坏"脱机")。
4. **要不要 flow 回放入口**(推荐要,决定成功率观感)。
5. **体积**:全能力 40MB / 精简 15MB(要给 agent 加无 vision 变体)。
6. **命名**:产品已定名 Gomaton,这个包叫 `com.gomaton.local`?目录名 `locaAgent` 是否改 `localAgent`。
