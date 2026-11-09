# 页面控件

读取页面结构、按文字定位、等待页面并操作控件。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 查看可操作元素编号 `observe`

把当前页面可操作元素列成编号，随后按编号点按。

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
    "observe",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("observe", {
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
    "name": "observe",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

文本中的元素数组，含 i、t、x、y、k；空列表时可能附带说明文字。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "[{\"i\": 1, \"t\": \"搜索\", \"x\": 0.5, \"y\": 0.12, \"k\": \"btn\"}]"
    }
  ]
}
```

### 怎么确认成功

选择当前屏幕目标的 i，再用 tap_element。

### 常见问题

页面变化后要重新 observe；带附加说明的文本不能直接 json.loads 整段。


## 读取完整页面控件 `ui_dump`

查看页面控件的文字、描述、ID、位置，选择稳定的定位条件。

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
    "ui_dump",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_dump", {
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
    "name": "ui_dump",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

文本中是设备回传的控件树 JSON；具体字段以当前设备实现为准。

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

找到目标文字或 desc，再用于 ui_tap、wait_for。

### 常见问题

纯图片页面或某些应用读不到控件，可改用截图、OCR 或找图。


## 按编号点击元素 `tap_element`

点击刚刚 observe 返回的第 1 个元素。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| i | 数字 | 是 | — | 元素清单里的编号 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "tap_element",
    {'device_id': '你的设备ID', 'i': 1}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("tap_element", {
  "device_id": "你的设备ID",
  "i": 1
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
    "name": "tap_element",
    "arguments": {
      "device_id": "你的设备ID",
      "i": 1
    }
  }
}
```

### 返回结果

普通文字，包含点击元素编号和文字。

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

截图确认目标页面打开。

### 常见问题

编号不是固定控件 ID，不能把其他页面或上次运行的编号拿来用。


## 按编号长按元素 `long_press_element`

长按刚刚 observe 返回的目标元素。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| i | 数字 | 是 | — | 元素清单里的编号 |
| ms | 数字 | 否 | 600 | 时长毫秒,默认 600 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "long_press_element",
    {'device_id': '你的设备ID', 'i': 1, 'ms': 600}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("long_press_element", {
  "device_id": "你的设备ID",
  "i": 1,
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
    "name": "long_press_element",
    "arguments": {
      "device_id": "你的设备ID",
      "i": 1,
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
      "text": "这里是设备返回的成功说明，具体文字以实际回执为准"
    }
  ]
}
```

### 怎么确认成功

检查菜单或选中状态。

### 常见问题

先重新 observe，确保编号仍对应当前页面。


## 按文字或控件条件点击 `ui_tap`

点击文字恰好为“搜索”的控件，不用自己计算坐标。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| by | 字符串 | 是 | — | 选择器类型(单条件):文本 text\|textContains\|textStartsWith\|textEndsWith\|textMatches;描述 desc\|descContains\|descEndsWith\|descMatches;i… |
| val | 字符串 | 是 | — | 选择器的值 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ui_tap",
    {'device_id': '你的设备ID', 'by': 'text', 'val': '搜索'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_tap", {
  "device_id": "你的设备ID",
  "by": "text",
  "val": "搜索"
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
    "name": "ui_tap",
    "arguments": {
      "device_id": "你的设备ID",
      "by": "text",
      "val": "搜索"
    }
  }
}
```

### 返回结果

普通文字控件点击回执。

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

检查目标页面变化。

### 常见问题

text 是精确匹配；需要包含匹配时用 textContains；重复文字需换更明确条件。


## 按控件条件长按 `ui_long_click`

