# 文件与媒体

读写手机文件、下载媒体、加入相册或打开文件。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 读取手机文本文件 `read_file`

读取手机上的 UTF-8 等文本文件，不能用来读取图片二进制。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| path | 字符串 | 是 | — | 设备上的绝对路径 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "read_file",
    {'device_id': '你的设备ID', 'path': '/sdcard/Download/mcp-demo.txt'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("read_file", {
  "device_id": "你的设备ID",
  "path": "/sdcard/Download/mcp-demo.txt"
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
    "name": "read_file",
    "arguments": {
      "device_id": "你的设备ID",
      "path": "/sdcard/Download/mcp-demo.txt"
    }
  }
}
```

### 返回结果

文本内 JSON 含 path、content、size；size 为内容字节数。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"path\": \"/sdcard/Download/mcp-demo.txt\", \"content\": \"示例文字\", \"size\": 12}"
    }
  ]
}
```

### 怎么确认成功

从 content 取文本。

### 常见问题

路径在手机上且执行身份必须有权限，不是电脑文件路径。


## 写入手机文本文件 `write_file`

将文本保存到手机文件；已有文件内容会被覆盖。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| path | 字符串 | 是 | — | 设备上的绝对路径 |
| content | 字符串 | 是 | — | 要写入的文本 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "write_file",
    {'device_id': '你的设备ID',
     'path': '/sdcard/Download/mcp-demo.txt',
     'content': '示例文字\n'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("write_file", {
  "device_id": "你的设备ID",
  "path": "/sdcard/Download/mcp-demo.txt",
  "content": "示例文字\n"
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
    "name": "write_file",
    "arguments": {
      "device_id": "你的设备ID",
      "path": "/sdcard/Download/mcp-demo.txt",
      "content": "示例文字\n"
    }
  }
}
```

### 返回结果

普通文字写入回执。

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

用 read_file 读回并比较内容。

### 常见问题

会覆盖原内容；先用专用测试文件，不要填系统或应用私有配置路径。


## 追加手机文本文件 `append_file`

把文字追加到已有文件末尾。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| path | 字符串 | 是 | — | 设备上的绝对路径 |
| content | 字符串 | 是 | — | 要追加的文本 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "append_file",
    {'device_id': '你的设备ID',
     'path': '/sdcard/Download/mcp-demo.txt',
     'content': '追加一行\n'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("append_file", {
  "device_id": "你的设备ID",
  "path": "/sdcard/Download/mcp-demo.txt",
  "content": "追加一行\n"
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
    "name": "append_file",
    "arguments": {
      "device_id": "你的设备ID",
      "path": "/sdcard/Download/mcp-demo.txt",
      "content": "追加一行\n"
    }
  }
}
```

### 返回结果

普通文字追加回执。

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

read_file 查看末尾新增内容。

### 常见问题

换行要自行写入 content；重发可能追加两次。


## 列出手机目录 `list_dir`

查看某个手机目录下有哪些文件和子目录。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| path | 字符串 | 是 | — | 设备上的绝对路径 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "list_dir",
    {'device_id': '你的设备ID', 'path': '/sdcard/Download'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("list_dir", {
  "device_id": "你的设备ID",
  "path": "/sdcard/Download"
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
    "name": "list_dir",
    "arguments": {
      "device_id": "你的设备ID",
      "path": "/sdcard/Download"
    }
  }
}
```

### 返回结果

文本内 JSON 含 path、entries。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"path\": \"/sdcard/Download\", \"entries\": []}"
    }
  ]
}
```

### 怎么确认成功

根据 entries 中的实际名称拼接路径。

### 常见问题

目录无权限或不存在会失败，不是空列表的同义词。


## 查看文件是否存在 `file_info`

查询存在性、文件类型及可用的摘要。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| path | 字符串 | 是 | — | 设备上的绝对路径 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "file_info",
    {'device_id': '你的设备ID', 'path': '/sdcard/Download/mcp-demo.txt'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("file_info", {
  "device_id": "你的设备ID",
  "path": "/sdcard/Download/mcp-demo.txt"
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
    "name": "file_info",
    "arguments": {
      "device_id": "你的设备ID",
      "path": "/sdcard/Download/mcp-demo.txt"
    }
  }
}
```

### 返回结果

文本内 JSON 含 exists；不存在仍可正常返回 exists=false，其他字段随存在性变化。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"path\": \"/sdcard/Download/mcp-demo.txt\", \"exists\": false}"
    }
  ]
}
```

### 怎么确认成功

先检查 exists，再使用 name、isFile、isDir、md5。

### 常见问题

不存在不是接口异常；md5 未取得时也可能为空。


## 复制手机文件 `copy_file`

把手机文件复制到手机上的另一路径。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| from | 字符串 | 是 | — | 源路径 |
| to | 字符串 | 是 | — | 目标路径 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "copy_file",
    {'device_id': '你的设备ID',
     'from': '/sdcard/Download/mcp-demo.txt',
     'to': '/sdcard/Download/mcp-copy.txt'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("copy_file", {
  "device_id": "你的设备ID",
  "from": "/sdcard/Download/mcp-demo.txt",
  "to": "/sdcard/Download/mcp-copy.txt"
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
    "name": "copy_file",
    "arguments": {
      "device_id": "你的设备ID",
      "from": "/sdcard/Download/mcp-demo.txt",
      "to": "/sdcard/Download/mcp-copy.txt"
    }
  }
}
```

### 返回结果

普通文字复制回执。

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

检查源、目标 file_info 或 read_file 内容。

### 常见问题

from/to 都是手机路径；目标已存在时可能被覆盖。


## 移动手机文件 `move_file`

移动或重命名手机文件。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| from | 字符串 | 是 | — | 源路径 |
| to | 字符串 | 是 | — | 目标路径 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "move_file",
    {'device_id': '你的设备ID',
     'from': '/sdcard/Download/mcp-demo.txt',
     'to': '/sdcard/Download/mcp-moved.txt'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("move_file", {
  "device_id": "你的设备ID",
  "from": "/sdcard/Download/mcp-demo.txt",
  "to": "/sdcard/Download/mcp-moved.txt"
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
    "name": "move_file",
    "arguments": {
      "device_id": "你的设备ID",
      "from": "/sdcard/Download/mcp-demo.txt",
      "to": "/sdcard/Download/mcp-moved.txt"
    }
  }
}
```

### 返回结果

普通文字移动回执。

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

确认旧路径不存在、新路径存在。

### 常见问题

移动成功后不能继续用旧路径读取，跨目录还可能有权限限制。


## 删除手机文件 `delete_file`

删除明确指定的测试文件或目录。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| path | 字符串 | 是 | — | 设备上的绝对路径 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "delete_file",
    {'device_id': '你的设备ID', 'path': '/sdcard/Download/mcp-demo.txt'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("delete_file", {
  "device_id": "你的设备ID",
  "path": "/sdcard/Download/mcp-demo.txt"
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
    "name": "delete_file",
    "arguments": {
      "device_id": "你的设备ID",
      "path": "/sdcard/Download/mcp-demo.txt"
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

file_info 检查 exists=false。

### 常见问题

执行后不能靠再次调用撤销；确认完整路径，不拿目录根路径试用。


## 下载图片或视频到手机 `download_file`

让手机直接下载媒体文件，并可加入相册。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| url | 字符串 | 是 | — | 要下载的 URL |
| path | 字符串 | 是 | — | 设备上的保存路径,如 /sdcard/Pictures/a.jpg |
| scan | 布尔值 | 否 | false | 下载后是否加入媒体库(图片/视频建议 true) |
| timeout_sec | 数字 | 否 | 30 | 超时秒,默认 30 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "download_file",
    {'device_id': '你的设备ID',
     'url': 'https://example.com/demo.jpg',
     'path': '/sdcard/Pictures/mcp-demo.jpg',
     'scan': True,
     'timeout_sec': 30}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("download_file", {
  "device_id": "你的设备ID",
  "url": "https://example.com/demo.jpg",
  "path": "/sdcard/Pictures/mcp-demo.jpg",
  "scan": true,
  "timeout_sec": 30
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
    "name": "download_file",
    "arguments": {
      "device_id": "你的设备ID",
      "url": "https://example.com/demo.jpg",
      "path": "/sdcard/Pictures/mcp-demo.jpg",
      "scan": true,
      "timeout_sec": 30
    }
  }
}
```

### 返回结果

文本内 JSON 含 code、size、path，媒体扫描成功时还可能有 scan。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"code\": 200, \"size\": 1024, \"path\": \"/sdcard/Pictures/mcp-demo.jpg\"}"
    }
  ]
}
```

### 怎么确认成功

检查 code、size，再用 file_info 确认文件；需要相册可见时还需确认扫描结果。

### 常见问题

示例 URL 必须换成真实可下载地址；下载成功不保证媒体扫描成功。

- 设备下载超时默认 30 秒，但本接口服务端等待目前为 60 秒；不要只提高 timeout_sec 就以为整体可无限等待。

## 把文件加入手机相册 `scan_media`

文件已在手机上，但相册暂时看不到时，通知媒体库扫描。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| path | 字符串 | 是 | — | 媒体文件绝对路径 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "scan_media",
    {'device_id': '你的设备ID', 'path': '/sdcard/Pictures/mcp-demo.jpg'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("scan_media", {
  "device_id": "你的设备ID",
  "path": "/sdcard/Pictures/mcp-demo.jpg"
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
    "name": "scan_media",
    "arguments": {
      "device_id": "你的设备ID",
      "path": "/sdcard/Pictures/mcp-demo.jpg"
    }
  }
}
```

### 返回结果

文本内 JSON 的 out 是系统扫描输出。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"out\": \"系统扫描输出（示意）\"}"
    }
  ]
}
```

### 怎么确认成功

在相册查看该文件；应用可能还需要刷新自己的相册缓存。

### 常见问题

只建立媒体库可见性，不负责下载，也不保证所有应用立刻刷新。


## 用手机应用打开文件 `view_file`

用手机默认查看器打开某个已存在的文件。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| path | 字符串 | 是 | — | 设备上的文件绝对路径 |
| mime | 字符串 | 否 | — | 可选 MIME 类型,如 image/png、application/pdf |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "view_file",
    {'device_id': '你的设备ID',
     'path': '/sdcard/Pictures/mcp-demo.jpg',
     'mime': 'image/jpeg'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("view_file", {
  "device_id": "你的设备ID",
  "path": "/sdcard/Pictures/mcp-demo.jpg",
  "mime": "image/jpeg"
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
    "name": "view_file",
    "arguments": {
      "device_id": "你的设备ID",
      "path": "/sdcard/Pictures/mcp-demo.jpg",
      "mime": "image/jpeg"
    }
  }
}
```

### 返回结果

普通文字文件打开回执。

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

截图确认查看器实际打开了目标文件。

### 常见问题

路径必须存在且手机有能处理 MIME 类型的应用。
