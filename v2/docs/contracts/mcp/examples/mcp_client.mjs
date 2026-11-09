// 外部 MCP 文档示例客户端，适用于 Node.js 20+。
// 导入此文件不会连接服务或操作设备；所有副作用都由调用方显式发起。
const resultText = result => (result.content ?? [])
  .filter(item => item.type === 'text')
  .map(item => item.text ?? '')
  .join('\n');

export class ToolError extends Error {
  constructor(result) {
    super(resultText(result) || 'MCP 工具调用失败');
    this.name = 'ToolError';
    // 保留原始结果，调用方可读取失败操作的 operation.id 后核对。
    this.result = result;
  }
}

export class MCPClient {
  constructor(url, token, { timeoutMs = 200_000 } = {}) {
    if (!token) throw new Error('请设置 AGOV_TOKEN');
    this.url = url;
    this.token = token;
    this.timeoutMs = timeoutMs;
    this.protocol = null;
    this.sequence = 0;
  }

  static fromEnv() {
    return new MCPClient(
      process.env.AGOV_MCP_URL || 'https://frpc.api-y.cn/mcp',
      process.env.AGOV_TOKEN,
    );
  }

  async rpc(method, params, { notification = false, timeoutMs = this.timeoutMs } = {}) {
    const id = notification ? undefined : ++this.sequence;
    const body = { jsonrpc: '2.0', method };
    if (!notification) body.id = id;
    if (params !== undefined) body.params = params;
    const headers = {
      Authorization: `Bearer ${this.token}`,
      'Content-Type': 'application/json',
      Accept: 'application/json, text/event-stream',
    };
    if (this.protocol) headers['MCP-Protocol-Version'] = this.protocol;
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), timeoutMs);
    try {
      const response = await fetch(this.url, {
        method: 'POST', headers, body: JSON.stringify(body), signal: controller.signal,
      });
      if (!response.ok) {
        await response.body?.cancel();
        throw new Error(`MCP HTTP ${response.status}，请检查认证或服务状态`);
      }
      if (notification) {
        await response.body?.cancel();
        return null;
      }
      const contentType = response.headers.get('content-type') ?? '';
      const message = contentType.toLowerCase().includes('text/event-stream')
        ? await this.readSSE(response, id)
        : await response.json();
      if (message.id !== id) throw new Error('MCP 响应 id 不匹配');
      if (message.error) throw new Error(`MCP 协议错误：${JSON.stringify(message.error)}`);
      return message.result;
    } catch (error) {
      if (controller.signal.aborted) {
        throw new Error('MCP 请求超时；写操作可能已执行，请先核对，不要直接重发');
      }
      throw error;
    } finally {
      clearTimeout(timer);
    }
  }

  async readSSE(response, id) {
    if (!response.body) throw new Error('MCP SSE 响应体为空');
    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';
    let data = [];
    try {
      while (true) {
        const { value, done } = await reader.read();
        buffer += decoder.decode(value, { stream: !done });
        let boundary;
        while ((boundary = buffer.indexOf('\n')) >= 0) {
          const line = buffer.slice(0, boundary).replace(/\r$/, '');
          buffer = buffer.slice(boundary + 1);
          if (line.startsWith('data:')) {
            const text = line.slice(5);
            data.push(text.startsWith(' ') ? text.slice(1) : text);
          } else if (!line && data.length) {
            const message = JSON.parse(data.join('\n'));
            data = [];
            if (message.id === id) return message;
          }
        }
        if (done) break;
      }
      throw new Error('未收到匹配响应；写操作不可直接重发');
    } finally {
      // 收到目标结果后关闭流，避免完成的请求继续占用连接。
      try { await reader.cancel(); } catch { /* 已关闭或超时的流无需再次处理。 */ }
      reader.releaseLock();
    }
  }

  async initialize() {
    const result = await this.rpc('initialize', {
      protocolVersion: '2025-03-26', capabilities: {},
      clientInfo: { name: 'mcp-manual-example-js', version: '1.0.0' },
    });
    this.protocol = result.protocolVersion;
    if (this.protocol !== '2025-03-26') throw new Error('未协商到示例支持的协议版本');
    await this.rpc('notifications/initialized', undefined, { notification: true });
    return result;
  }

  async listTools() {
    const tools = [];
    let params = {};
    while (true) {
      const result = await this.rpc('tools/list', params);
      tools.push(...(result.tools ?? []));
      if (!result.nextCursor) return tools;
      params = { cursor: result.nextCursor };
    }
  }

  async call(name, args = {}, options = {}) {
    // 不自动补设备 ID，也不自动重试副作用。
    const result = await this.rpc('tools/call', { name, arguments: args }, options);
    if (result.isError) throw new ToolError(result);
    return result;
  }

  text(result) { return resultText(result); }

  // 仅对工具页明确说明“文本中的 JSON”的返回值使用。
  textJSON(result) { return JSON.parse(resultText(result)); }
}
