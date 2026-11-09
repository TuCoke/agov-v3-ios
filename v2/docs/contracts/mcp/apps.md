# 设备上的应用

查应用、打开应用，维护测试应用的安装与数据。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 查找手机安装的应用 `list_apps`

不知道应用包名时，先根据名称或包名查询。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| filter | 字符串 | 否 | — | 按中文名或包名模糊匹配,如 微信 / tencent |
| limit | 数字 | 否 | 40 | 最多返回多少条,默认 40。超出会提示用 filter 缩小范围 |
| include_system | 布尔值 | 否 | false | true=列全部已安装包(不带 label);默认 false=只列能打开的应用 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "list_apps",
    {'device_id': '你的设备ID', 'filter': '设置', 'limit': 20}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("list_apps", {
  "device_id": "你的设备ID",
  "filter": "设置",
  "limit": 20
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
    "name": "list_apps",
    "arguments": {
      "device_id": "你的设备ID",
      "filter": "设置",
      "limit": 20
    }
  }
}
```

### 返回结果

文本内是应用列表 JSON，常见字段 pkg、label、version；达到 limit 时可能附加缩小搜索范围的说明。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "[{\"pkg\": \"com.android.settings\", \"label\": \"设置\"}]"
    }
  ]
}
```

### 怎么确认成功

从列表取 pkg，再用于 app_info、stop_app 等按包名操作的工具。

### 常见问题

默认查询可启动应用，不是所有系统包；要查询全部包显式设 include_system=true。


## 打开应用 `launch_app`

打开已安装应用，可传应用名或完整包名。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| name | 字符串 | 是 | — | App 显示名或包名,如 微信 / com.tencent.mm |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "launch_app",
    {'device_id': '你的设备ID', 'name': 'com.android.settings'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("launch_app", {
  "device_id": "你的设备ID",
  "name": "com.android.settings"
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
    "name": "launch_app",
    "arguments": {
      "device_id": "你的设备ID",
      "name": "com.android.settings"
    }
  }
}
```

### 返回结果

设备拉起回执；成功也应结合 current_app 和截图确认具体页面。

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

调用 current_app，应返回目标包名；再截图确认页面。

### 常见问题

找不到应用时先用 list_apps，不要反复猜名称；前台停在安全中心可能是系统拦截。


## 查看当前打开的应用 `current_app`

在打开应用后确认前台包名，或判断是否被系统弹窗带离目标页面。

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
    "current_app",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("current_app", {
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
    "name": "current_app",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

普通包名文本，不是包含 package 字段的 JSON 对象。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "com.android.settings"
    }
  ]
}
```

### 怎么确认成功

使用 client.text(result).strip() 读取包名；需要页面级判断时继续截图。

### 常见问题

安全中心或权限页成为前台时会返回它们的包名，不代表目标应用一定没有安装。


## 查看应用信息 `app_info`

查询指定包名对应的安装和版本信息。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| package | 字符串 | 是 | — | 应用包名 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "app_info",
    {'device_id': '你的设备ID', 'package': 'com.android.settings'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("app_info", {
  "device_id": "你的设备ID",
  "package": "com.android.settings"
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
    "name": "app_info",
    "arguments": {
      "device_id": "你的设备ID",
      "package": "com.android.settings"
    }
  }
}
```

### 返回结果

设备返回的应用信息，以设备实际字段为准；外层为 MCP text 内容块。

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

核对包名与设备上安装的应用一致。

### 常见问题

参数名是 package，不是 launch_app 使用的 name。


## 打开网页或应用链接 `open_url`

通过手机默认浏览器或已注册的应用打开链接。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| url | 字符串 | 是 | — | 要打开的 URL 或深链 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "open_url",
    {'device_id': '你的设备ID', 'url': 'https://example.com'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("open_url", {
  "device_id": "你的设备ID",
  "url": "https://example.com"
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
    "name": "open_url",
    "arguments": {
      "device_id": "你的设备ID",
      "url": "https://example.com"
    }
  }
}
```

### 返回结果

普通文字说明已打开 URL。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已打开 https://example.com"
    }
  ]
}
```

### 怎么确认成功

截图查看打开后的实际页面，网络或登录可能影响加载。

### 常见问题

地址在手机上打开；电脑能访问不表示手机网络也能访问。


## 停止应用 `stop_app`

结束指定应用进程，例如准备重新打开。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| package | 字符串 | 是 | — | 应用包名 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "stop_app",
    {'device_id': '你的设备ID', 'package': 'com.android.settings'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("stop_app", {
  "device_id": "你的设备ID",
  "package": "com.android.settings"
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
    "name": "stop_app",
    "arguments": {
      "device_id": "你的设备ID",
      "package": "com.android.settings"
    }
  }
}
```

