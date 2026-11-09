# 返回值怎么读

同样一次 MCP 调用，不同工具可能返回文字、JSON 文本或图片。先看工具页的“返回结果”，再选择读取方式。

## 普通文字

例如 current_app 的设备实现返回普通包名文本：

<!-- mcp-language -->
<!-- python -->
```python
result = client.call("current_app", {"device_id": device_id})
package = client.text(result).strip()
print(package)
```
<!-- javascript -->
```javascript
const result = await client.call("current_app", { device_id: deviceId });
const packageName = client.text(result).trim();
console.log(packageName);
```
<!-- /mcp-language -->

示例输出 com.android.settings。不要对它调用 json.loads，也不要读取不存在的 package 属性。

## 文本里的 JSON

设备列表、文件信息等把 JSON 放在 text 内容里：

```json
{
  "content": [
    {"type": "text", "text": "[{\"id\":\"你的设备ID\"}]"}
  ]
}
```

先取文本，再解析 JSON。示例客户端已经提供 text_json：

<!-- mcp-language -->
<!-- python -->
```python
devices = client.text_json(client.call("list_devices"))
for device in devices:
    print(device["id"])
```
<!-- javascript -->
```javascript
const devices = client.textJSON(await client.call("list_devices"));
for (const device of devices) {
  console.log(device.id);
}
```
<!-- /mcp-language -->

observe 和 list_apps 在某些情况下会附加说明文字。此时先用 client.text 查看完整内容，不能把“JSON + 说明”整段直接解析。

## 图片

截图返回的是图片内容块：

```json
{
  "content": [
    {"type": "text", "text": "当前屏幕"},
    {"type": "image", "mimeType": "image/jpeg", "data": "图片Base64"}
  ]
}
```

遍历 content 找 type=image，解码 data。不要假设第一个内容块一定是图片，也不要把整段 JSON 当作 Base64。

## 调用出错

需要检查三层：HTTP 状态、JSON-RPC 顶层 error、工具结果 isError。HTTP 200 不等于手机操作成功。示例客户端会分别抛出异常；工具错误保留原始 result：

<!-- mcp-language -->
<!-- python -->
```python
from mcp_client import ToolError

try:
    result = client.call("input_text", {
        "device_id": device_id,
        "text": "杭州天气",
    })
except ToolError as error:
    print(str(error))
    # 原始内容保存在 error.result；没有自动重发。
```
<!-- javascript -->
```javascript
import { ToolError } from "./mcp_client.mjs";

try {
  const result = await client.call("input_text", {
    device_id: deviceId,
    text: "杭州天气",
  });
  console.log(client.text(result));
} catch (error) {
  if (!(error instanceof ToolError)) throw error;
  console.log(error.message);
  // 原始内容保存在 error.result；没有自动重发。
}
```
<!-- /mcp-language -->

某些找图或找字工具未找到时返回 isError=true，某些返回 found=false。应先判断工具错误，再按该工具的返回说明读取 found 或 hit。

## 动作返回成功，但页面没变化

动作回执不是业务验收。例如点击成功不保证按钮响应、应用加载完成或发布成功。调用 screenshot、current_app、wait_for 等检查真实效果，再决定下一步。

## 通用能力的 operation.id

invoke_tool 的 JSON 文本中含 operation.id，用于 get_operation；JSON-RPC id 只用于匹配请求响应。两者不能互换。

get_operation 返回持久状态，不代表所有直接设备工具都产生可查询的 operation.id。直接 tap、swipe 后不能拿请求 id 查询它们。
