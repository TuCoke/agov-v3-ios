# MCP 对接指南

核对日期：2026-11-09。适用代码：`v2`，核对基线 `71fa208`。

本文只说明外部客户端接入 MCP，不涉及内置 JS 模板或工作流编写。官网入口为 `/mcp.html`。线上可用能力以该部署的 `tools/list` 为准，不能仅凭文档判断服务已经升级。

## 1. 连接和认证

| 项目 | 当前实现 |
| --- | --- |
| 地址 | `https://<服务域名>/mcp`，例如 `https://frpc.api-y.cn/mcp` |
| 传输 | MCP Streamable HTTP，JSON-RPC 2.0；不是 WebSocket 或旧版独立 `/sse` 端点 |
| 方法 | 请求和通知通过 POST 发送 |
| 认证 | `Authorization: Bearer <Token>` |
| 内容类型 | `Content-Type: application/json` |
| 接收类型 | `Accept: application/json, text/event-stream` |
| 工具范围 | URL 的 `?tools=` 选择工具集，不授予额外权限 |
| 传输会话 | 当前为无状态模式 `WithStateLess(true)`，不要求持有 `Mcp-Session-Id` |

Token 可使用平台签发的有效卡密，也接受有效的用户登录会话 ID。浏览器登录使用 `autogov_session` Cookie；`POST /api/login` 的 JSON 只返回 `ok`、`username`，**不返回 token 字段**。程序通过用户名密码登录时，应保留响应设置的 Cookie，而不是读取不存在的 JSON Token。

每个请求都需认证。身份决定租户、角色和设备分组，不能通过参数切换租户。Token 放环境变量，不写入源码或 URL；虽然服务端支持 `?token=`，外部 HTTP 对接应使用 Bearer 头。本地匿名仅限显式启用且来自环回地址的请求，不是公网免认证入口。

## 2. 初始化、发现和调用

下面使用 Bash/curl；Windows PowerShell 请使用 `curl.exe` 并按 PowerShell 语法传递 JSON，或使用第 5 节 Python 示例。调用方自行设置环境变量 `AGOV_TOKEN`。

```bash
MCP_URL='https://frpc.api-y.cn/mcp?tools=standard'

curl -sS "$MCP_URL" \
  -H "Authorization: Bearer $AGOV_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  --data-binary '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"my-client","version":"1.0.0"}}}'
```

读取返回的 `result.protocolVersion`，后续请求用协商值设置 `MCP-Protocol-Version`。下面假设返回 `2025-03-26`；服务端返回其他版本时不能照抄此值。JSON-RPC `id` 是响应关联标识，**不是幂等键，也不是设备会话 ID**。

```bash
# 通知不带 id；成功可能返回 202 和空响应体。
curl -sS "$MCP_URL" \
  -H "Authorization: Bearer $AGOV_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'MCP-Protocol-Version: 2025-03-26' \
  --data-binary '{"jsonrpc":"2.0","method":"notifications/initialized"}'

# 获取工具定义；有 nextCursor 时继续翻页。
curl -sS "$MCP_URL" \
  -H "Authorization: Bearer $AGOV_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'MCP-Protocol-Version: 2025-03-26' \
  --data-binary '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'

# 列出当前身份可访问的在线设备。
curl -sS "$MCP_URL" \
  -H "Authorization: Bearer $AGOV_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'MCP-Protocol-Version: 2025-03-26' \
  --data-binary '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_devices","arguments":{}}}'
```

同一次连接流程使用同一个工具集 URL。响应可能是普通 JSON，也可能是 SSE：解析 SSE 的 `data:` 消息，并匹配响应 `id`，不能直接取第一个事件。

## 3. 工具集

当前代码注册 **86 个 MCP 工具**，不代表线上已部署同版本。新增工具通常也需要设备实现对应命令。

| URL 参数 | 内容 |
| --- | --- |
| 不传 / `full` | 全量，包括通用能力入口 |
| `core` | list_devices、observe、tap_element、screenshot、input_text、press_key、swipe、current_app |
| `standard` | core + app |
| `agent` | sense + act；不是全量，也不包含 list_devices |
| `core,ui` | 核心 + 控件、缩放、多指、输入诊断 |
| `tools` | list_capabilities、invoke_tool、get_operation，不包含直接设备工具 |

也可组合 `core/app/vision/ui/device/sense/act/tools` 组，重复项合并。全部组名无效时，当前实现回退到全量，不报空集；权限校验仍然有效。

