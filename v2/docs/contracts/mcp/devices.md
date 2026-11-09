# 设备与状态

查手机、电量、屏幕、音量和设备运行情况。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 查看在线手机 `list_devices`

开始操作前查看自己能访问的在线手机，找到对应的设备 ID。

### 参数

无参数。

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "list_devices",
    {}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("list_devices", {});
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
    "name": "list_devices",
    "arguments": {}
  }
}
```

### 返回结果

一项文本内容，文本内部是设备数组 JSON；空数组表示当前没有可访问的在线设备。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "[{\"id\": \"你的设备ID\", \"name\": \"示例手机\", \"model\": \"示例型号\", \"w\": 1080, \"h\": 2400, \"online\": true, \"battery\": 80, \"fgApp\": \"com.android.settings\"}]"
    }
  ]
}
```

### 怎么确认成功

读取每个对象的 id、name、model，明确选定一台，后续沿用它的 id。

### 常见问题

列表为空时先检查手机连接和当前账号授权，不要填手机型号代替设备 ID。


## 查看手机详细状态 `device_info`

查看当前亮度、电量、屏幕是否点亮以及前台应用，操作前后都可读取。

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
    "device_info",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("device_info", {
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
    "name": "device_info",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

文本中的 JSON 对象，包含 width、height、battery、brightness、screenOn、unlocked、foreground 等，字段采集结果随机型变化。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"model\": \"示例手机\", \"width\": 1080, \"height\": 2400, \"battery\": 80, \"brightness\": 100, \"screenOn\": true, \"unlocked\": true, \"foreground\": \"com.android.settings\"}"
    }
  ]
}
```

### 怎么确认成功

例如设置亮度后再次读取 brightness，确认值已变化。

### 常见问题

部分系统限制敏感信息读取，字段为空不能直接当作整次查询失败。


## 点亮或熄灭屏幕 `set_screen`

操作前点亮手机，或结束后熄屏。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| on | 布尔值 | 是 | — | true=点亮,false=熄屏 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "set_screen",
    {'device_id': '你的设备ID', 'on': True}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("set_screen", {
  "device_id": "你的设备ID",
  "on": true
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
    "name": "set_screen",
    "arguments": {
      "device_id": "你的设备ID",
      "on": true
    }
  }
}
```

### 返回结果

普通文字：已点亮屏幕或已熄屏。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已点亮屏幕"
    }
  ]
}
```

### 怎么确认成功

读取 device_info.screenOn，或查看真实设备。

### 常见问题

点亮屏幕不保证通过 PIN、图案或生物识别锁屏。


## 设置屏幕亮度 `set_brightness`

调整屏幕亮度，数值范围 0～255。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| value | 数字 | 是 | — | 亮度 0~255 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "set_brightness",
    {'device_id': '你的设备ID', 'value': 100}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("set_brightness", {
  "device_id": "你的设备ID",
  "value": 100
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
    "name": "set_brightness",
    "arguments": {
      "device_id": "你的设备ID",
      "value": 100
    }
  }
}
```

### 返回结果

普通文字，表示设置亮度的回执。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已设亮度 100"
    }
  ]
}
```

### 怎么确认成功

读取 device_info.brightness，核对目标值。

### 常见问题

会先关闭自动亮度；0 可能非常暗，初次示例使用 100。


## 设置音量 `set_volume`

调整媒体、通知、闹钟或铃声音量。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| value | 数字 | 是 | — | 目标音量值 |
| stream | 数字 | 否 | 3 | 音量流:3=媒体 5=通知 4=闹钟 2=铃声,默认 3 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "set_volume",
    {'device_id': '你的设备ID', 'value': 5, 'stream': 3}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("set_volume", {
  "device_id": "你的设备ID",
  "value": 5,
  "stream": 3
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
    "name": "set_volume",
    "arguments": {
      "device_id": "你的设备ID",
      "value": 5,
      "stream": 3
    }
  }
}
```

### 返回结果

