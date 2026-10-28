// Package integration 将配置好的第三方服务适配为统一操作，不接受调用方指定任意端点或凭据。
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"autogov1/capability"
	"autogov1/core/operation"
	"github.com/google/jsonschema-go/jsonschema"
	mcpclient "github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

type Config struct {
	Tools []Tool `json:"tools"`
}

type boundedBody struct {
	io.Reader
	io.Closer
}
type boundedTransport struct{ next http.RoundTripper }

func (t boundedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	response, err := t.next.RoundTrip(r)
	if err == nil {
		response.Body = boundedBody{io.LimitReader(response.Body, (8<<20)+1), response.Body}
	}
	return response, err
}

type Tool struct {
	ConnectionID  string          `json:"connectionId,omitempty"`
	Name          string          `json:"name"`
	Version       string          `json:"version"`
	Description   string          `json:"description"`
	TenantID      string          `json:"tenantId"`
	Kind          string          `json:"kind"`
	Endpoint      string          `json:"endpoint"`
	Method        string          `json:"method,omitempty"`
	RemoteTool    string          `json:"remoteTool,omitempty"`
	CredentialEnv string          `json:"credentialEnv,omitempty"`
	AllowHTTP     bool            `json:"allowHttp,omitempty"`
	ReadOnly      bool            `json:"readOnly"`
	TimeoutMS     int             `json:"timeoutMs"`
	InputSchema   json.RawMessage `json:"inputSchema"`
}

// Validator 使用真实 JSON Schema 校验，不加载配置以外的远程引用。
func Validator(schema json.RawMessage) (operation.Validator, error) {
	var definition jsonschema.Schema
	if err := json.Unmarshal(schema, &definition); err != nil {
		return nil, err
	}
	resolved, err := definition.Resolve(nil)
	if err != nil {
		return nil, err
	}
	return func(input json.RawMessage) error {
		var value any
		if err := json.Unmarshal(input, &value); err != nil {
			return err
		}
		return resolved.Validate(value)
	}, nil
}

func Load(path string, s *operation.Service) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var config Config
	decoder := json.NewDecoder(io.LimitReader(f, 4<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return err
	}
	for _, tool := range config.Tools {
		if err := Register(s, tool); err != nil {
			return fmt.Errorf("工具 %s 配置失败: %w", tool.Name, err)
		}
	}
	return nil
}

func Register(s *operation.Service, t Tool) error {
	if t.TenantID == "" || (t.Kind != "http" && t.Kind != "mcp") {
		return fmt.Errorf("必须指定工具租户和执行类型")
	}
	u, err := url.Parse(t.Endpoint)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" || (u.Scheme != "https" && !(t.AllowHTTP && u.Scheme == "http")) {
		return fmt.Errorf("端点必须是无内嵌凭据的 HTTPS 地址")
	}
	// 凭据通过环境引用读取，配置文件和操作日志不保存凭据明文。
	credential := ""
	if t.CredentialEnv != "" {
		credential = os.Getenv(t.CredentialEnv)
		if credential == "" {
			return fmt.Errorf("凭据环境变量未设置")
		}
	}
	if t.TimeoutMS == 0 {
		t.TimeoutMS = 30000
	}
	if t.Version == "" {
		t.Version = "1"
	}
	validate, err := Validator(t.InputSchema)
	if err != nil {
		return err
	}
	client := &http.Client{Transport: boundedTransport{http.DefaultTransport}, Timeout: time.Duration(t.TimeoutMS) * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	d := capability.Definition{Name: t.Name, Version: t.Version, Description: t.Description, TenantID: t.TenantID, TargetKind: t.Kind, TargetID: t.Name, Permission: "tool:invoke", ReadOnly: t.ReadOnly, TimeoutMS: t.TimeoutMS, InputSchema: t.InputSchema}
	if t.ConnectionID != "" {
		d.TargetID = t.ConnectionID
	}
	var execute operation.Executor
	if t.Kind == "http" {
		if t.Method == "" {
			t.Method = http.MethodPost
		}
		t.Method = strings.ToUpper(t.Method)
		if t.Method != http.MethodPost && t.Method != http.MethodGet {
			return fmt.Errorf("当前只支持 GET 或 POST")
		}
		if t.ReadOnly && t.Method != http.MethodGet {
			return fmt.Errorf("只读 HTTP 工具必须使用 GET")
		}
		execute = func(ctx context.Context, _ operation.Principal, input json.RawMessage) (json.RawMessage, error) {
			endpoint := t.Endpoint
			var body io.Reader = bytes.NewReader(input)
			if t.Method == http.MethodGet {
				var args map[string]any
				if err := json.Unmarshal(input, &args); err != nil {
					return nil, err
				}
				address := *u
				query := address.Query()
				for key, value := range args {
					switch v := value.(type) {
					case string:
						query.Set(key, v)
					default:
						encoded, _ := json.Marshal(v)
						query.Set(key, string(encoded))
					}
				}
				address.RawQuery = query.Encode()
				endpoint = address.String()
				body = nil
			}
			req, err := http.NewRequestWithContext(ctx, t.Method, endpoint, body)
			if err != nil {
				return nil, err
			}
			req.Header.Set("Content-Type", "application/json")
			if credential != "" {
				req.Header.Set("Authorization", "Bearer "+credential)
			}
			response, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			defer response.Body.Close()
			data, err := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
			if err != nil || len(data) > 1<<20 {
				return nil, fmt.Errorf("第三方响应读取失败或超过上限")
			}
			if response.StatusCode < 200 || response.StatusCode >= 300 {
				return nil, fmt.Errorf("第三方调用未成功")
			}
			if json.Valid(data) {
				return data, nil
			}
			return json.Marshal(map[string]string{"text": string(data)})
		}
	} else {
		if t.RemoteTool == "" {
			return fmt.Errorf("缺少远端 MCP 工具名称")
		}
		execute = func(ctx context.Context, _ operation.Principal, input json.RawMessage) (json.RawMessage, error) {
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
	return s.Register(d, validate, execute)
}

// RegisterFunction 为编译期内部函数提供同样的参数校验和执行记录。
func RegisterFunction(s *operation.Service, d capability.Definition, fn operation.Executor) error {
	if d.TargetKind != "function" {
		return fmt.Errorf("内部函数目标类型必须是 function")
	}
	validate, err := Validator(d.InputSchema)
	if err != nil {
		return err
	}
	return s.Register(d, validate, fn)
}
