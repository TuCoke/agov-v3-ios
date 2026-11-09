# 点击与滑动

点击、长按、翻页、按键、缩放和多指操作。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 点击屏幕 `tap`

点击屏幕中央；x 从左向右，y 从上向下，都是 0～1 的比例。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| x | 数字 | 是 | — | 横向 0..1 |
| y | 数字 | 是 | — | 纵向 0..1 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "tap",
    {'device_id': '你的设备ID', 'x': 0.5, 'y': 0.5}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("tap", {
  "device_id": "你的设备ID",
  "x": 0.5,
  "y": 0.5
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
    "name": "tap",
    "arguments": {
      "device_id": "你的设备ID",
      "x": 0.5,
      "y": 0.5
    }
  }
}
```

### 返回结果

普通文字，动作收到设备回执后返回坐标。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已点击 (0.500, 0.500)"
    }
  ]
}
```

### 怎么确认成功

随后 screenshot，检查按钮或页面是否发生预期变化。

### 常见问题

页面变化后旧坐标可能点到其他位置；有文本控件时优先使用 ui_tap。


## 长按屏幕 `long_press`

在指定位置按住一段时间，例如打开菜单。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| x | 数字 | 是 | — | 横向 0..1 |
| y | 数字 | 是 | — | 纵向 0..1 |
| ms | 数字 | 否 | 600 | 时长毫秒,默认 600 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "long_press",
    {'device_id': '你的设备ID', 'x': 0.5, 'y': 0.5, 'ms': 600}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("long_press", {
  "device_id": "你的设备ID",
  "x": 0.5,
  "y": 0.5,
  "ms": 600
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
    "name": "long_press",
    "arguments": {
      "device_id": "你的设备ID",
      "x": 0.5,
      "y": 0.5,
      "ms": 600
    }
  }
}
```

### 返回结果

普通文字长按回执。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已长按 (0.500,0.500)"
    }
  ]
}
```

### 怎么确认成功

截图确认菜单或选择状态出现。

### 常见问题

ms 是毫秒，不是秒；页面必须支持长按。


## 滑动翻页 `swipe`

从屏幕下方滑向上方，查看下方内容。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| x | 数字 | 是 | — | 起点横向 0..1 |
| y | 数字 | 是 | — | 起点纵向 0..1 |
| x2 | 数字 | 是 | — | 终点横向 0..1 |
| y2 | 数字 | 是 | — | 终点纵向 0..1 |
| dur | 数字 | 否 | 300 | 时长毫秒,默认 300 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "swipe",
    {'device_id': '你的设备ID',
     'x': 0.5,
     'y': 0.8,
     'x2': 0.5,
     'y2': 0.3,
     'dur': 500}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("swipe", {
  "device_id": "你的设备ID",
  "x": 0.5,
  "y": 0.8,
  "x2": 0.5,
  "y2": 0.3,
  "dur": 500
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
    "name": "swipe",
    "arguments": {
      "device_id": "你的设备ID",
      "x": 0.5,
      "y": 0.8,
      "x2": 0.5,
      "y2": 0.3,
      "dur": 500
    }
  }
}
```

### 返回结果

普通文字，包含滑动的起点和终点。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已滑动 (0.50,0.80)→(0.50,0.30)"
    }
  ]
}
```

### 怎么确认成功

对比滑动前后的截图或页面元素，确认内容真的滚动。

### 常见问题

起点和终点相同会被拒绝；不要让轨迹起于系统边缘手势区。


## 按下系统按键 `press_key`

按 Android HOME 键返回桌面；4 返回，66 回车，187 最近任务。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| key | 数字 | 是 | — | Android keycode |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "press_key",
    {'device_id': '你的设备ID', 'key': 3}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("press_key", {
  "device_id": "你的设备ID",
  "key": 3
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
    "name": "press_key",
    "arguments": {
      "device_id": "你的设备ID",
      "key": 3
    }
  }
}
```

### 返回结果

普通文字按键回执。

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

截图确认返回桌面；回车是否提交由当前输入框决定。

### 常见问题

26 是电源切换键，多次重复会反复开关屏幕；明确亮灭需求请用 set_screen。


## 双指放大或缩小 `pinch`

在图片或地图中，双指从中心向外展开；to 小于 from 时缩小。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| x | 数字 | 是 | — | 中心横向 0..1 |
| y | 数字 | 是 | — | 中心纵向 0..1 |
| from | 数字 | 是 | — | 起始半径 0..1 |
| to | 数字 | 是 | — | 结束半径 0..1 |
| ms | 数字 | 否 | 300 | 时长毫秒,默认 300 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "pinch",
    {'device_id': '你的设备ID',
     'x': 0.5,
     'y': 0.5,
     'from': 0.08,
     'to': 0.18,
     'ms': 400}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("pinch", {
  "device_id": "你的设备ID",
  "x": 0.5,
  "y": 0.5,
  "from": 0.08,
  "to": 0.18,
  "ms": 400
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
    "name": "pinch",
    "arguments": {
      "device_id": "你的设备ID",
      "x": 0.5,
      "y": 0.5,
      "from": 0.08,
      "to": 0.18,
      "ms": 400
    }
  }
}
```

