package brain

import (
	hub "autogov1/v2/core/devices"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

// ToolBridge 把"脑"和 MCP 隔开:感知 + 执行动作。
//
// 这里没有"把工具定义交给模型"这一说了 —— 模型看不到 MCP 工具,它按文本协议给动作名,
// 由 actproto 映射到工具。MCP 工具本身一个没少,只是不再进模型的上下文。
type ToolBridge interface {
	Perceive(ctx context.Context, deviceID string) (Observation, error)                         // screenshot + ui_dump + observe + current_app
	CallAction(ctx context.Context, deviceID, tool string, args map[string]any) (string, error) // 调一个工具
	Close() error
}

// mcpBridge 用 mcp-go client 连我们自己的 MCP server 实现 ToolBridge。
type mcpBridge struct {
	textOnly bool
	cli      *client.Client
	invoke   func(context.Context, string, map[string]any) (*mcp.CallToolResult, error)
}

type LocalToolInvoker interface {
	Call(context.Context, string, map[string]any) (*mcp.CallToolResult, error)
}

// LocalBridgeFactory 在云端注入整趟 AI 控制会话，CLI 未装配时继续使用外部 MCP。
var LocalBridgeFactory func(context.Context, string) (context.Context, ToolBridge, func(), error)

func openExecutionBridge(ctx context.Context, url, token, device string) (context.Context, ToolBridge, func(), error) {
	if LocalBridgeFactory != nil {
		return LocalBridgeFactory(ctx, device)
	}
	bridge, err := NewMCPBridge(ctx, url, token)
	return ctx, bridge, func() {}, err
}

// NewLocalBridge 保留可信执行上下文。仅输入法收尾可在已取消任务中使用独立的限时上下文。
func NewLocalBridge(base context.Context, invoker LocalToolInvoker) ToolBridge {
	return &mcpBridge{invoke: func(caller context.Context, name string, args map[string]any) (*mcp.CallToolResult, error) {
		ctx, cancel := context.WithCancel(context.WithoutCancel(base))
		defer cancel()
		stopCaller := context.AfterFunc(caller, cancel)
		defer stopCaller()
		if name != "ime_off" {
			stopRun := context.AfterFunc(base, cancel)
			defer stopRun()
			if base.Err() != nil {
				return nil, base.Err()
			}
		}
		if caller.Err() != nil {
			return nil, caller.Err()
		}
		return invoker.Call(ctx, name, args)
	}}
}

// NewMCPBridge 连接 MCP server → Start → Initialize。
//
// token 是【发起这次任务的用户】的凭证,必须带上:MCP 那一侧每个工具都要过
// TenantGuard("这台设备是不是你的"),而这条连接不经过浏览器,服务端不会
// 凭空知道我们代表谁。不带的话,严格模式下每一步都 401,宽松模式下则一律
// 被当成首个租户 —— 于是 B 租户点 AI 执行,操作的却是 A 的身份,当场被拒。
//
// 空串 = 匿名(本地开发)。这时行为和多租户改造之前一致。
func NewMCPBridge(ctx context.Context, mcpURL, token string) (ToolBridge, error) {
	var opts []transport.StreamableHTTPCOption
	opts = append(opts, transport.WithHTTPBasicClient(&http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}))
	if token != "" {
		opts = append(opts, transport.WithHTTPHeaders(map[string]string{
			"Authorization": "Bearer " + token,
		}))
	}
	cli, err := client.NewStreamableHttpClient(mcpURL, opts...)
	if err != nil {
		return nil, err
	}
	ready := false
	defer func() {
		if !ready {
			cli.Close()
		}
	}()
	if err := cli.Start(ctx); err != nil {
		return nil, authHint(err, token)
	}
	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = "2024-11-05"
	initReq.Params.ClientInfo = mcp.Implementation{Name: "autogov-brain", Version: "0.1.0"}
	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := cli.Initialize(initCtx, initReq); err != nil {
		return nil, authHint(err, token)
	}
	ready = true
	return &mcpBridge{cli: cli}, nil
}

// authHint 把 MCP 那一跳的 401 翻译成能照着修的话。
//
// 【为什么值得专门写一个】。这条链路的报错落点离病因很远:凭证是在 WS 握手那一刻
// 钉上的,而 401 在几十行之后的 brain 回连里才浮出来 —— 拿到"401"的人根本猜不到
// 要回头看握手。真实发生过一次:浏览器登录能点设备、能看画面,只有 AI 任务 401。
func authHint(err error, token string) error {
	if err == nil {
		return nil
	}
	s := strings.ToLower(err.Error())
	if !strings.Contains(s, "401") && !strings.Contains(s, "unauthorized") {
		return err
	}
	if token == "" {
		return fmt.Errorf("回连 MCP 被拒(401):这次任务没有可用凭证 —— "+
			"服务端开了严格模式(AUTOGO_V2_STRICT)而发起方的身份取不到明文凭证。"+
			"检查 handleClient 钉凭证那一步(应为 credOf,不是 tokenOf);"+
			"临时可在控制台「设置」里填一张有效卡密: %w", err)
	}
	return fmt.Errorf("回连 MCP 被拒(401):凭证无效或已过期(会话被踢下线 / 卡被吊销 / "+
		"卡不属于这台服务端)—— 重新登录或换一张本机有效的卡: %w", err)
}

func (b *mcpBridge) Perceive(ctx context.Context, deviceID string) (Observation, error) {
	obs := Observation{}
	if res, err := b.screenshot(ctx, deviceID); err == nil {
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
		if errors.Is(err, hub.ErrExecutionUnknown) {
			return "", err
		}
		if ctx.Err() != nil {
			return "", fmt.Errorf("%w: %w", hub.ErrExecutionUnknown, ctx.Err())
		}
		return "", fmt.Errorf("%w: MCP调用未取得确定结果", hub.ErrExecutionUnknown)
	}
	// MCP 的业务错误不是 Go error,而是带 IsError 标记的正常返回(工具自己 NewToolResultError)。
	// 不在这里提成 error,编排器就永远走"成功"分支 —— 日志不报错、失败原因也混在正常结果里。
	txt := resultText(res)
	if res != nil && res.IsError {
		if strings.Contains(txt, "execution_unknown") {
			return "", fmt.Errorf("%w: 工具结果需要核对", hub.ErrExecutionUnknown)
		}
		if txt == "" {
			txt = "工具返回错误"
		}
		return txt, fmt.Errorf("%s", txt)
	}
	return txt, nil
}

func (b *mcpBridge) call(ctx context.Context, name string, args map[string]any) (*mcp.CallToolResult, error) {
	if b.invoke != nil {
		return b.invoke(ctx, name, args)
	}
	req := mcp.CallToolRequest{}
	req.Params.Name = name
	req.Params.Arguments = args
	return b.cli.CallTool(ctx, req)
}

func (b *mcpBridge) Close() error {
	if b.cli == nil {
		return nil
	}
	return b.cli.Close()
}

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

// NewTextOnlyLocalBridge 用于手机直传模型；禁止服务器请求或缓存 AI 截图。
func NewTextOnlyLocalBridge(base context.Context, invoker LocalToolInvoker) ToolBridge {
	b := NewLocalBridge(base, invoker).(*mcpBridge)
	b.textOnly = true
	return b
}
func (b *mcpBridge) screenshot(ctx context.Context, id string) (*mcp.CallToolResult, error) {
	if b.textOnly {
		return nil, fmt.Errorf("AI 截图只在手机端使用")
	}
	return b.call(ctx, "screenshot", map[string]any{"device_id": id})
}
