---
name: mcp-server-integration
description: "server/mcp 用 mcp-go 把设备能力暴露为 MCP 工具,与旧编排并存;版本/落点/边界"
metadata:
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-20T07:21:28.803Z
---

> 历史记录：本文保留最初接入过程，旧目录、工具数量与待办不能作为当前接口契约。外部客户端请阅读 [v2 MCP 对接指南](../../contracts/mcp.md)（2026-11-09 核对）。

给 server 加了 **MCP 服务**,让任意 MCP 宿主(Claude Desktop/Cline/自研 client)+ 任意模型驱动设备。**纯增量,与 router 的 task/agent/agentv2 并存,未删任何东西**(用户强调别大改)。见 [[prefer-mature-solutions]](该用成熟库而非手搓)、[[backend-layering]]、[[llm-vision-integration]]。

**库**:`github.com/mark3labs/mcp-go` **v0.48.0**。为什么锁 0.48.0:v0.49.0 起 go.mod 要 `go 1.25.5`,而本项目 server 是 `go 1.25.1`;**v0.48.0 只要 go 1.23**,不用动工具链。升级 mcp-go 需先把 server go 版本提到 1.25.5。

**落点/接线**:
- 新增 `server/mcp/mcp.go`(`Handler(h)` 建 MCPServer + StreamableHTTP,`WithStateLess(true)` 无状态,便于自研 client/curl)、`server/mcp/tools.go`(注册 10 工具)。
- 新增 `server/hub/access.go`:仅一个只读 `Devices() []proto.DeviceInfo`(工具枚举设备用)。
- `main.go` 一行:`http.Handle("/mcp", mcp.Handler(h))`,与 `/agent`、`/client` 同端口 `:9091`。

**10 个工具**(全是门面,只调 hub 已公开方法,不碰结果回流):list_devices/screenshot/ui_dump/tap/swipe/input_text/press_key/ui_tap/launch_app/open_url。坐标沿用归一化 0..1。screenshot 走 `mcp.NewToolResultImage`(JPEG base64)。launch_app 复用 `automation.ResolvePackage` 别名表。

**换模型**:模型在宿主侧,本包 model-agnostic,换模型=换宿主,server 不改。

**已加第 11 个工具 `tap_by_vision`**(server/mcp/vision.go + tools.go):视觉定位点击兜底——`hub.CaptureScreenshot` → qwen3-vl(自包含,读 `LLM_*` 环境变量,不耦合 brain)看图给归一化坐标 → `hub.SendCmd(tap)`。**服务端同步完成,不需设备回流 waiter**。带 `tap` 参数(false=只定位不点,测试用)。parseLocate 对 0..1000 量纲兜底归一化。已端到端验证。精准度阶梯:launch_app > ui_tap > **tap_by_vision(看图)** > tap(裸坐标);brain 决策 prompt 已排入兜底位,靠 tools/list 自动可用。准度取决于描述具体度,反思兜底。

**二期待做**:`find_and_tap`(OpenCV模板找图)/`detect_objects`(YOLO)要同步结果,需给 `hub/forward.go` 的 ForwardFindtap/ForwardYolo 加 waiter(仿 shot/uiWaiter,consume-if-waiting 否则广播)——会动结果回流,本期未做。tap_by_vision 走视觉不需要这个,已优先做了。

**已验证**:`go build ./...` OK、`go vet ./mcp/... ./hub/... .` OK、启动后 `/mcp` 的 initialize + tools/list 冒烟通过(返回全部 10 工具)。注:`go vet` 对既有 `agentv2/agent.go` 有两条 non-constant format string 警告,与本次无关。

⚠️ **加新 MCP 工具必须同时在 `perm/actions.go` 的 `perm.Tool` 登记权限点(view/control/edit/admin),否则整服务崩溃循环**。`mcp/tools.go` 的 `add` 里有自检:未登记的工具 `log.Fatalf`(=os.Exit,整进程退出)。而它是在【按会话构建工具集时】跑的(autoglm-phone 那种自定义工具集是运行时构建),不是只在启动时——所以漏登记不会"部署时起不来",而是**运行时一调那个工具就把进程干掉、systemd 重启、每几分钟 502 一次的崩溃循环**(2026-08-17 血泪:加了 ime_on/ime_off 没登记,brain 一跑就崩,查了很久)。`recover` 救不了(Fatalf 不是 panic)。排查提示:`journalctl -u autogo-server`(服务名没 v!二进制才叫 autogov-server)看到 "没有在 perm.Tool 里登记" 即是。改进待办:让启动自检覆盖全部工具,漏了在部署那刻就失败,而非运行时。

⚠️ **第二坑(同类,另一处):brain/编排器要调的新工具,必须加进 brain 用的工具集**(`mcp/toolsets.go` 的 `act` 组;brain 走 `/mcp?tools=agent` = sense+act 两组,见 main.go 设的 `MCP_URL`)。漏了的话 brain 的 MCP 桥调它时 **tool not found**,而 orchestrator 把这个错吞成"按粘贴继续"之类的降级——**现象极具迷惑性:直接 curl 默认 `/mcp`(=full,全量)有这工具、能用,brain 走 `?tools=agent` 却"就是不走"**。未登记进任何组的工具默认落 `device` 组(allowTool 兜底),而 `agent` 预设不含 device,所以它对 brain 隐形。2026-08-17 血泪:`ime_on`/`ime_off` 登记了 perm.Tool、崩溃也修了,但没进 `act` 组,brain 调不到 → 评论框一直退回粘贴、走不了 commitText,查了很久才发现是工具集过滤。验证法:`curl /mcp?tools=agent` 发 `tools/list`,看新工具在不在里面。

## 加新 MCP 工具的 checklist(三处都踩过,缺一就"静默失效或崩")

1. **`perm/actions.go` 的 `perm.Tool` 登记档位**(view/control/edit/admin)—— 漏=`log.Fatalf` 崩溃循环。
2. **若 brain/编排器要调它:加进 `mcp/toolsets.go` 对应组,并确保落在 `agent` 预设(sense/act)里**—— 漏=brain `tool not found`、被吞成降级,"curl 能用、brain 不走"。
3. **设备端 agent 有对应命令处理器(`core.Register`)+ 真机验证**—— 漏=命令发到 agent 没人接、query 超时。
