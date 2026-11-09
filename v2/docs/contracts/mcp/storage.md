# 手机本地存储

在当前手机保存、读取和清理少量字符串数据。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 保存手机上的键值 `kv_put`

在手机本地保存一个字符串值。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| table | 字符串 | 是 | — | 表名(命名空间) |
| key | 字符串 | 是 | — | 键 |
| value | 字符串 | 是 | — | 值 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "kv_put",
    {'device_id': '你的设备ID',
     'table': 'mcp-demo',
     'key': 'progress',
     'value': 'done'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("kv_put", {
  "device_id": "你的设备ID",
  "table": "mcp-demo",
  "key": "progress",
  "value": "done"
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
    "name": "kv_put",
    "arguments": {
      "device_id": "你的设备ID",
      "table": "mcp-demo",
      "key": "progress",
      "value": "done"
    }
  }
}
```

### 返回结果

普通文字保存回执。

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

kv_get 读回并核对。

### 常见问题

重复使用同一表和键会覆盖旧值；对象需自行 JSON 编码成字符串。


## 读取手机上的键值 `kv_get`

读取同一台手机本地保存的小型进度或配置。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| table | 字符串 | 是 | — | 表名(命名空间) |
| key | 字符串 | 是 | — | 键 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "kv_get",
    {'device_id': '你的设备ID', 'table': 'mcp-demo', 'key': 'progress'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("kv_get", {
  "device_id": "你的设备ID",
  "table": "mcp-demo",
  "key": "progress"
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
    "name": "kv_get",
    "arguments": {
      "device_id": "你的设备ID",
      "table": "mcp-demo",
      "key": "progress"
    }
  }
}
```

### 返回结果

文本内 JSON 含 table、key、value；不存在通常为空值。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"table\": \"mcp-demo\", \"key\": \"progress\", \"value\": \"done\"}"
    }
  ]
}
```

### 怎么确认成功

读取 value，按自己保存的格式解析。

### 常见问题

存储在手机上，不是服务器数据库；不同手机不共享。


## 列出手机上的整张键值表 `kv_list`

查看某张手机本地表的全部键值。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| table | 字符串 | 是 | — | 表名(命名空间) |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "kv_list",
    {'device_id': '你的设备ID', 'table': 'mcp-demo'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("kv_list", {
  "device_id": "你的设备ID",
  "table": "mcp-demo"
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
    "name": "kv_list",
    "arguments": {
      "device_id": "你的设备ID",
      "table": "mcp-demo"
    }
  }
}
```

### 返回结果

文本内 JSON 含 table、all。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"table\": \"mcp-demo\", \"all\": {\"progress\": \"done\"}}"
    }
  ]
}
```

### 怎么确认成功

从 all 中查找对应键。

### 常见问题

不要把私人令牌等敏感内容通过调试输出公开。


## 删除手机上的一个键 `kv_delete`

移除指定本地存储键。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| table | 字符串 | 是 | — | 表名(命名空间) |
| key | 字符串 | 是 | — | 键 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "kv_delete",
    {'device_id': '你的设备ID', 'table': 'mcp-demo', 'key': 'progress'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("kv_delete", {
  "device_id": "你的设备ID",
  "table": "mcp-demo",
  "key": "progress"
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
    "name": "kv_delete",
    "arguments": {
      "device_id": "你的设备ID",
      "table": "mcp-demo",
      "key": "progress"
    }
  }
}
```

### 返回结果

普通文字删除回执。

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

kv_get 或 kv_list 检查该键不再有值。

### 常见问题

仅影响该手机指定表中的键，不删除服务器任务记录。


## 清空手机上的键值表 `kv_clear`

删除指定表里的所有本地键值。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| table | 字符串 | 是 | — | 表名(命名空间) |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "kv_clear",
    {'device_id': '你的设备ID', 'table': 'mcp-demo'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("kv_clear", {
  "device_id": "你的设备ID",
  "table": "mcp-demo"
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
    "name": "kv_clear",
    "arguments": {
      "device_id": "你的设备ID",
      "table": "mcp-demo"
    }
  }
}
```

### 返回结果

普通文字清空回执。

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

kv_list 检查 all 为空。

### 常见问题

会删除整张表中的数据，不是只删一个键。
