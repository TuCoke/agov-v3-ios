package app

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	perm "autogov1/v2/core/identity/access"
)

func TestDisabledTemplateEndpointIsPrivateAndReadOnly(t *testing.T) {
	previous := scriptPlugin
	scriptPlugin = nil
	t.Cleanup(func() { scriptPlugin = previous })
	request := httptest.NewRequest("GET", "/api/script-templates", nil)
	denied := httptest.NewRecorder()
	handleScriptTemplates(denied, request)
	if denied.Code != 403 {
		t.Fatal("匿名可读取模板")
	}
	actor := perm.Identity{TenantID: "tenant", Role: perm.RoleOwner, Scope: perm.ScopeAll}
	request = request.WithContext(context.WithValue(request.Context(), ctxTenant, actor))
	response := httptest.NewRecorder()
	handleScriptTemplates(response, request)
	if response.Code != 200 || !strings.Contains(response.Body.String(), `"available":false`) || !strings.Contains(response.Body.String(), `"items":[]`) {
		t.Fatal(response.Code, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("模板信息被允许共享缓存")
	}
	response = httptest.NewRecorder()
	request.Method = "POST"
	handleScriptTemplates(response, request)
	if response.Code != 405 {
		t.Fatal("模板元数据接口允许写入")
	}
}
