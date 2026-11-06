# 扩展入口

新增设备命令：实现设备能力，注册 Agent 命令和回执，登记权限，再由 `capability/definitions` 提供参数契约。不能只加一个前端按钮并直接透传。

新增内部函数：调用 `adapters/functions.Register`，提供能力定义、JSON Schema 和执行函数。它与第三方工具共用授权、幂等、操作历史和未知结果语义。

新增第三方 HTTP/MCP：在受控工具配置中声明租户、固定端点、能力版本、目标连接和凭据引用。不能让模型传入任意服务端地址或凭据。达到条件后调用工具使用流程的条件、参数绑定和 `调用工具` 步骤。

新增模型协议：实现 `core/ai.ModelClient`，在启动装配时注册工厂。HTTP 协议放在 `adapters/models`，不能重新把厂商请求写进核心决策循环。

新增业务：使用业务包注册模板，保持流程内核不依赖业务平台。实际业务成功的证据、验证规则与补偿动作需要独立定义，不能把模型声称完成作为唯一依据。

新增平台只读 JS 模板：在 business/scripts/templates 增加 manifest.json 与 main.mjs，使用 jsrunner 注入的 tools.call，复用现有队列和 Session；无需为每个模板修改调度器或启动新服务。接口、预算与部署要求见 [内置 JS 模板插件](builtin-js-templates.md)。
