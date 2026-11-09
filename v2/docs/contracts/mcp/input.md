# 文字输入

聚焦输入框后输入文字，管理输入法与剪贴板。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 输入文字 `input_text`

在已经聚焦的输入框中填入中文或其他文字。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| text | 字符串 | 是 | — | 要输入的文本 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "input_text",
    {'device_id': '你的设备ID', 'text': '杭州天气'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("input_text", {
  "device_id": "你的设备ID",
  "text": "杭州天气"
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
    "name": "input_text",
    "arguments": {
      "device_id": "你的设备ID",
      "text": "杭州天气"
    }
  }
}
```

### 返回结果

普通文字，成功时可包含实际输入通道，如已输入(通道名称)。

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

用 ui_dump 或截图核对输入框中的文字。

### 常见问题

先点输入框；input_text 不会替你查找输入框，也不自动按回车。

- 整框替换语义由设备端输入实现负责；不要假定每次调用都是追加文本。

## 开启自动化输入法会话 `ime_on`

在一段输入操作开始前切到 ADBKeyBoard 并记住原输入法。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ime_on",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ime_on", {
  "device_id": "你的设备ID"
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
    "name": "ime_on",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

普通文字：IME 会话已开启(ADBKeyBoard)。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "IME 会话已开启(ADBKeyBoard)"
    }
  ]
}
```

### 怎么确认成功

随后聚焦输入框并 input_text。

### 常见问题

需要设备安装对应输入法；结束时调用 ime_off 恢复。


## 恢复原输入法 `ime_off`

输入完成后切回 ime_on 之前记住的输入法。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ime_off",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ime_off", {
  "device_id": "你的设备ID"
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
    "name": "ime_off",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

普通文字：IME 会话已结束(切回原输入法)。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "IME 会话已结束(切回原输入法)"
    }
  ]
}
```

### 怎么确认成功

手机应恢复正常键盘使用。

### 常见问题

异常或取消也应安排清理；会话已被占用时不能假定清理一定执行成功。


## 列出已安装输入法 `get_ime_list`

查找 set_ime 需要的输入法完整 ID。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "get_ime_list",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("get_ime_list", {
  "device_id": "你的设备ID"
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
    "name": "get_ime_list",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

文本中的 JSON，imes 是设备返回的输入法 ID 列表。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"imes\": [\"com.example.keyboard/.InputService\"]}"
    }
  ]
}
```

### 怎么确认成功

从 imes 中取实际值，不手写猜测输入法服务名。

### 常见问题

输入法名称不等于完整 ID。


## 切换指定输入法 `set_ime`

明确切换到某个已安装输入法。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| ime_id | 字符串 | 是 | — | 输入法 id,如 com.x/.InputService |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "set_ime",
    {'device_id': '你的设备ID', 'ime_id': '从get_ime_list取得的完整ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("set_ime", {
  "device_id": "你的设备ID",
  "ime_id": "从get_ime_list取得的完整ID"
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
    "name": "set_ime",
    "arguments": {
      "device_id": "你的设备ID",
      "ime_id": "从get_ime_list取得的完整ID"
    }
  }
}
```

### 返回结果

普通文字输入法切换回执。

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

检查手机键盘和实际输入效果。

### 常见问题

该示例的 ime_id 是占位符，必须替换为真实值。


## 读取剪贴板 `get_clipboard`

读取手机剪贴板内容，不是电脑剪贴板。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "get_clipboard",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("get_clipboard", {
  "device_id": "你的设备ID"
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
    "name": "get_clipboard",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

文本内 JSON 的 text 字段是剪贴板文本。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"text\": \"示例文字\"}"
    }
  ]
}
```

### 怎么确认成功

读取 text，与预期内容比较。

### 常见问题

系统或桥限制可能拒绝读取，空文本也可能表示剪贴板本来为空。


## 设置剪贴板 `set_clipboard`

把文字写入手机剪贴板，供后续 ui_paste 使用。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| text | 字符串 | 是 | — | 要写入剪贴板的文本 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "set_clipboard",
    {'device_id': '你的设备ID', 'text': '杭州天气'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("set_clipboard", {
  "device_id": "你的设备ID",
  "text": "杭州天气"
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
    "name": "set_clipboard",
    "arguments": {
      "device_id": "你的设备ID",
      "text": "杭州天气"
    }
  }
}
```

### 返回结果

普通文字：剪贴板已设置。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "剪贴板已设置"
    }
  ]
}
```

### 怎么确认成功

调用 get_clipboard 核对；输入框中不会因此自动出现文字。

### 常见问题

写剪贴板和粘贴是两步。


## 粘贴到输入框 `ui_paste`

把手机剪贴板粘贴到当前已经聚焦的输入框。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ui_paste",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_paste", {
  "device_id": "你的设备ID"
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
    "name": "ui_paste",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

普通文字控件动作回执。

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

读取输入框或截图确认内容。

### 常见问题

部分 WebView 不支持粘贴，可改用 input_text；先确认焦点和剪贴板。
