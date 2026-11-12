package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"autogov1/v2/adapters/agentws"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

// LocalInvoker 与外部 MCP 复用相同工具、授权、控制会话及审计中间件。
// 仅供服务端装配后的内部 AI 使用，不创建绕过授权的第二套执行器。
type LocalInvoker struct {
	handlers map[string]mcpserver.ToolHandlerFunc
}

func NewLocalInvoker(h *hub.Hub, toolset string) *LocalInvoker {
	invoker := &LocalInvoker{handlers: map[string]mcpserver.ToolHandlerFunc{}}
	registerTools(func(tool mcp.Tool, handler mcpserver.ToolHandlerFunc) {
		invoker.handlers[tool.Name] = authMiddleware(capabilityMiddleware(h)(controlMiddleware(h)(handler)))
	}, h, wantedGroups(toolset))
	return invoker
}

func (i *LocalInvoker) Call(ctx context.Context, name string, args map[string]any) (result *mcp.CallToolResult, err error) {
	defer func() {
		if recover() != nil {
			result = nil
			err = fmt.Errorf("%w: 内部工具执行异常", hub.ErrExecutionUnknown)
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	handler, ok := i.handlers[name]
	if !ok {
		return mcp.NewToolResultError("工具不存在或未在当前工具集中启用"), nil
	}
	body, err := json.Marshal(args)
	if err != nil || len(body) > 1<<20 {
		return mcp.NewToolResultError("工具参数无效或超过限制"), nil
	}
	request := mcp.CallToolRequest{}
	request.Params.Name = name
	request.Params.Arguments = args
	return handler(ctx, request)
}
