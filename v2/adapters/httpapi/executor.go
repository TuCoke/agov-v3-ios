// Package httpapi 实现已配置工具的执行，不接受调用参数覆盖端点。
package httpapi

import (
	"autogov1/v2/core/integration"
	"autogov1/v2/core/operation"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type Resolver func(context.Context, string, string, string) (string, error)

func Executor(t integration.Tool, client *http.Client, resolve Resolver) operation.Executor {
	u, _ := url.Parse(t.Endpoint)
	return func(ctx context.Context, _ operation.Principal, input json.RawMessage) (json.RawMessage, error) {
		credential, credentialErr := resolve(ctx, t.TenantID, t.CredentialRef, t.CredentialEnv)
		if credentialErr != nil {
			return nil, fmt.Errorf("%w: 凭据不可用", operation.ErrNotExecuted)
		}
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
}