### 返回结果

普通文字，包含中心点和起止半径。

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

查看图片或地图缩放比例变化。

### 常见问题

半径按屏宽计算；横向边缘附近使用较大半径可能超出屏幕。


## 执行多指轨迹 `gesture`

把一组多指按下、移动和抬起轨迹作为一次有界动作提交。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| frames | 数组 | 是 | — | 完整多指轨迹，详见下方嵌套参数；每帧是全部活动触点。 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "gesture",
    {'device_id': '你的设备ID',
     'frames': [{'atMs': 0,
                 'contacts': [{'id': 0, 'x': 0.45, 'y': 0.5},
                              {'id': 1, 'x': 0.55, 'y': 0.5}]},
                {'atMs': 300,
                 'contacts': [{'id': 0, 'x': 0.3, 'y': 0.5},
                              {'id': 1, 'x': 0.7, 'y': 0.5}]},
                {'atMs': 320, 'contacts': []}]}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("gesture", {
  "device_id": "你的设备ID",
  "frames": [
    {
      "atMs": 0,
      "contacts": [
        {
          "id": 0,
          "x": 0.45,
          "y": 0.5
        },
        {
          "id": 1,
          "x": 0.55,
          "y": 0.5
        }
      ]
    },
    {
      "atMs": 300,
      "contacts": [
        {
          "id": 0,
          "x": 0.3,
          "y": 0.5
        },
        {
          "id": 1,
          "x": 0.7,
          "y": 0.5
        }
      ]
    },
    {
      "atMs": 320,
      "contacts": []
    }
  ]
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
    "name": "gesture",
    "arguments": {
      "device_id": "你的设备ID",
      "frames": [
        {
          "atMs": 0,
          "contacts": [
            {
              "id": 0,
              "x": 0.45,
              "y": 0.5
            },
            {
              "id": 1,
              "x": 0.55,
              "y": 0.5
            }
          ]
        },
        {
          "atMs": 300,
          "contacts": [
            {
              "id": 0,
              "x": 0.3,
              "y": 0.5
            },
            {
              "id": 1,
              "x": 0.7,
              "y": 0.5
            }
          ]
        },
        {
          "atMs": 320,
          "contacts": []
        }
      ]
    }
  }
}
```

### 返回结果

普通文字设备动作回执，不能据此直接认定业务目标完成。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "动作函数已返回，效果待验证"
    }
  ]
}
```

### 怎么确认成功

截图核对效果，必要时 input_info 确认没有残留触点。

### 常见问题

首帧必须 atMs=0 且有触点；1～2048 帧，时间不倒退且不超过 120000ms；每帧最多 10 个 ID 为 0～9 的触点。

- 每帧 contacts 是全部活动触点快照，不是增量事件；最后一个空数组显式抬起全部触点。
- x/y 及可选 pressure、touchMajor、touchMinor、widthMajor、widthMinor、orientation 均为 0～1；实际可用轴和触点数量受设备限制。
- 当前 Schema 只将 frames 标记为必填，但处理器仍要求 device_id；此手册按实际执行要求标注。

## 查看输入通道与触点状态 `input_info`

排查当前手机是否具备 C 输入通道、可用触点数及触点占用。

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
    "input_info",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("input_info", {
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
    "name": "input_info",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

文本中的 JSON，包含 policy、cAvailable、rotation、maxContacts、activeGesture 等，驱动信息按设备提供。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"policy\": \"设备配置值\", \"cAvailable\": true, \"rotation\": 0, \"maxContacts\": 10, \"activeGesture\": false}"
    }
  ]
}
```

### 怎么确认成功

结合实际动作日志确认本次走了哪条通道。

### 常见问题

cAvailable=true 是能力信息，不是上一条动作一定走 C 通道的证据。


## 释放残留触点 `input_reset`

结束本次输入残留；force=true 会清除设备全部触点。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| force | 布尔值 | 否 | false | false 释放本次输入；true 清除设备全部触点，不是解除任务隔离。 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "input_reset",
    {'device_id': '你的设备ID', 'force': False}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("input_reset", {
  "device_id": "你的设备ID",
  "force": false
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
    "name": "input_reset",
    "arguments": {
      "device_id": "你的设备ID",
      "force": false
    }
  }
}
```

### 返回结果

普通文字设备动作回执。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "动作函数已返回，效果待验证"
    }
  ]
}
```

### 怎么确认成功

用 input_info 检查触点状态，或观察手机是否恢复正常触摸。

### 常见问题

这不是任务解锁按钮；不释放任务控制权，也不核对未知执行结果。