完整参数表见官网 `/mcp.html`；程序以实际 `tools/list.inputSchema` 为准。

| 工具 | 重要参数和语义 |
| --- | --- |
| list_devices | 无参数；文本里是设备数组 JSON，其中 id 才是设备 ID |
| screenshot | device_id；返回 image 内容块，读取 mimeType 和 Base64 data |
| observe / ui_dump | device_id；读取当前页面 |
| tap_element | device_id、i；页面变化后重新 observe，不能复用旧编号 |
| tap | device_id、x、y；坐标为 0..1 比例 |
| swipe | device_id、x、y、x2、y2；可选 dur（毫秒） |
| long_press | device_id、x、y；可选 ms（毫秒） |
| pinch | device_id、x、y、from、to；可选 ms；半径按屏宽归一化 |
| gesture | device_id、frames；见第 7 节 |
| input_info | device_id；查询输入通道和触点状态，属于 ui 组 |
| input_reset | device_id；可选 force；清触点不等于释放任务或解除隔离 |
| launch_app | device_id、name；应用名或包名 |
| current_app | device_id；文本 JSON 包含 package |
| input_text | device_id、text；先聚焦输入框，设备选择可用输入通道 |
| ime_on / ime_off | device_id；开启和恢复会话输入法，不等于独占整段外部自动化 |
| download_file | device_id、url、path；可选 scan、timeout_sec；用于二进制下载 |
| watch | device_id、templates；templates 是包含 JSON 对象数组的**字符串**；当前落在 device 组 |
| list_capabilities | 无参数；查询能力定义、目标要求和输入约束 |
| invoke_tool | capability、target_kind、target_id；可选 input、idempotency_key |
| get_operation | operation_id；查询通用能力操作的持久状态 |

直接设备工具使用单个 `device_id`，不是 `deviceIds` 数组。`list_devices/list_capabilities/invoke_tool/get_operation` 不使用顶层 `device_id`；通用能力的目标按定义填 `target_kind/target_id`。

## 4. 返回值的三层检查

1. HTTP 非成功状态先按传输或认证错误处理；反向代理可能返回 429、502 等，不能当作工具结果。
2. JSON-RPC 顶层 `error` 是方法或协议错误。
3. `result.isError=true` 是工具执行错误。成功结果的 `content` 可包含多项文本、图片等内容。

设备列表的结果示例：

```json
{"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"[{\"id\":\"你的设备ID\"}]"}]}}
```

要对文本再解析一次 JSON，得到设备数组，再读取每项 `id`。不能把整段文本当设备 ID。生产对接应明确指定设备，不默认选第一台。

截图返回 `{"type":"image","mimeType":"image/jpeg","data":"...Base64..."}`，解码 `data`，不要把文本说明当图片。

## 5. Python 最小外部 MCP 客户端

仅用标准库；默认只列设备，不点击、不输入、不自动重试副作用。明确传设备参数，不为通用工具自动附加 device_id。

