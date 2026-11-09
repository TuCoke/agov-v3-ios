# 扩展工具调用

发现已注册能力、执行能力并查询持久状态。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 查看可调用的扩展能力 `list_capabilities`

查看当前账号能使用的内部函数、已配置 HTTP API 或外部 MCP 能力。

### 参数

无参数。

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "list_capabilities",
    {}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("list_capabilities", {});
console.log(client.text(result));
```

### 完整 MCP 请求

把以下 JSON 发到 /mcp，认证和初始化见开始使用及进阶参考。

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "list_capabilities",
    "arguments": {}
  }
}
```

### 返回结果

文本中的能力定义 JSON，包含名称、目标约束和输入规则；具体清单随配置变化。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "这里是设备返回的成功说明，具体文字以实际回执为准"
    }
  ]
}
```

### 怎么确认成功

读取实际 capability、targetKind、targetID 及输入 Schema，再调用 invoke_tool。

### 常见问题

没有配置不代表接口坏了；不能照搬别人租户的能力名称和目标。


## 调用已注册能力 `invoke_tool`

把已发现的能力交给统一操作入口；这个示例会点击设备中央。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| capability | 字符串 | 是 | — | 已注册能力名称，先用 list_capabilities 查询。 |
| target_kind | 字符串 | 是 | — | 能力定义要求的目标种类，例如 device；不能自行猜测。 |
| target_id | 字符串 | 是 | — | 具体目标 ID；设备能力使用设备 ID，其他目标按能力定义。 |
| input | 对象 | 否 | — | 能力输入对象，字段按 list_capabilities 返回的输入 Schema 填写。 |
| idempotency_key | 字符串 | 否 | — | 同一业务提交重试复用的键，最长 96 字符；改变参数不要复用。 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "invoke_tool",
    {'capability': 'device.tap',
     'target_kind': 'device',
     'target_id': '你的设备ID',
     'input': {'x': 0.5, 'y': 0.5},
     'idempotency_key': '你的业务任务ID:step-01'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("invoke_tool", {
  "capability": "device.tap",
  "target_kind": "device",
  "target_id": "你的设备ID",
  "input": {
    "x": 0.5,
    "y": 0.5
  },
  "idempotency_key": "你的业务任务ID:step-01"
});
console.log(client.text(result));
```

### 完整 MCP 请求

把以下 JSON 发到 /mcp，认证和初始化见开始使用及进阶参考。

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "invoke_tool",
    "arguments": {
      "capability": "device.tap",
      "target_kind": "device",
      "target_id": "你的设备ID",
      "input": {
        "x": 0.5,
        "y": 0.5
      },
      "idempotency_key": "你的业务任务ID:step-01"
    }
  }
}
```

### 返回结果

文本内 JSON 含 operation、output、replayed；保存 operation.id，检查 operation.state。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"operation\": {\"id\": \"操作ID\", \"capability\": \"device.tap\", \"state\": \"succeeded\"}, \"replayed\": false}"
    }
  ]
}
```

### 怎么确认成功

用 get_operation 查询持久状态，业务效果另按能力核验。

### 常见问题

先确认 list_capabilities 中存在此能力；同一次业务重试沿用原幂等键和参数，未知结果不创建新操作。

- device.tap 仅作为当前代码中一个具体能力示例，不表示所有租户都具有授权。
- JSON-RPC id 是请求关联标识，不能填作 operation_id。

## 查询一次能力调用的状态 `get_operation`

查询通用能力调用的持久记录，不重复执行业务。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| operation_id | 字符串 | 是 | — | invoke_tool 返回 JSON 中的 operation.id，不是 JSON-RPC id。 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "get_operation",
    {'operation_id': '从invoke_tool返回中取得的operation.id'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("get_operation", {
  "operation_id": "从invoke_tool返回中取得的operation.id"
});
console.log(client.text(result));
```

### 完整 MCP 请求

把以下 JSON 发到 /mcp，认证和初始化见开始使用及进阶参考。

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "get_operation",
    "arguments": {
      "operation_id": "从invoke_tool返回中取得的operation.id"
    }
  }
}
```

### 返回结果

文本内 JSON 是操作记录，包含 id、state 等；不是完整 invoke_tool 的 output。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"id\": \"操作ID\", \"capability\": \"device.tap\", \"state\": \"succeeded\", \"version\": 1}"
    }
  ]
}
```

### 怎么确认成功

按 queued、running、succeeded、failed、unknown 分支处理。

### 常见问题

直接 tap 等工具不承诺返回持久 operation.id；不能把 JSON-RPC id 当操作 ID。
