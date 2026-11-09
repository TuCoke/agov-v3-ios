"""外部 MCP 文档示例客户端；导入不会连接服务或操作设备。"""
import itertools
import json
import os
import urllib.error
import urllib.request


class ToolError(RuntimeError):
    """保留原始工具结果，便于读取失败操作的 operation.id 并核对。"""
    def __init__(self, result):
        self.result = result
        super().__init__(MCPClient.text(result) or "MCP 工具调用失败")


class MCPClient:
    def __init__(self, url, token, timeout=200):
        self.url, self.token, self.timeout = url, token, timeout
        self.protocol = None
        self.ids = itertools.count(1)

    @classmethod
    def from_env(cls):
        return cls(
            os.environ.get("AGOV_MCP_URL", "https://frpc.api-y.cn/mcp"),
            os.environ["AGOV_TOKEN"],
        )

    def rpc(self, method, params=None, *, notification=False, timeout=None):
        rid = None if notification else next(self.ids)
        body = {"jsonrpc": "2.0", "method": method}
        if not notification:
            body["id"] = rid
        if params is not None:
            body["params"] = params
        headers = {
            "Authorization": "Bearer " + self.token,
            "Content-Type": "application/json",
            "Accept": "application/json, text/event-stream",
        }
        if self.protocol:
            headers["MCP-Protocol-Version"] = self.protocol
        request = urllib.request.Request(
            self.url, data=json.dumps(body).encode("utf-8"),
            headers=headers, method="POST",
        )
        try:
            with urllib.request.urlopen(request, timeout=timeout or self.timeout) as response:
                if notification:
                    return None
                if response.headers.get_content_type() == "text/event-stream":
                    data, message = [], None
                    for raw_line in response:
                        line = raw_line.decode("utf-8").rstrip("\r\n")
                        if line.startswith("data:"):
                            value = line[5:]
                            data.append(value[1:] if value.startswith(" ") else value)
                        elif not line and data:
                            event = json.loads("\n".join(data))
                            data = []
                            if event.get("id") == rid:
                                message = event
                                break
                    if message is None:
                        raise RuntimeError("未收到匹配响应；写操作不可直接重发")
                else:
                    message = json.load(response)
        except urllib.error.HTTPError as error:
            raise RuntimeError(f"MCP HTTP {error.code}，请检查认证或服务状态") from None
        if message.get("id") != rid:
            raise RuntimeError("MCP 响应 id 不匹配")
        if "error" in message:
            raise RuntimeError("MCP 协议错误：" + json.dumps(message["error"], ensure_ascii=False))
        return message["result"]

    def initialize(self):
        result = self.rpc("initialize", {
            "protocolVersion": "2025-03-26", "capabilities": {},
            "clientInfo": {"name": "mcp-manual-example", "version": "1.0.0"},
        })
        self.protocol = result["protocolVersion"]
        if self.protocol != "2025-03-26":
            raise RuntimeError("未协商到示例支持的协议版本")
        self.rpc("notifications/initialized", notification=True)
        return result

    def list_tools(self):
        tools, params = [], {}
        while True:
            result = self.rpc("tools/list", params)
            tools.extend(result.get("tools", []))
            cursor = result.get("nextCursor")
            if not cursor:
                return tools
            params = {"cursor": cursor}

    def call(self, name, arguments=None, *, timeout=None):
        # 不自动添加设备 ID，不自动重试，避免给通用工具误传参数或重复副作用。
        result = self.rpc("tools/call", {
            "name": name, "arguments": arguments or {},
        }, timeout=timeout)
        if result.get("isError"):
            raise ToolError(result)
        return result

    @staticmethod
    def text(result):
        return "\n".join(
            item.get("text", "") for item in result.get("content", [])
            if item.get("type") == "text"
        )

    @staticmethod
    def text_json(result):
        # 仅对文档明确说明“文本中的 JSON”的结果使用。
        return json.loads(MCPClient.text(result))
