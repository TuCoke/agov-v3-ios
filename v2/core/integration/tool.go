// Package integration 定义第三方连接的配置契约，不依赖 HTTP 或 MCP 实现。
package integration

import "encoding/json"

type Config struct {
	Tools []Tool `json:"tools"`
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
	CredentialRef string          `json:"credentialRef,omitempty"`
	CredentialEnv string          `json:"credentialEnv,omitempty"`
	AllowHTTP     bool            `json:"allowHttp,omitempty"`
	ReadOnly      bool            `json:"readOnly"`
	TimeoutMS     int             `json:"timeoutMs"`
	InputSchema   json.RawMessage `json:"inputSchema"`
}
