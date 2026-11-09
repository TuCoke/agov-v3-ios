# 手机网络请求

通过手机自身网络请求文本接口。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 由手机发起 GET 请求 `http_get`

从手机网络访问一个文本接口，不是由服务器发请求。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| url | 字符串 | 是 | — | URL |
| timeout_sec | 数字 | 否 | 15 | 超时秒,默认 15 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "http_get",
    {'device_id': '你的设备ID', 'url': 'https://example.com', 'timeout_sec': 15}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("http_get", {
  "device_id": "你的设备ID",
  "url": "https://example.com",
  "timeout_sec": 15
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
    "name": "http_get",
    "arguments": {
      "device_id": "你的设备ID",
      "url": "https://example.com",
      "timeout_sec": 15
    }
  }
}
```

### 返回结果

文本内 JSON 含 code、body、len；HTTP 4xx/5xx 也可能作为正常网络返回。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"code\": 200, \"body\": \"ok\", \"len\": 2}"
    }
  ]
}
```

### 怎么确认成功

先检查 code，再按第三方接口约定解析 body。

### 常见问题

不要用它下载图片或视频；timeout_sec 仅是设备请求时限，服务端默认查询等待可能更短。


## 由手机发起 POST 请求 `http_post`

让手机给你有权限的接口发送文本请求。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| url | 字符串 | 是 | — | URL |
| body | 字符串 | 否 | — | 请求体(默认表单类型) |
| timeout_sec | 数字 | 否 | 15 | 超时秒,默认 15 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "http_post",
    {'device_id': '你的设备ID',
     'url': 'https://example.com/your-api',
     'body': 'message=hello',
     'timeout_sec': 15}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("http_post", {
  "device_id": "你的设备ID",
  "url": "https://example.com/your-api",
  "body": "message=hello",
  "timeout_sec": 15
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
    "name": "http_post",
    "arguments": {
      "device_id": "你的设备ID",
      "url": "https://example.com/your-api",
      "body": "message=hello",
      "timeout_sec": 15
    }
  }
}
```

### 返回结果

文本内 JSON 含 code、body、len；不能仅凭 MCP 成功认定第三方业务成功。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"code\": 200, \"body\": \"ok\", \"len\": 2}"
    }
  ]
}
```

### 怎么确认成功

同时检查 HTTP code 和第三方响应业务状态。

### 常见问题

当前工具未提供自定义请求头参数，不能假定 body 是 JSON 就自动使用 JSON Content-Type。
