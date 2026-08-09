package brain

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// ToolBridge 把"脑"和 MCP 隔开:感知 + 执行动作。
//
// 这里没有"把工具定义交给模型"这一说了 —— 模型看不到 MCP 工具,它按文本协议给动作名,
// 由 actproto 映射到工具。MCP 工具本身一个没少,只是不再进模型的上下文。
type ToolBridge interface {
	Perceive(ctx context.Context, deviceID string) (Observation, error)                        // screenshot + ui_dump + observe + current_app
	CallAction(ctx context.Context, deviceID, tool string, args map[string]any) (string, error) // 调一个工具
	Close() error
}

// mcpBridge 用 mcp-go client 连我们自己的 MCP server 实现 ToolBridge。
type mcpBridge struct {
	cli *client.Client
}

// NewMCPBridge 连接 MCP server → Start → Initialize。
func NewMCPBridge(ctx context.Context, mcpURL string) (ToolBridge, error) {
	cli, err := client.NewStreamableHttpClient(mcpURL)
	if err != nil {
		return nil, err
	}
	if err := cli.Start(ctx); err != nil {
		return nil, err
	}
	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = "2024-11-05"
	initReq.Params.ClientInfo = mcp.Implementation{Name: "autogov-brain", Version: "0.1.0"}
	if _, err := cli.Initialize(ctx, initReq); err != nil {
		return nil, err
	}
	return &mcpBridge{cli: cli}, nil
}

func (b *mcpBridge) Perceive(ctx context.Context, deviceID string) (Observation, error) {
	obs := Observation{}
	if res, err := b.call(ctx, "screenshot", map[string]any{"device_id": deviceID}); err == nil {
		for _, c := range res.Content {
			if img, ok := c.(mcp.ImageContent); ok {
				if raw, e := base64.StdEncoding.DecodeString(img.Data); e == nil {
					obs.JPEG = raw
				}
			}
		}
	}
	if res, err := b.call(ctx, "ui_dump", map[string]any{"device_id": deviceID}); err == nil {
		obs.UITree = resultText(res)
	}
	// 元素清单:决策者点击的依据。必须和这一步的截图同时抓 —— 它给出的编号要在紧接着的
	// tap_element 里用,中间不能再隔一轮模型思考。
	if res, err := b.call(ctx, "observe", map[string]any{"device_id": deviceID}); err == nil {
		obs.Elems = strings.TrimSpace(resultText(res))
	}
	// 前台应用包名:让决策者知道"现在在哪个 App",也是"打开 X"这类目标的客观验收依据
	// (否则只能听模型自称完成)。对标 AutoGLM 每步 get_current_app 塞进 screen info。
	// 必须【实时】查:hub 的心跳快照 5s 才刷新一次,拉起 App 后 1.5s 就判断会读到过期值。
	if res, err := b.call(ctx, "current_app", map[string]any{"device_id": deviceID}); err == nil {
		obs.FgApp = strings.TrimSpace(resultText(res))
	}
	return obs, nil
}

func (b *mcpBridge) CallAction(ctx context.Context, deviceID, tool string, args map[string]any) (string, error) {
	if args == nil {
		args = map[string]any{}
	}
	args["device_id"] = deviceID // device_id 由编排器注入,模型不碰(防呆)
	res, err := b.call(ctx, tool, args)
	if err != nil {
		return "", err
	}
	// MCP 的业务错误不是 Go error,而是带 IsError 标记的正常返回(工具自己 NewToolResultError)。
	// 不在这里提成 error,编排器就永远走"成功"分支 —— 日志不报错、失败原因也混在正常结果里。
	txt := resultText(res)
	if res != nil && res.IsError {
		if txt == "" {
			txt = "工具返回错误"
		}
		return txt, fmt.Errorf("%s", txt)
	}
	return txt, nil
}

func (b *mcpBridge) call(ctx context.Context, name string, args map[string]any) (*mcp.CallToolResult, error) {
	req := mcp.CallToolRequest{}
	req.Params.Name = name
	req.Params.Arguments = args
	return b.cli.CallTool(ctx, req)
}

func (b *mcpBridge) Close() error { return b.cli.Close() }

// resultText 抽取 CallToolResult 里的文本内容。
func resultText(res *mcp.CallToolResult) string {
	if res == nil {
		return ""
	}
	var sb strings.Builder
	for _, c := range res.Content {
		if t, ok := c.(mcp.TextContent); ok {
			sb.WriteString(t.Text)
		}
	}
	return sb.String()
}

// jpegDataURL 把 JPEG 转成 data: URL,喂给多模态模型。
func jpegDataURL(jpeg []byte) string {
	return fmt.Sprintf("data:image/jpeg;base64,%s", base64.StdEncoding.EncodeToString(jpeg))
}