```python
import itertools
import json
import os
import urllib.error
import urllib.request

URL = os.environ.get("AGOV_MCP_URL", "https://frpc.api-y.cn/mcp")
TOKEN = os.environ["AGOV_TOKEN"]
ids = itertools.count(1)
protocol = None


def rpc(method, params=None, *, notification=False, timeout=200):
    rid = None if notification else next(ids)
    body = {"jsonrpc": "2.0", "method": method}
    if not notification:
        body["id"] = rid
    if params is not None:
        body["params"] = params
    headers = {
        "Authorization": "Bearer " + TOKEN,
        "Content-Type": "application/json",
        "Accept": "application/json, text/event-stream",
    }
    if protocol:
        headers["MCP-Protocol-Version"] = protocol
    request = urllib.request.Request(
        URL, data=json.dumps(body).encode("utf-8"),
        headers=headers, method="POST",
    )
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            if notification:
                return None
            if response.headers.get_content_type() == "text/event-stream":
                data, message = [], None
                for raw_line in response:
                    line = raw_line.decode("utf-8").rstrip("\r\n")
                    if line.startswith("data:"):
                        value = line[5:]
                        data.append(value[1:] if value.startswith(" ") else value)
                    elif not line and data:
                        event = json.loads("\n".join(data))
                        data = []
                        if event.get("id") == rid:
                            message = event
                            break
                if message is None:
                    raise RuntimeError("未收到匹配的响应；写操作不可直接重发")
            else:
                message = json.load(response)
    except urllib.error.HTTPError as error:
        raise RuntimeError(f"MCP HTTP {error.code}，请检查认证或服务状态") from None
    if message.get("id") != rid:
        raise RuntimeError("MCP 响应 id 不匹配")
    if "error" in message:
        raise RuntimeError("MCP 协议错误：" + json.dumps(message["error"], ensure_ascii=False))
    return message["result"]


def tool(name, arguments=None, *, timeout=200):
    result = rpc("tools/call", {
        "name": name, "arguments": arguments or {},
    }, timeout=timeout)
    if result.get("isError"):
        detail = "\n".join(
            item.get("text", "") for item in result.get("content", [])
            if item.get("type") == "text"
        )
        raise RuntimeError(detail or "MCP 工具执行失败")
    return result


def text_json(result):
    parts = [item["text"] for item in result.get("content", [])
             if item.get("type") == "text"]
    if len(parts) != 1:
        raise RuntimeError("此调用预期返回一项 JSON 文本，请检查 content")
    return json.loads(parts[0])


init = rpc("initialize", {
    "protocolVersion": "2025-03-26", "capabilities": {},
    "clientInfo": {"name": "my-client", "version": "1.0.0"},
})
protocol = init["protocolVersion"]
if protocol != "2025-03-26":
    raise RuntimeError("未协商到预期版本，请使用支持服务端版本的客户端")
rpc("notifications/initialized", notification=True)

devices = text_json(tool("list_devices"))
for device in devices:
    print(device["id"])
```

截图示例，接在上述程序之后，设备 ID 由调用方明确设置：

```python
import base64
from pathlib import Path

device_id = os.environ["AGOV_DEVICE_ID"]
result = tool("screenshot", {"device_id": device_id})
image = next(item for item in result["content"] if item.get("type") == "image")
if image["mimeType"] != "image/jpeg":
    raise RuntimeError("图片格式变化，请按 mimeType 选择扩展名")
Path("screen.jpg").write_bytes(base64.b64decode(image["data"], validate=True))
```

这只是当前服务的同步最小示例，不包含完整重连和流式事件管理。正式客户端可使用支持 Streamable HTTP 的 MCP 客户端库。

## 6. 设备会话、并发和幂等

直接动作示例：

```json
{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"tap","arguments":{"device_id":"你的设备ID","x":0.5,"y":0.5}}}
```

同一设备的写入由服务端控制会话协调。直接 MCP 写工具当前等待控制权约 5 秒，忙时可能返回占用或准备失败；**多次原始 MCP 调用不会自动合并成一个排队任务，也不保证整段操作独占**。MCP 无状态传输与设备执行会话是两件事。

同一手机逐条等待动作完成，不并发抢屏。不同设备可分别提交，但没有跨设备事务或同时完成保证。

通用能力对接顺序：

1. 用 `list_capabilities` 获取当前身份可见的定义和目标要求。
2. 用 `invoke_tool`，按定义填写 capability、target_kind、target_id 和 input，不能猜名称或端点。
3. 保存返回 JSON 中的 `operation.id`，用 `get_operation(operation_id)` 查询。

例如，先在能力列表确认当前身份可调用 `device.tap`，再提交以下请求。这里是实际点击示例，不是只读查询：

```json
{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"invoke_tool","arguments":{"capability":"device.tap","target_kind":"device","target_id":"你的设备ID","input":{"x":0.5,"y":0.5},"idempotency_key":"业务任务ID:步骤01"}}}
```

解析该工具的 JSON 文本，保存其中 `operation.id`，而不是响应的 JSON-RPC `id=11`。查询请求：

```json
{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"name":"get_operation","arguments":{"operation_id":"上一步operation.id的值"}}}
```

`invoke_tool.idempotency_key` 最长 96 字符。同一业务重试复用原键与参数，改参数是新提交；它不是直接 tap/swipe 的通用参数，也不保证第三方端到端恰好执行一次。

通用操作状态为 `queued/running/succeeded/failed/unknown`。能力只返回“已入队”时，提交成功不代表后续业务完成。直接 tap 等工具不承诺返回可用于 get_operation 的操作 ID，不能把 JSON-RPC id 当 operation_id。

## 7. 多指轨迹和输入诊断

`gesture/input_info/input_reset` 属于 ui 组，使用 `/mcp?tools=core,ui` 或 full；standard、agent 不包含这三个工具。

