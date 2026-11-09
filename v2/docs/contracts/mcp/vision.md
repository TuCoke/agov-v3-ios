# 图像与文字识别

通过文字、图片、颜色或视觉模型寻找目标。

先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。

本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。

## 读取屏幕文字 `ocr`

识别截图中的文字，不要求应用提供可访问的控件树。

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
    "ocr",
    {'device_id': '你的设备ID'}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("ocr", {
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
    "name": "ocr",
    "arguments": {
      "device_id": "你的设备ID"
    }
  }
}
```

### 返回结果

文本内文字块数组，含 text、score、cx、cy、x、y、w、h。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "[{\"text\": \"搜索\", \"score\": 0.98, \"cx\": 0.5, \"cy\": 0.12, \"x\": 0.4, \"y\": 0.1, \"w\": 0.2, \"h\": 0.04}]"
    }
  ]
}
```

### 怎么确认成功

根据文字和置信度筛选目标，cx/cy 可用于点击。

### 常见问题

OCR 会受字号、遮挡和图片清晰度影响，读到文字不代表业务完成。


## 查找屏幕上的文字 `find_text`

只定位屏幕上的“搜索”；确认目标后可显式改 tap=true 点击。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| val | 字符串 | 是 | — | 要找的文字 |
| tap | 布尔值 | 否 | true | 命中是否点击,默认 true |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "find_text",
    {'device_id': '你的设备ID', 'val': '搜索', 'tap': False}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("find_text", {
  "device_id": "你的设备ID",
  "val": "搜索",
  "tap": false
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
    "name": "find_text",
    "arguments": {
      "device_id": "你的设备ID",
      "val": "搜索",
      "tap": false
    }
  }
}
```

### 返回结果

找到时文本内 JSON 含 found、cx、cy、text；未找到可能作为工具错误返回。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"found\": true, \"cx\": 0.5, \"cy\": 0.12, \"text\": \"搜索\"}"
    }
  ]
}
```

### 怎么确认成功

先看 isError，再看 found，不要假定所有未找到都以成功返回 false。

### 常见问题

默认 tap=true，单纯查询务必显式传 false。


## 按模板图片找图 `find_image`

在指定屏幕区域定位图标，例如没有文字的按钮。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| template | 字符串 | 是 | — | 模板图片 base64(PNG/JPEG/GIF 都可) |
| thresh | 数字 | 否 | 0.7 | 置信阈值 0..1,默认 0.7 |
| tap | 布尔值 | 否 | false | 命中是否点击,默认 false |
| x1 | 数字 | 否 | — | 区域左边界 0..1 |
| y1 | 数字 | 否 | — | 区域上边界 0..1 |
| x2 | 数字 | 否 | — | 区域右边界 0..1 |
| y2 | 数字 | 否 | — | 区域下边界 0..1 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "find_image",
    {'device_id': '你的设备ID',
     'template': '替换为模板图片Base64',
     'thresh': 0.8,
     'tap': False,
     'x1': 0.1,
     'y1': 0.1,
     'x2': 0.9,
     'y2': 0.5}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("find_image", {
  "device_id": "你的设备ID",
  "template": "替换为模板图片Base64",
  "thresh": 0.8,
  "tap": false,
  "x1": 0.1,
  "y1": 0.1,
  "x2": 0.9,
  "y2": 0.5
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
    "name": "find_image",
    "arguments": {
      "device_id": "你的设备ID",
      "template": "替换为模板图片Base64",
      "thresh": 0.8,
      "tap": false,
      "x1": 0.1,
      "y1": 0.1,
      "x2": 0.9,
      "y2": 0.5
    }
  }
}
```

### 返回结果

文本内 JSON 含 found、cx、cy、score。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"found\": true, \"cx\": 0.5, \"cy\": 0.2, \"score\": 0.91}"
    }
  ]
}
```

### 怎么确认成功

检查 found 和 score，再决定是否点击。

### 常见问题

Base64 是模板图片内容，不是文件路径；模板应裁到目标本体。