找到指定文字控件并长按。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| by | 字符串 | 是 | — | 选择器类型(单条件):文本 text\|textContains\|textStartsWith\|textEndsWith\|textMatches;描述 desc\|descContains\|descEndsWith\|descMatches;i… |
| val | 字符串 | 是 | — | 选择器的值 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ui_long_click",
    {'device_id': '你的设备ID', 'by': 'text', 'val': '示例项目'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_long_click", {
  "device_id": "你的设备ID",
  "by": "text",
  "val": "示例项目"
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
    "name": "ui_long_click",
    "arguments": {
      "device_id": "你的设备ID",
      "by": "text",
      "val": "示例项目"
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

检查是否出现菜单或选择状态。

### 常见问题

控件存在不代表支持长按，先确认页面。


## 滚动可滚动控件 `ui_scroll`

让页面列表向下翻，查看下方内容。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| direction | 字符串 | 否 | "down" | down=下翻(默认)/up=上翻 |
| by | 字符串 | 否 | — | 可选:限定滚动容器的选择器类型,同 ui_tap |
| val | 字符串 | 否 | — | 可选:选择器的值 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ui_scroll",
    {'device_id': '你的设备ID', 'direction': 'down'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_scroll", {
  "device_id": "你的设备ID",
  "direction": "down"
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
    "name": "ui_scroll",
    "arguments": {
      "device_id": "你的设备ID",
      "direction": "down"
    }
  }
}
```

### 返回结果

普通文字滚动动作回执。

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

比较页面内容是否改变。

### 常见问题

可选 by、val 用来指定容器；未指定时选择页面首个可滚动区域，嵌套列表可能选错。


## 等待页面控件出现 `wait_for`

等待页面准备好再操作，替代固定等待几秒后盲点。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| by | 字符串 | 是 | — | 选择器类型(单条件):文本 text\|textContains\|textStartsWith\|textEndsWith\|textMatches;描述 desc\|descContains\|descEndsWith\|descMatches;i… |
| val | 字符串 | 是 | — | 选择器的值 |
| timeout_ms | 数字 | 否 | 5000 | 超时毫秒,默认 5000 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "wait_for",
    {'device_id': '你的设备ID',
     'by': 'textContains',
     'val': '搜索',
     'timeout_ms': 8000}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("wait_for", {
  "device_id": "你的设备ID",
  "by": "textContains",
  "val": "搜索",
  "timeout_ms": 8000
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
    "name": "wait_for",
    "arguments": {
      "device_id": "你的设备ID",
      "by": "textContains",
      "val": "搜索",
      "timeout_ms": 8000
    }
  }
}
```

### 返回结果

文本内 JSON，found 表示是否出现，找到时含 cx、cy、text、desc、id。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"found\": true, \"cx\": 0.5, \"cy\": 0.12, \"text\": \"搜索\", \"desc\": \"\", \"id\": \"示例控件ID\"}"
    }
  ]
}
```

### 怎么确认成功

先检查 found，再决定下一步；found=false 不应继续按成功路径点按。

### 常见问题

客户端超时应大于 timeout_ms 加额外查询开销。


## 展开折叠控件 `ui_expand`

对支持展开动作的控件执行展开。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| by | 字符串 | 是 | — | 选择器类型(单条件):文本 text\|textContains\|textStartsWith\|textEndsWith\|textMatches;描述 desc\|descContains\|descEndsWith\|descMatches;i… |
| val | 字符串 | 是 | — | 选择器的值 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ui_expand",
    {'device_id': '你的设备ID', 'by': 'text', 'val': '更多'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_expand", {
  "device_id": "你的设备ID",
  "by": "text",
  "val": "更多"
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
    "name": "ui_expand",
    "arguments": {
      "device_id": "你的设备ID",
      "by": "text",
      "val": "更多"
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

检查子项或隐藏内容是否出现。

### 常见问题

只适用于支持 ACTION_EXPAND 的控件；普通“更多”按钮可能需要 ui_tap。


## 折叠控件 `ui_collapse`

对支持折叠动作的控件收起内容。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| by | 字符串 | 是 | — | 选择器类型(单条件):文本 text\|textContains\|textStartsWith\|textEndsWith\|textMatches;描述 desc\|descContains\|descEndsWith\|descMatches;i… |
| val | 字符串 | 是 | — | 选择器的值 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ui_collapse",
    {'device_id': '你的设备ID', 'by': 'text', 'val': '更多'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_collapse", {
  "device_id": "你的设备ID",
  "by": "text",
  "val": "更多"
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
    "name": "ui_collapse",
    "arguments": {
      "device_id": "你的设备ID",
      "by": "text",
      "val": "更多"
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

检查展开的子项是否收起。

### 常见问题

控件不支持 ACTION_COLLAPSE 时会失败，不能当作任意关闭弹窗工具。


## 设置文字选区 `ui_set_selection`

选中当前输入框前两个字符，便于复制、剪切等操作。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| start | 数字 | 是 | — | 选区起始字符下标 |
| end | 数字 | 是 | — | 选区结束字符下标 |
| by | 字符串 | 否 | — | 可选:选择器类型,同 ui_tap(留空=焦点框) |
| val | 字符串 | 否 | — | 可选:选择器的值 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "ui_set_selection",
    {'device_id': '你的设备ID', 'start': 0, 'end': 2}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_set_selection", {
  "device_id": "你的设备ID",
  "start": 0,
  "end": 2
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
    "name": "ui_set_selection",
    "arguments": {
      "device_id": "你的设备ID",
      "start": 0,
      "end": 2
    }
  }
}
```

### 返回结果

普通文字：已下发设选区。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "已下发设选区"
    }
  ]
}
```

### 怎么确认成功

继续 get_clipboard 或截图核对后续复制结果。

### 常见问题

start/end 是字符下标；可选 by/val 指定输入框，留空作用于当前焦点。


## 复制输入框选区 `ui_copy`

把当前输入框已选中的文本复制到手机剪贴板。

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
    "ui_copy",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_copy", {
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
    "name": "ui_copy",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

普通文字复制动作回执。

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

调用 get_clipboard 读取结果。

### 常见问题

先用 ui_set_selection 选中内容；没有选区时可能没有可复制文字。


## 剪切输入框选区 `ui_cut`

剪切当前输入框选中的文字并放入剪贴板。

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
    "ui_cut",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ui_cut", {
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
    "name": "ui_cut",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

普通文字剪切动作回执。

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

核对输入框文字被移除、剪贴板包含选中文字。

### 常见问题

会修改输入框内容；先确认选区正确。
