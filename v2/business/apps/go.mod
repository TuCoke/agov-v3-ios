module autogov1/v2/business/apps

go 1.24.2

// ★★★ 这就是"业务不污染框架"的墙 ★★★
// 这里【只】依赖 MCP 客户端。【没有】 require autogov1/agent、也【没有】 autogov1/server。
// 所以在 biz/ 里写 `import "autogov1/agent/motion"` 之类 —— go build 直接报错(模块不存在)。
// 业务想"渗进"框架内部,编译期就被物理挡死。业务只能经 MCP(HTTP)驱动框架。
require github.com/mark3labs/mcp-go v0.48.0

require (
	github.com/google/jsonschema-go v0.4.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/spf13/cast v1.7.1 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
)
