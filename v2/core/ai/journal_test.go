package brain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

func journalManager(t *testing.T) (*Manager, *store.DB) {
	t.Helper()
	// 运行快照需要加密，测试使用临时密钥，不依赖开发机配置。
	t.Setenv("AUTOGO_V2_TOKEN_KEY", strings.Repeat("12", 32))
	if err := store.InitSecretKey(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(t.TempDir(), "brain.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	m := NewManager()
	m.Journal = db
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = m.Shutdown(ctx)
		db.Close()
	})
	return m, db
}

func TestModelCompletionIsNotVerifiedBusinessSuccess(t *testing.T) {
	m, db := journalManager(t)
	for _, verified := range []bool{false, true} {
		task := &runningTask{}
		if err := m.createRun(task, "phone", "目标", Config{Model: "test"}, RunOptions{MaxSteps: 5, Principal: operation.Principal{TenantID: "a"}}); err != nil {
			t.Fatal(err)
		}
		if err := m.startRun(task); err != nil {
			t.Fatal(err)
		}
		result := RunResult{Outcome: OutcomeFinished, Steps: 2, SuccessBy: "model"}
		if verified {
			result.Success = &verified
			result.SuccessBy = "verify"
		}
		if err := m.finishRun(task, result); err != nil {
			t.Fatal(err)
		}
		run, err := db.GetRun(context.Background(), "a", task.run.ID)
		if err != nil {
			t.Fatal(err)
		}
		want := execution.Completed
		if verified {
			want = execution.Succeeded
		}
		if run.State != want || run.Step != 2 {
			t.Fatal("模型完成被误判为业务验证成功", run)
		}
	}
}

func TestBrainSetupFailureStillHasDurableRun(t *testing.T) {
	m, db := journalManager(t)
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "模拟MCP初始化失败", http.StatusBadRequest)
	}))
	defer peer.Close()
	cfg := Config{APIKey: "test-only", BaseURL: peer.URL, Model: "test", MCPURL: peer.URL + "/mcp"}
	done := make(chan RunResult, 1)
	if err := m.Start("phone", "目标", "", cfg, RunOptions{Principal: operation.Principal{TenantID: "a"}}, nil, func(result RunResult) { done <- result }); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-done:
		if result.Outcome != OutcomeSetupFailed {
			t.Fatal("初始化失败被当成完成", result)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("AI任务未退出")
	}
	runs, err := db.ListRuns(context.Background(), "a", 100)
	if err != nil || len(runs) != 1 || runs[0].State != execution.Failed {
		t.Fatal("AI初始化失败没有持久记录", runs, err)
	}
	if len(m.Running()) != 0 {
		t.Fatal("失败的AI任务占用未清理")
	}
}
