// Package integration 将配置好的第三方服务适配为统一操作，不接受调用方指定任意端点或凭据。
package integration

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"autogov1/v2/adapters/credentials"
	"autogov1/v2/adapters/functions"
	"autogov1/v2/adapters/httpapi"
	mcpremote "autogov1/v2/adapters/mcpclient"
	"autogov1/v2/capability"
	contract "autogov1/v2/core/integration"
	"autogov1/v2/core/operation"
)

var ResolveCredential = credentials.ResolveEnvironment

type Config = contract.Config
type Tool = contract.Tool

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

func Validator(schema json.RawMessage) (operation.Validator, error) {
	return capability.Validator(schema)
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
		execute = httpapi.Executor(t, client, ResolveCredential)
	} else {
		if t.RemoteTool == "" {
			return fmt.Errorf("缺少远端 MCP 工具名称")
		}
		execute = mcpremote.Executor(t, client, ResolveCredential)
	}

	return s.Register(d, validate, execute)
}

// RegisterFunction 保留配置入口的兼容调用。
func RegisterFunction(s *operation.Service, d capability.Definition, fn operation.Executor) error {
	return functions.Register(s, d, fn)
}