```json
{
  "jsonrpc": "2.0", "id": 20, "method": "tools/call",
  "params": {
    "name": "gesture",
    "arguments": {
      "device_id": "你的设备ID",
      "frames": [
        {"atMs": 0, "contacts": [{"id": 0, "x": 0.45, "y": 0.5}, {"id": 1, "x": 0.55, "y": 0.5}]},
        {"atMs": 300, "contacts": [{"id": 0, "x": 0.3, "y": 0.5}, {"id": 1, "x": 0.7, "y": 0.5}]},
        {"atMs": 320, "contacts": []}
      ]
    }
  }
}
```

- 1～2048 帧，首帧从 0 毫秒开始且至少一个触点；时间不得倒退，最大 120000 毫秒。
- contacts 是该时刻**全部活动触点**，不是增量事件；空数组全部抬起，示例显式用末帧释放。
- 同帧最多 10 个不同触点，ID 为 0..9，实际数量受设备能力限制。
- x/y 和可选轴 pressure、touchMajor、touchMinor、widthMajor、widthMinor、orientation 都为 0..1 有限数；可选轴能否生效取决于驱动。
- gesture 当前 Schema 顶层只标 frames 必填，但处理器仍要求 device_id，调用必须传入。

input_info 查询输入通道、节点、协议及触点占用。C/Java 通道由设备选择，接口没有客户端强制通道参数；支持某通道不代表上一动作必然走该通道，实际路径结合设备执行日志核对。

input_reset(force=false) 释放本次输入；force=true 清设备全部触点，仅在确认现场后使用。**它不释放任务控制权、不核对业务结果、不解除未知结果隔离。**

## 8. 错误处理

| 现象 | 处理 |
| --- | --- |
| HTTP 401 | 检查认证头、Token 或登录会话 |
| 当前角色无权 / 设备不存在或无权访问 | 检查租户、角色、分组，不靠改设备 ID 绕过 |
| tool not found | 查同一 URL 的 tools/list、工具组和部署版本 |
| 设备不在线 / 连接归属失效 | 重新列设备并等待连接恢复 |
| 其他控制会话占用 | 确认占用者和运行状态，不反复强制解锁仍执行的任务 |
| 写入凭据准备失败 / 超时 | 尚未完成准备，结合会话、隔离和服务日志区分占用、租约、存储故障 |
| execution_unknown / 客户端超时或断线 | 命令可能执行，停止自动重发副作用，核对现场和执行记录 |
| 工具失败 / execution_failed | 查看具体原因和阶段，失败不代表之前动作回滚 |
| 动作成功但业务未完成 | 用页面、业务状态或外部结果另行核验 |

占用诊断可读取授权范围内的 `GET /api/control-sessions`，这是辅助 HTTP API，不是 MCP 工具。get_operation 仅适用于已有持久操作 ID 的调用；其他调用结合设备执行日志和现场核对。

找图/OCR 等可能带 tap=true，watch 也可点击，不能按名字判断只读。watch 的正确参数示例：

```python
templates = json.dumps([{"sha1": "", "b64": "模板图片的Base64"}])
result = tool("watch", {
    "device_id": device_id,
    "templates": templates,
    "tap": False,
    "every_ms": 300,
    "timeout_ms": 10000,
    "max_hits": 1,
}, timeout=30)
```

按工具等待时限设置客户端和代理超时；watch 最长等待 600000 毫秒。客户端超时不是设备停止的证据。本文不承诺固定耗时、服务端统一限流额度或自动重试安全性。

## 9. 维护依据

- 注册和参数：`v2/adapters/mcp/{tools,integration,vision}.go`。
- 分组：`v2/adapters/mcp/toolsets.go`。
- 认证和权限：`v2/server/internal/app/main.go`。
- 控制与回执：`v2/adapters/mcp/control.go`、`v2/adapters/agentws/query.go`。
- 轨迹契约：`v2/capability/definitions/device.go`、`v2/core/gesture/gesture.go`。
- 通用操作：`v2/core/operation/service.go`、`v2/server/internal/app/operations.go`。

官网生成器：`server/site/gen_mcp_doc.py`。输入支持 tools/list JSON-RPC 响应或工具数组，默认输出 v2 静态目录，也可用 --output 指定既有官网目录。更新时从目标部署的全量端点导出，不能拿精简工具集冒充全量；分页结果应先合并完整。

本次按本地代码和既有工具快照更新；没有操作真实设备、编译服务或验证线上部署。