## 查找某种颜色 `find_color`

在当前画面中寻找符合条件的颜色位置。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| color | 字符串 | 是 | — | 颜色串,如 FF0000 或 FF0000-101010 |
| sim | 数字 | 否 | 0.9 | 相似度 0.1..1,默认 0.9 |
| tap | 布尔值 | 否 | false | 命中是否点击,默认 false |
| dir | 数字 | 否 | 0 | 查找方向 0-3 |
| x1 | 数字 | 否 | — | 区域左上 x 归一化 0..1(默认 0=全屏) |
| x2 | 数字 | 否 | — | 区域右下 x 0..1(0=到边) |
| y1 | 数字 | 否 | — | 区域左上 y 0..1 |
| y2 | 数字 | 否 | — | 区域右下 y 0..1(0=到边) |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "find_color",
    {'device_id': '你的设备ID', 'color': 'FF0000', 'sim': 0.9, 'tap': False}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("find_color", {
  "device_id": "你的设备ID",
  "color": "FF0000",
  "sim": 0.9,
  "tap": false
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
    "name": "find_color",
    "arguments": {
      "device_id": "你的设备ID",
      "color": "FF0000",
      "sim": 0.9,
      "tap": false
    }
  }
}
```

### 返回结果

文本内 JSON 含 found、cx、cy。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"found\": true, \"cx\": 0.5, \"cy\": 0.5}"
    }
  ]
}
```

### 怎么确认成功

结合截图核对找到的位置是否属于目标元素。

### 常见问题

相同颜色可能出现很多处，使用 x1/y1/x2/y2 缩小范围。


## 按相对多点颜色找图案 `find_multi_colors`

寻找一个红色锚点及其右侧相对位置的绿色点，用于简单颜色图案定位。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| color | 字符串 | 是 | — | 锚色,dx,dy,色,… |
| sim | 数字 | 否 | 0.9 | 颜色相似度，通常 0.1～1。 |
| tap | 布尔值 | 否 | false | 是否命中后点击。查找文字和 watch 默认可能为 true，纯查询请明确传 false。 |
| dir | 数字 | 否 | 0 | 找色搜索方向，0～3。 |
| x1 | 数字 | 否 | — | 区域左上 x 归一化 0..1(默认 0=全屏) |
| x2 | 数字 | 否 | — | 区域右下 x 0..1(0=到边) |
| y1 | 数字 | 否 | — | 区域左上 y 0..1 |
| y2 | 数字 | 否 | — | 区域右下 y 0..1(0=到边) |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "find_multi_colors",
    {'device_id': '你的设备ID',
     'color': 'FF0000,10,0,00FF00',
     'sim': 0.9,
     'tap': False}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("find_multi_colors", {
  "device_id": "你的设备ID",
  "color": "FF0000,10,0,00FF00",
  "sim": 0.9,
  "tap": false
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
    "name": "find_multi_colors",
    "arguments": {
      "device_id": "你的设备ID",
      "color": "FF0000,10,0,00FF00",
      "sim": 0.9,
      "tap": false
    }
  }
}
```

### 返回结果

文本内 JSON 含 found、cx、cy。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"found\": true, \"cx\": 0.5, \"cy\": 0.5}"
    }
  ]
}
```

### 怎么确认成功

检查锚点实际落在预期图案上。

### 常见问题

字符串中的 dx/dy 是相对像素偏移，不是屏幕比例；页面缩放可能使图案条件失效。


## 判断指定点颜色 `cmp_color`

