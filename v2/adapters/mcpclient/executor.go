// Package mcpclient 实现已配置工具的执行，不接受调用参数覆盖端点。
package mcpclient

import (
	"autogov1/v2/core/integration"
	"autogov1/v2/core/operation"
	"context"
	"encoding/json"
	"fmt"
	mcpclient "github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"net/http"
)

type Resolver func(context.Context, string, string, string) (string, error)

func Executor(t integration.Tool, client *http.Client, resolve Resolver) operation.Executor {
	return func(ctx context.Context, _ operation.Principal, input json.RawMessage) (json.RawMessage, error) {
		credential, credentialErr := resolve(ctx, t.TenantID, t.CredentialRef, t.CredentialEnv)
		if credentialErr != nil {
			return nil, fmt.Errorf("%w: 凭据不可用", operation.ErrNotExecuted)
		}
		headers := map[string]string{}
		if credential != "" {
			headers["Authorization"] = "Bearer " + credential
		}
		c, err := mcpclient.NewStreamableHttpClient(t.Endpoint, transport.WithHTTPBasicClient(client), transport.WithHTTPHeaders(headers))
		if err != nil {
			return nil, err
		}
		defer c.Close()
		if err := c.Start(ctx); err != nil {
			return nil, err
		}
		_, err = c.Initialize(ctx, mcp.InitializeRequest{Params: mcp.InitializeParams{ProtocolVersion: mcp.LATEST_PROTOCOL_VERSION, ClientInfo: mcp.Implementation{Name: "autogov-integrations", Version: "2"}}})
		if err != nil {
			return nil, err
		}
		var args map[string]any
		if err := json.Unmarshal(input, &args); err != nil {
			return nil, err
		}
		var request mcp.CallToolRequest
		request.Params.Name = t.RemoteTool
		request.Params.Arguments = args
		result, err := c.CallTool(ctx, request)
		if err != nil {
			return nil, err
		}
		if result.IsError {
			return nil, fmt.Errorf("远端工具返回失败")
		}
		return json.Marshal(result)
	}
}
