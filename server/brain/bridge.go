package brain

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// perceptionTools 是"感知类"工具:由编排器直接调用拿 ground truth,不作为决策选项。
var perceptionTools = map[string]bool{"screenshot": true, "ui_dump": true, "list_devices": true}

// ToolBridge 把"脑"和 MCP 隔开:提供动作工具定义、感知、执行动作。
type ToolBridge interface {
	ActionTools() []ToolDef                                                          // 动作工具的 function 定义(供决策 Agent)
	Perceive(ctx context.Context, deviceID string) (Observation, error)              // 直接调 screenshot + ui_dump
	CallAction(ctx context.Context, deviceID, tool string, args map[string]any) (string, error) // 调一个动作工具
	Close() error
}

// mcpBridge 用 mcp-go client 连我们自己的 MCP server 实现 ToolBridge。
type mcpBridge struct {
	cli     *client.Client
	actions []ToolDef
}

// NewMCPBridge 连接 MCP server → Start → Initialize → ListTools → 拆分感知/动作。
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
	lt, err := cli.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		return nil, err
	}
	b := &mcpBridge{cli: cli}
	for _, t := range lt.Tools {
		if perceptionTools[t.Name] {
			continue // 感知类不给模型当选项
		}
		params, _ := json.Marshal(t.InputSchema)
		b.actions = append(b.actions, ToolDef{
			Type:     "function",
			Function: FunctionSchema{Name: t.Name, Description: t.Description, Parameters: params},
		})
	}
	return b, nil
}

func (b *mcpBridge) ActionTools() []ToolDef { return b.actions }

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
