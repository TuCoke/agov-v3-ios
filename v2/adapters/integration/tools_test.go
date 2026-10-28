package integration_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"autogov1/v2/adapters/integration"
	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/operation"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

func service(t *testing.T) (*operation.Service, *store.DB) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "operations.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.InitOperations(context.Background()); err != nil {
		t.Fatal(err)
	}
	return operation.New(db, 8), db
}
func principal(tenant string) operation.Principal {
	return operation.Principal{TenantID: tenant, ActorID: "user", Permissions: []string{"tool:invoke"}}
}
func sampleTool(endpoint string) integration.Tool {
	return integration.Tool{Name: "erp.create", TenantID: "a", Kind: "http", Endpoint: endpoint, Method: "POST", AllowHTTP: true, TimeoutMS: 1000, InputSchema: json.RawMessage(`{"type":"object","properties":{"order":{"type":"string"}},"required":["order"],"additionalProperties":false}`)}
}
func request() operation.Request {
	return operation.Request{Capability: "erp.create", Target: operation.Target{Kind: "http", ID: "erp.create"}, Input: json.RawMessage(`{"order":"订单1"}`), IdempotencyKey: "key"}
}

func TestHTTPExecutionTenantSchemaAndConcurrentIdempotency(t *testing.T) {
	var calls atomic.Int32
	t.Setenv("TEST_ERP_KEY", "secret-for-test")
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret-for-test" {
			t.Error("凭据未注入")
		}
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"accepted":true}`))
	}))
	defer peer.Close()
	s, db := service(t)
	config := sampleTool(peer.URL)
	config.CredentialEnv = "TEST_ERP_KEY"
	if err := integration.Register(s, config); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Execute(context.Background(), principal("a"), request()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("重复请求执行了%d次", calls.Load())
	}
	runs, err := db.ListOperations(context.Background(), "a", 100)
	if err != nil || len(runs) != 1 || runs[0].State != operation.Succeeded {
		t.Fatal("运行未保存", runs, err)
	}
	events, err := db.OperationEvents(context.Background(), "a", runs[0].ID)
	if err != nil || len(events) != 3 || events[2].Sequence != 3 {
		t.Fatal("事件不完整", events, err)
	}
	if _, err := db.GetOperation(context.Background(), "b", runs[0].ID); !errors.Is(err, operation.ErrNotFound) {
		t.Fatal("操作跨租户泄露", err)
	}
	if _, err := s.Execute(context.Background(), principal("b"), request()); !errors.Is(err, operation.ErrDenied) {
		t.Fatal("跨租户调用未拒绝", err)
	}
	invalid := request()
	invalid.Input = json.RawMessage(`{"order":3}`)
	if _, err := s.Execute(context.Background(), principal("a"), invalid); !errors.Is(err, operation.ErrInvalid) {
		t.Fatal("参数类型未校验", err)
	}
	conflict := request()
	conflict.Input = json.RawMessage(`{"order":"订单2"}`)
	if _, err := s.Execute(context.Background(), principal("a"), conflict); !errors.Is(err, operation.ErrConflict) {
		t.Fatal("同键不同参数未拒绝", err)
	}
	wrongTarget := request()
	wrongTarget.Target.ID = "other"
	if _, err := s.Execute(context.Background(), principal("a"), wrongTarget); !errors.Is(err, operation.ErrInvalid) {
		t.Fatal("调用方改变配置端点", err)
	}
	if calls.Load() != 1 {
		t.Fatal("校验或权限失败仍有外部调用")
	}
	// 同名能力可以属于不同租户，绑定执行器也必须隔离。
	config.TenantID = "b"
	if err := integration.Register(s, config); err != nil {
		t.Fatal("不同租户同名能力冲突", err)
	}
	if result, err := s.Execute(context.Background(), principal("b"), request()); err != nil || result.Operation.State != operation.Succeeded {
		t.Fatal("独立租户能力调用失败", err)
	}
	if calls.Load() != 2 {
		t.Fatal("租户幂等空间相互影响")
	}
}

func TestHTTPTimeoutAndRedirectRemainUnknown(t *testing.T) {
	var targetCalls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { targetCalls.Add(1); _, _ = w.Write([]byte(`{}`)) }))
	defer target.Close()
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, target.URL, 307)
			return
		}
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}))
	defer peer.Close()
	for _, path := range []string{"/slow", "/redirect"} {
		t.Run(path, func(t *testing.T) {
			s, _ := service(t)
			config := sampleTool(peer.URL + path)
			config.TimeoutMS = 40
			if err := integration.Register(s, config); err != nil {
				t.Fatal(err)
			}
			result, err := s.Execute(context.Background(), principal("a"), request())
			if err != nil || result.Operation.State != operation.Unknown {
				t.Fatal("不确定结果被当作成功或确定失败", result, err)
			}
			replayed, err := s.Execute(context.Background(), principal("a"), request())
			if err != nil || !replayed.Replayed || replayed.Operation.ID != result.Operation.ID {
				t.Fatal("未知结果重复执行", err)
			}
			fresh := request()
			fresh.IdempotencyKey = "new-key"
			blocked, err := s.Execute(context.Background(), principal("a"), fresh)
			if err != nil || blocked.Operation.State != operation.Failed || blocked.Operation.ErrorCode != "target_busy" {
				t.Fatal("结果未知时继续写入同一目标", blocked, err)
			}
		})
	}
	if targetCalls.Load() != 0 {
		t.Fatal("凭据请求跟随了重定向")
	}
}

func TestExternalMCPToolEndToEnd(t *testing.T) {
	var calls atomic.Int32
	server := mcpserver.NewMCPServer("peer", "1", mcpserver.WithToolCapabilities(true))
	server.AddTool(mcp.NewTool("accept", mcp.WithString("order", mcp.Required())), func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		calls.Add(1)
		return mcp.NewToolResultText(r.GetString("order", "")), nil
	})
	peer := httptest.NewServer(mcpserver.NewStreamableHTTPServer(server, mcpserver.WithStateLess(true), mcpserver.WithEndpointPath("/mcp")))
	defer peer.Close()
	s, _ := service(t)
	config := sampleTool(peer.URL + "/mcp")
	config.Kind = "mcp"
	config.RemoteTool = "accept"
	if err := integration.Register(s, config); err != nil {
		t.Fatal(err)
	}
	req := request()
	req.Target.Kind = "mcp"
	result, err := s.Execute(context.Background(), principal("a"), req)
	if err != nil || result.Operation.State != operation.Succeeded || len(result.Output) == 0 || calls.Load() != 1 {
		t.Fatal("外部MCP调用失败", result, err)
	}
	if _, err := s.Execute(context.Background(), principal("a"), req); err != nil || calls.Load() != 1 {
		t.Fatal("重复MCP请求重新调用工具", err)
	}
}

func TestServiceShutdownCancelsAndPersistsUnknown(t *testing.T) {
	started := make(chan struct{})
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		close(started)
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}))
	defer peer.Close()
	s, db := service(t)
	if err := integration.Register(s, sampleTool(peer.URL)); err != nil {
		t.Fatal(err)
	}
	done := make(chan operation.Result, 1)
	go func() { result, _ := s.Execute(context.Background(), principal("a"), request()); done <- result }()
	<-started
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		t.Fatal("关闭执行服务失败", err)
	}
	result := <-done
	if result.Operation.State != operation.Unknown {
		t.Fatal("关闭时将副作用误判为未执行", result)
	}
	stored, err := db.GetOperation(context.Background(), "a", result.Operation.ID)
	if err != nil || stored.State != operation.Unknown {
		t.Fatal("关闭未保存未知结果", stored, err)
	}
	if _, err := s.Execute(context.Background(), principal("a"), request()); !errors.Is(err, operation.ErrUnavailable) {
		t.Fatal("关闭后仍接受新调用", err)
	}
}