判断屏幕中央是否接近目标颜色。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| x | 数字 | 是 | — | 横向 0..1 |
| y | 数字 | 是 | — | 纵向 0..1 |
| color | 字符串 | 是 | — | 颜色串 |
| sim | 数字 | 否 | 0.9 | 相似度,默认 0.9 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "cmp_color",
    {'device_id': '你的设备ID', 'x': 0.5, 'y': 0.5, 'color': 'FF0000', 'sim': 0.9}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("cmp_color", {
  "device_id": "你的设备ID",
  "x": 0.5,
  "y": 0.5,
  "color": "FF0000",
  "sim": 0.9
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
    "name": "cmp_color",
    "arguments": {
      "device_id": "你的设备ID",
      "x": 0.5,
      "y": 0.5,
      "color": "FF0000",
      "sim": 0.9
    }
  }
}
```

### 返回结果

文本内 JSON 的 match 为布尔值。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"match\": true}"
    }
  ]
}
```

### 怎么确认成功

根据 match 分支处理，必要时再截图。

### 常见问题

坐标必须明确传入；颜色相似不证明这是目标页面。


## 读取指定点像素颜色 `pixel`

查询某个位置的实际颜色，用于辅助配置找色。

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
    "pixel",
    {'device_id': '你的设备ID', 'x': 0.5, 'y': 0.5}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("pixel", {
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
    "name": "pixel",
    "arguments": {
      "device_id": "你的设备ID",
      "x": 0.5,
      "y": 0.5
    }
  }
}
```

### 返回结果

文本内 JSON 包含 color、x、y；返回 x/y 是实际截图像素坐标。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"color\": \"FF0000\", \"x\": 540, \"y\": 1200}"
    }
  ]
}
```

### 怎么确认成功

读取 color 字符串；不要把返回的像素 x/y 原样当 tap 的比例坐标。

### 常见问题

传入 x/y 是比例，返回 x/y 是像素，单位不同。


## 统计区域颜色像素 `color_count`

统计区域内匹配颜色的像素，用于观察进度条等。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| color | 字符串 | 是 | — | 颜色串 |
| sim | 数字 | 否 | 0.9 | 相似度,默认 0.9 |
| x1 | 数字 | 否 | — | 区域左上 x 归一化 0..1(默认 0=全屏) |
| y1 | 数字 | 否 | — | 区域左上 y 0..1 |
| x2 | 数字 | 否 | — | 区域右下 x 0..1(0=到边) |
| y2 | 数字 | 否 | — | 区域右下 y 0..1(0=到边) |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "color_count",
    {'device_id': '你的设备ID',
     'color': 'FF0000',
     'sim': 0.9,
     'x1': 0.1,
     'y1': 0.1,
     'x2': 0.9,
     'y2': 0.5}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("color_count", {
  "device_id": "你的设备ID",
  "color": "FF0000",
  "sim": 0.9,
  "x1": 0.1,
  "y1": 0.1,
  "x2": 0.9,
  "y2": 0.5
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
    "name": "color_count",
    "arguments": {
      "device_id": "你的设备ID",
      "color": "FF0000",
      "sim": 0.9,
      "x1": 0.1,
      "y1": 0.1,
      "x2": 0.9,
      "y2": 0.5
    }
  }
}
```

### 返回结果

文本内 JSON 的 count 是命中像素数。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"count\": 120}"
    }
  ]
}
```

### 怎么确认成功

比较同一区域前后 count 的变化。

### 常见问题

count 是像素数量，不是百分比或目标控件数量。


## 识别画面中的物体 `yolo`

使用设备端目标检测模型查找可识别物体。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| thresh | 数字 | 否 | 0.25 | 置信阈值,默认 0.25 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "yolo",
    {'device_id': '你的设备ID', 'thresh': 0.25}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("yolo", {
  "device_id": "你的设备ID",
  "thresh": 0.25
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
    "name": "yolo",
    "arguments": {
      "device_id": "你的设备ID",
      "thresh": 0.25
    }
  }
}
```

### 返回结果

文本内检测框数组，含 label、score 和归一化位置。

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

筛选模型实际支持的类别并检查置信度。

### 常见问题

默认模型不是任意应用控件检测模型，不能保证识别某个 App 图标。


## 按描述视觉定位 `tap_by_vision`

控件树和固定识别都不方便时，由已配置的视觉模型定位目标。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| target | 字符串 | 是 | — | 要点击的目标描述,如:右上角的搜索图标 / 底部的“我的”标签 |
| tap | 布尔值 | 否 | true | 命中后是否点击,默认 true;false 则只返回坐标不点 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "tap_by_vision",
    {'device_id': '你的设备ID', 'target': '屏幕顶部的搜索按钮', 'tap': False}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("tap_by_vision", {
  "device_id": "你的设备ID",
  "target": "屏幕顶部的搜索按钮",
  "tap": false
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
    "name": "tap_by_vision",
    "arguments": {
      "device_id": "你的设备ID",
      "target": "屏幕顶部的搜索按钮",
      "tap": false
    }
  }
}
```

