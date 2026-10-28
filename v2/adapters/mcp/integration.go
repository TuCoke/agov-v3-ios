package mcp

import (
	"context"
	"encoding/json"

	"autogov1/v2/core/operation"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

// IntegrationCall 由应用装配注入，MCP 不直接访问凭据或第三方端点。
var IntegrationCall func(context.Context, operation.Request) (operation.Result, error)
var IntegrationList func(context.Context) (any, error)
var IntegrationGet func(context.Context, string) (any, error)

func registerIntegrationTools(add func(mcp.Tool, mcpserver.ToolHandlerFunc)) {
	add(mcp.NewTool("list_capabilities", mcp.WithDescription("列出当前身份可调用的内部函数、第三方API和外部MCP能力及输入约束。")), func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if IntegrationList == nil {
			return mcp.NewToolResultError("工具服务未就绪"), nil
		}
		out, err := IntegrationList(ctx)
		if err != nil {
			return mcp.NewToolResultError("无权读取能力"), nil
		}
		return mcp.NewToolResultJSON(out)
	})
	add(mcp.NewTool("invoke_tool", mcp.WithDescription("调用已配置的工具。target_kind和target_id必须来自能力列表；同一次请求重试复用幂等键。结果unknown时应核对，不要再次创建操作。"),
		mcp.WithString("capability", mcp.Required()), mcp.WithString("target_kind", mcp.Required()), mcp.WithString("target_id", mcp.Required()), mcp.WithObject("input"), mcp.WithString("idempotency_key")), func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if IntegrationCall == nil {
			return mcp.NewToolResultError("工具服务未就绪"), nil
		}
		args := r.GetArguments()
		input := args["input"]
		if input == nil {
			input = map[string]any{}
		}
		body, err := json.Marshal(input)
		if err != nil {
			return mcp.NewToolResultError("工具参数无效"), nil
		}
		result, err := IntegrationCall(ctx, operation.Request{Capability: r.GetString("capability", ""), Target: operation.Target{Kind: r.GetString("target_kind", ""), ID: r.GetString("target_id", "")}, Input: body, IdempotencyKey: r.GetString("idempotency_key", "")})
		if err != nil && result.Operation.ID == "" {
			return mcp.NewToolResultError("调用被拒绝或无法提交，请检查权限、参数及幂等键"), nil
		}
		out, jsonErr := mcp.NewToolResultJSON(result)
		if jsonErr != nil {
			return nil, jsonErr
		}
		if err != nil || result.Operation.State == operation.Failed || result.Operation.State == operation.Unknown {
			out.IsError = true
		}
		return out, nil
	})
	add(mcp.NewTool("get_operation", mcp.WithDescription("查询工具操作的持久状态；unknown表示副作用未确认，不能当作没有执行。"), mcp.WithString("operation_id", mcp.Required())), func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if IntegrationGet == nil {
			return mcp.NewToolResultError("工具服务未就绪"), nil
		}
		out, err := IntegrationGet(ctx, r.GetString("operation_id", ""))
		if err != nil {
			return mcp.NewToolResultError("操作不存在或无权访问"), nil
		}
		return mcp.NewToolResultJSON(out)
	})
}