普通文字音量设置回执。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已设音量 5"
    }
  ]
}
```

### 怎么确认成功

媒体音量可用 device_info 中 volumeMedia、volumeMax 核对。

### 常见问题

设备音量最大档位不同；参数校验允许 0～100 不代表手机有 100 档。


## 让手机震动 `vibrate`

让设备短暂震动，检查反馈能力。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| ms | 数字 | 否 | 300 | 震动时长毫秒,默认 300 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "vibrate",
    {'device_id': '你的设备ID', 'ms': 300}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("vibrate", {
  "device_id": "你的设备ID",
  "ms": 300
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
    "name": "vibrate",
    "arguments": {
      "device_id": "你的设备ID",
      "ms": 300
    }
  }
}
```

### 返回结果

普通文字震动回执。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已下发震动 300ms"
    }
  ]
}
```

### 怎么确认成功

以真实设备震动为准。

### 常见问题

震动能力、静音设置和系统权限可能影响效果。


## 停止震动 `cancel_vibration`

结束正在进行的震动。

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
    "cancel_vibration",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("cancel_vibration", {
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
    "name": "cancel_vibration",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

普通文字：已取消震动。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已取消震动"
    }
  ]
}
```

### 怎么确认成功

确认手机停止震动。

### 常见问题

只取消震动，不会取消正在执行的任务。


## 读取通知栏消息 `notifications`

读取手机当前可获取的通知，用于查看任务相关的通知内容。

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
    "notifications",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("notifications", {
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
    "name": "notifications",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

设备回传的通知数据；内容与系统开放程度有关。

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

核对通知来源应用与时间，不把历史通知当本次任务结果。

### 常见问题

部分 ROM 可能不返回通知；不应在日志中公开敏感通知。


## 查询应用进程 `proc_info`

查看指定应用或进程当前是否运行、PID 和内存。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| name | 字符串 | 是 | — | 包名或进程名 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "proc_info",
    {'device_id': '你的设备ID', 'name': 'com.android.settings'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("proc_info", {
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
    "name": "proc_info",
    "arguments": {
      "device_id": "你的设备ID",
      "name": "com.android.settings"
    }
  }
}
```

### 返回结果

文本中的 JSON，常见字段 name、pid、memKB、running。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"name\": \"com.android.settings\", \"pid\": 1234, \"memKB\": 65536, \"running\": true}"
    }
  ]
}
```

### 怎么确认成功

只有取得当前有效 PID 后，再调用 cpu_usage。

### 常见问题

进程重启后 PID 会变，不要长期复用旧 PID。


## 查看进程 CPU 和内存 `cpu_usage`

排查某个手机进程是否占用过高；先从 proc_info 取得 PID。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| pid | 数字 | 是 | — | 进程 PID |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "cpu_usage",
    {'device_id': '你的设备ID', 'pid': 1234}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("cpu_usage", {
  "device_id": "你的设备ID",
  "pid": 1234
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
    "name": "cpu_usage",
    "arguments": {
      "device_id": "你的设备ID",
      "pid": 1234
    }
  }
}
```

### 返回结果

文本中的 JSON，字段 pid、cpu、memKB。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"pid\": 1234, \"cpu\": 2.5, \"memKB\": 65536}"
    }
  ]
}
```

### 怎么确认成功

连续少量采样观察趋势，不能凭一次读数判断长期负载。

### 常见问题

1234 只是示例 PID，必须替换为当前手机真实进程 PID。


## 重启手机 `reboot_device`

在维护时重启整台手机。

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
    "reboot_device",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("reboot_device", {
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
    "name": "reboot_device",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

重启命令回执；随后设备连接可能中断。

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

等待 list_devices 再次出现该设备。

### 常见问题

会中断当前手机任务，需要设备具有重启权限。


## 重启手机内核进程 `restart_agent`

重启设备端 Agent，手机系统本身不重启。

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
    "restart_agent",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("restart_agent", {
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
    "name": "restart_agent",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

普通文字重启回执，连接随后短暂中断。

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

等待同一设备重新连接，确认内核恢复。

### 常见问题

需要有看护进程重新拉起 Agent；不要把此操作当作手机系统重启。
