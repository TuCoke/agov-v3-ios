package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestVisionUsesRequestScopeAndDeniesGlobalFallback(t *testing.T) {
	type tenantKey struct{}
	previous := ResolveVisionContext
	t.Cleanup(func() { ResolveVisionContext = previous })
	var calls atomic.Int32
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body struct {
			Model string `json:"model"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || r.Header.Get("Authorization") != "Bearer "+body.Model {
			t.Error("模型与凭据归属不一致")
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": body.Model}}}})
	}))
	defer endpoint.Close()
	ResolveVisionContext = func(ctx context.Context) (string, string, string, bool) {
		tenant, _ := ctx.Value(tenantKey{}).(string)
		return endpoint.URL, tenant, tenant, tenant != ""
	}
	t.Setenv("LLM_BASE_URL", endpoint.URL)
	t.Setenv("LLM_API_KEY", "全局密钥")
	t.Setenv("LLM_MODEL", "全局模型")
	for _, tenant := range []string{"租户甲", "tenant-b"} {
		got, err := visionAsk(context.WithValue(context.Background(), tenantKey{}, tenant), nil, "", "")
		if err != nil || got != tenant {
			t.Fatalf("租户模型错误: %q %v", got, err)
		}
	}
	if _, err := visionAsk(context.Background(), nil, "", ""); err == nil || calls.Load() != 2 {
		t.Fatal("缺少身份时借用了全局模型")
	}
}

func TestVisionDoesNotFollowRedirectOrExposeErrorBody(t *testing.T) {
	previous := ResolveVisionContext
	t.Cleanup(func() { ResolveVisionContext = previous })
	var leaked atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked.Add(1) }))
	defer target.Close()
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", target.URL)
		w.WriteHeader(http.StatusTemporaryRedirect)
		w.Write([]byte("密钥和敏感响应"))
	}))
	defer endpoint.Close()
	ResolveVisionContext = func(context.Context) (string, string, string, bool) { return endpoint.URL, "secret", "model", true }
	_, err := visionAsk(context.Background(), nil, "", "")
	if err == nil || strings.Contains(err.Error(), "敏感") || leaked.Load() != 0 {
		t.Fatalf("重定向或错误信息泄漏: %v", err)
	}
}
