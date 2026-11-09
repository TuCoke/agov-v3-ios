# 开始使用

这一页只做两件事：找到你的手机，把手机截图保存到电脑。可以在 Python 和 JavaScript 标签之间切换；同一页和其他工具页会沿用所选语言。

## 1. 准备三样东西

| 要准备的东西 | 从哪里取得 |
| --- | --- |
| 服务地址 | 例如 https://frpc.api-y.cn/mcp，也可以是你自己的部署域名 |
| Token | 当前平台签发的有效卡密，或有权限的有效登录会话凭证 |
| 在线手机 | 在控制台确认手机已连接，并且当前身份有权访问 |

Token 是访问接口的凭证，不是账号密码或设备 ID。不要把真实值写入脚本仓库。账号密码登录的程序可保留登录响应的 Cookie；接口不会在登录 JSON 中返回 token 字段，认证细节见 [进阶参考](advanced.md)。

## 2. 准备示例客户端

<!-- mcp-language -->
<!-- python -->
电脑需要 Python 3，只使用标准库，不需要安装额外 Python 包。

新建一个文件夹，例如 mcp-demo，将本页末尾 Python 标签中的完整代码保存为 **mcp_client.py**。仓库中的同一份示例位于 v2/docs/contracts/mcp/examples/mcp_client.py。
<!-- javascript -->
电脑需要 **Node.js 20 或更新版本**，使用内置 fetch，不需要 npm install。

新建一个文件夹，例如 mcp-demo，将本页末尾 JavaScript 标签中的完整代码保存为 **mcp_client.mjs**。仓库中的同一份示例位于 v2/docs/contracts/mcp/examples/mcp_client.mjs。

后面的示例保存为 .mjs 文件，用 node 执行。它们是电脑或服务端运行的外部 MCP 客户端，不是浏览器直接运行的脚本，也不是平台内置工作流。
<!-- /mcp-language -->

导入客户端文件不会连接服务。把后面的示例文件和客户端放在同一个文件夹，再在该文件夹打开终端。

## 3. 设置服务地址和 Token

两种语言使用相同的环境变量。

Windows PowerShell：

```powershell
$env:AGOV_MCP_URL = "https://frpc.api-y.cn/mcp"
$env:AGOV_TOKEN = "替换为你的有效Token"
```

Linux / macOS：

```bash
export AGOV_MCP_URL='https://frpc.api-y.cn/mcp'
export AGOV_TOKEN='替换为你的有效Token'
```

这些变量只对当前终端及其启动的程序生效。所有示例先使用全量 /mcp，熟悉后再按进阶说明选择精简工具组。

## 4. 找到你的手机

<!-- mcp-language -->
<!-- python -->
新建 list_devices.py：

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
devices = client.text_json(client.call("list_devices"))

for device in devices:
    print(device["id"], device.get("name", ""), device.get("model", ""))
```

运行：

```bash
python list_devices.py
```
<!-- javascript -->
新建 list_devices.mjs：

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const devices = client.textJSON(await client.call("list_devices"));

for (const device of devices) {
  console.log(device.id, device.name ?? "", device.model ?? "");
}
```

运行：

```bash
node list_devices.mjs
```
<!-- /mcp-language -->

程序会列出设备 ID、名称和型号。复制目标手机的 ID，后续不要填整行文字或账号。

**列表为空怎么办？** 先确认控制台中手机在线，再确认 Token 对应身份有权访问。接口只列出当前身份可见的在线设备。

## 5. 截图保存到电脑

把代码中的“你的设备ID”替换为上一步选定的 ID：

<!-- mcp-language -->
<!-- python -->
新建 screenshot.py：

```python
import base64
from pathlib import Path
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
device_id = "你的设备ID"
result = client.call("screenshot", {"device_id": device_id})

image = next(item for item in result["content"] if item.get("type") == "image")
if image["mimeType"] != "image/jpeg":
    raise RuntimeError("截图格式变化，请按 mimeType 选择文件后缀")
Path("screen.jpg").write_bytes(base64.b64decode(image["data"], validate=True))
print("截图已保存为 screen.jpg")
```

```bash
python screenshot.py
```
<!-- javascript -->
新建 screenshot.mjs：

```javascript
import { writeFile } from "node:fs/promises";
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const deviceId = "你的设备ID";
const result = await client.call("screenshot", { device_id: deviceId });

const image = result.content.find(item => item.type === "image");
if (!image || image.mimeType !== "image/jpeg") {
  throw new Error("截图格式变化，请按 mimeType 选择文件后缀");
}
await writeFile("screen.jpg", Buffer.from(image.data, "base64"));
console.log("截图已保存为 screen.jpg");
```

```bash
node screenshot.mjs
```
<!-- /mcp-language -->

打开同一文件夹里的 screen.jpg。看到当前手机画面，说明认证、设备选择和截图链路已连通。

## 6. 再试一个明确的动作

确认当前页面可以返回桌面，再执行 HOME 示例。它会改变手机前台页面。

<!-- mcp-language -->
<!-- python -->
保存为 home.py：

```python
from mcp_client import MCPClient

client = MCPClient.from_env()
client.initialize()
result = client.call("press_key", {"device_id": "你的设备ID", "key": 3})
print(client.text(result))
```

```bash
python home.py
```
<!-- javascript -->
保存为 home.mjs：

```javascript
import { MCPClient } from "./mcp_client.mjs";

const client = MCPClient.fromEnv();
await client.initialize();
const result = await client.call("press_key", {
  device_id: "你的设备ID",
  key: 3,
});
console.log(client.text(result));
```

```bash
node home.mjs
```
<!-- /mcp-language -->

执行后再截图，确认手机回到桌面。接下来查阅 [点击与滑动](motion.md)、[文字输入](input.md) 或 [页面控件](ui.md)。

## 7. 手册示例怎么使用

每个工具都提供可切换的 Python / JavaScript 调用示例，同时保留完整 JSON-RPC 请求。JavaScript 示例使用 Node.js 和 await；同一台手机的动作逐条等待，不用 Promise.all 并发抢屏。

含“替换为”“你的设备ID”等文字的是占位符，必须替换。example.com 只表达参数格式，不保证那里有图片、APK 或业务接口。

客户端只处理认证、协议和结果解析，不自动重试。设备结果未知或客户端超时时，先按 [常见问题](troubleshooting.md) 核对，不要重复发起同一个副作用。

## 示例客户端完整代码

选择需要的语言，只保存对应文件即可。

<!-- mcp-language -->
<!-- python -->
保存为 **mcp_client.py**：

<!-- mcp-client -->
<!-- javascript -->
保存为 **mcp_client.mjs**：

<!-- mcp-client-js -->
<!-- /mcp-language -->