### 返回结果

普通文字，表示强制停止命令已完成回执。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已下发强停 com.android.settings"
    }
  ]
}
```

### 怎么确认成功

用 proc_info 或再次查看前台，确认目标进程状态。

### 常见问题

停止应用会中断该应用正在处理的操作。


## 安装手机上的 APK `install_app`

安装已经放到手机上的 APK 文件。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| path | 字符串 | 是 | — | 设备上的 APK 路径 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "install_app",
    {'device_id': '你的设备ID', 'path': '/data/local/tmp/demo.apk'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("install_app", {
  "device_id": "你的设备ID",
  "path": "/data/local/tmp/demo.apk"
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
    "name": "install_app",
    "arguments": {
      "device_id": "你的设备ID",
      "path": "/data/local/tmp/demo.apk"
    }
  }
}
```

### 返回结果

普通文字安装回执。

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

用 list_apps 或 app_info 确认新应用。

### 常见问题

path 是手机路径，不是电脑路径；没有文件时先下载或传输。


## 卸载应用 `uninstall_app`

移除指定应用；示例包名需要换成你确认要卸载的测试应用。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| package | 字符串 | 是 | — | 要卸载的应用包名 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "uninstall_app",
    {'device_id': '你的设备ID', 'package': 'com.example.demo'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("uninstall_app", {
  "device_id": "你的设备ID",
  "package": "com.example.demo"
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
    "name": "uninstall_app",
    "arguments": {
      "device_id": "你的设备ID",
      "package": "com.example.demo"
    }
  }
}
```

### 返回结果

普通文字卸载回执。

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

重新查询 app_info 或应用列表。

### 常见问题

卸载可能删除应用数据；先确认包名，系统应用还可能受权限限制。


## 清空应用数据 `clear_app`

把应用数据恢复到初始状态，通常也会清除登录状态。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| package | 字符串 | 是 | — | 应用包名 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "clear_app",
    {'device_id': '你的设备ID', 'package': 'com.example.demo'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("clear_app", {
  "device_id": "你的设备ID",
  "package": "com.example.demo"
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
    "name": "clear_app",
    "arguments": {
      "device_id": "你的设备ID",
      "package": "com.example.demo"
    }
  }
}
```

### 返回结果

普通文字清数据回执。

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

重新打开应用确认初始化或登录页。

### 常见问题

这是清数据，不是只清缓存；不要对需要保留账号状态的应用使用。


## 启用或禁用应用 `set_app_enabled`

恢复被禁用的应用，或明确禁用某个测试应用。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| package | 字符串 | 是 | — | 应用包名 |
| enabled | 布尔值 | 是 | — | true=启用,false=禁用 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "set_app_enabled",
    {'device_id': '你的设备ID', 'package': 'com.example.demo', 'enabled': True}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("set_app_enabled", {
  "device_id": "你的设备ID",
  "package": "com.example.demo",
  "enabled": true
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
    "name": "set_app_enabled",
    "arguments": {
      "device_id": "你的设备ID",
      "package": "com.example.demo",
      "enabled": true
    }
  }
}
```

### 返回结果

普通文字启用或禁用回执。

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

用 list_apps 和实际启动结果核对。

### 常见问题

enabled=false 可能使图标消失且无法启动，恢复时使用同一包名和 true。


## 加入电池优化白名单 `ignore_batt_opt`

允许指定应用较少受到系统电池优化限制。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| pkg | 字符串 | 是 | — | 应用包名 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ignore_batt_opt",
    {'device_id': '你的设备ID', 'pkg': 'com.example.demo'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ignore_batt_opt", {
  "device_id": "你的设备ID",
  "pkg": "com.example.demo"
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
    "name": "ignore_batt_opt",
    "arguments": {
      "device_id": "你的设备ID",
      "pkg": "com.example.demo"
    }
  }
}
```

### 返回结果

文本中的 JSON，out 为系统命令输出。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"out\": \"系统命令输出（示意）\"}"
    }
  ]
}
```

### 怎么确认成功

到系统电池设置核对，白名单不等于所有 ROM 都保证后台常驻。

### 常见问题

这里参数名是 pkg；部分系统需要 shell/root 权限。