### 返回结果

普通文字：可能已定位、已定位并点击，或未找到；不是固定坐标 JSON。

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

先以 tap=false 检查定位描述，确需点击时才设 true 并截图核对。

### 常见问题

会调用当前身份配置的视觉模型，产生模型请求；描述要具体。


## 等待图标出现 `watch`

让手机自己循环找图，避免客户端反复传截图。

### 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- | --- |
| device_id | 字符串 | 是 | — | 目标手机 ID，从 list_devices 取得，不是型号或账号。 |
| templates | 字符串 | 是 | — | 模板数组 JSON，如 [{"sha1":"","b64":"iVBOR..."},{"sha1":"a1b2..."}] |
| tap | 布尔值 | 否 | true | 命中是否点击,默认 true |
| every_ms | 数字 | 否 | 200 | 每轮间隔毫秒,默认 200 |
| timeout_ms | 数字 | 否 | 300000 | 最长盯多久毫秒,默认 300000(5 分钟),上限 600000 |
| max_hits | 数字 | 否 | 1 | 命中几次后返回,默认 1 |
| cooldown_ms | 数字 | 否 | 3000 | 命中后冷却毫秒,默认 3000 |
| report_every_ms | 数字 | 否 | 0 | 进度心跳间隔毫秒,0=不回,默认 0 |
| thresh | 数字 | 否 | 0.68 | 置信阈值 0..1,默认 0.68 |
| x1 | 数字 | 否 | — | 区域左边界 0..1 |
| x2 | 数字 | 否 | — | 区域右边界 0..1 |
| y1 | 数字 | 否 | — | 区域上边界 0..1 |
| y2 | 数字 | 否 | — | 区域下边界 0..1 |

### Python 调用

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call(
    "watch",
    {'device_id': '你的设备ID',
     'templates': '[{"sha1": "", "b64": "替换为模板图片Base64"}]',
     'tap': False,
     'every_ms': 300,
     'timeout_ms': 10000,
     'max_hits': 1}
)
print(client.text(result))
```

### JavaScript 调用（Node.js）

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("watch", {
  "device_id": "你的设备ID",
  "templates": "[{\"sha1\": \"\", \"b64\": \"替换为模板图片Base64\"}]",
  "tap": false,
  "every_ms": 300,
  "timeout_ms": 10000,
  "max_hits": 1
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
    "name": "watch",
    "arguments": {
      "device_id": "你的设备ID",
      "templates": "[{\"sha1\": \"\", \"b64\": \"替换为模板图片Base64\"}]",
      "tap": false,
      "every_ms": 300,
      "timeout_ms": 10000,
      "max_hits": 1
    }
  }
}
```

### 返回结果

文本内 JSON 含 hit、坐标、匹配得分和尝试次数；超时未命中通常是正常 hit=false。

以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"hit\": false, \"tries\": 20, \"best\": 0.4}"
    }
  ]
}
```

### 怎么确认成功

先检查 hit；tap=false 只观察，tap=true 命中后会点击。

### 常见问题

templates 必须是包含对象数组的 JSON 字符串；默认 tap=true；客户端超时要覆盖设备等待时长。

- 工具属于 URL 的 device 组；本手册把它放在“识别”分类仅为方便查找。
- 最长设备等待 600000ms；MCP 等待还包含缓冲，不要用默认短 HTTP 超时。
