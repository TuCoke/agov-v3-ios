# 截图

获取整屏或局部图片，并保存到电脑。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 截取手机屏幕 `screenshot`

获取当前手机画面，检查页面和操作结果。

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
    "screenshot",
    {'device_id': '你的设备ID'}
)

import base64
from pathlib import Path
image = next(item for item in result["content"] if item.get("type") == "image")
if image["mimeType"] != "image/jpeg":
    raise RuntimeError("请按实际 MIME 类型选择文件后缀")
Path("screen.jpg").write_bytes(base64.b64decode(image["data"], validate=True))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("screenshot", {
  "device_id": "你的设备ID"
});

import { writeFile } from "node:fs/promises";
const image = result.content.find(item => item.type === "image");
if (!image || image.mimeType !== "image/jpeg") {
  throw new Error("请按实际 MIME 类型选择文件后缀");
}
await writeFile("screen.jpg", Buffer.from(image.data, "base64"));
```

### 完整 MCP 请求

把以下 JSON 发到 /mcp，认证和初始化见开始使用及进阶参考。

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "screenshot",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

content 中包含 type=image、mimeType=image/jpeg 和 Base64 data；同时可能有文字说明。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "截图说明（示意）"
    },
    {
      "type": "image",
      "mimeType": "image/jpeg",
      "data": "图片Base64（非真实数据）"
    }
  ]
}
```

### 怎么确认成功

解码 image.data 保存为 JPEG，或交给支持图片的客户端展示。

### 常见问题

不要把整个 result 或 text 当成 Base64。


## 截取屏幕局部 `screenshot_region`

只截取屏幕上方中间区域，例如聚焦表单或弹窗。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| x1 | 数字 | 是 | — | 左上 x,0..1 |
| y1 | 数字 | 是 | — | 左上 y,0..1 |
| x2 | 数字 | 是 | — | 右下 x,0..1 |
| y2 | 数字 | 是 | — | 右下 y,0..1 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "screenshot_region",
    {'device_id': '你的设备ID', 'x1': 0.1, 'y1': 0.1, 'x2': 0.9, 'y2': 0.5}
)

import base64
from pathlib import Path
image = next(item for item in result["content"] if item.get("type") == "image")
if image["mimeType"] != "image/jpeg":
    raise RuntimeError("请按实际 MIME 类型选择文件后缀")
Path("screen.jpg").write_bytes(base64.b64decode(image["data"], validate=True))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("screenshot_region", {
  "device_id": "你的设备ID",
  "x1": 0.1,
  "y1": 0.1,
  "x2": 0.9,
  "y2": 0.5
});

import { writeFile } from "node:fs/promises";
const image = result.content.find(item => item.type === "image");
if (!image || image.mimeType !== "image/jpeg") {
  throw new Error("请按实际 MIME 类型选择文件后缀");
}
await writeFile("screen.jpg", Buffer.from(image.data, "base64"));
```

### 完整 MCP 请求

把以下 JSON 发到 /mcp，认证和初始化见开始使用及进阶参考。

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "screenshot_region",
    "arguments": {
      "device_id": "你的设备ID",
      "x1": 0.1,
      "y1": 0.1,
      "x2": 0.9,
      "y2": 0.5
    }
  }
}
```

### 返回结果

与 screenshot 一样返回 JPEG 图片内容块。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "截图说明（示意）"
    },
    {
      "type": "image",
      "mimeType": "image/jpeg",
      "data": "图片Base64（非真实数据）"
    }
  ]
}
```

### 怎么确认成功

检查截图是否只包含指定区域。

### 常见问题

左上角必须小于右下角，坐标都是 0～1，不是像素。
