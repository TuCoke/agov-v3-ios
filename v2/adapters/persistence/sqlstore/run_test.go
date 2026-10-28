package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"autogov1/v2/core/execution"
)

func runDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "runs.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

func sampleRun() execution.Run {
	return execution.Run{ID: "run", TenantID: "a", BatchID: "batch", DeviceID: "phone", Flow: "f", Steps: 3}
}

func TestRunJournalIdempotencyAndTenantIsolation(t *testing.T) {
	db := runDB(t)
	ctx := context.Background()
	run := sampleRun()
	fingerprint := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	id, created, err := db.CreateBatch(ctx, []execution.Run{run}, "key", fingerprint)
	if err != nil || !created || id != "batch" {
		t.Fatalf("创建失败: %s %v %v", id, created, err)
	}
	run.BatchID = "another"
	run.ID = "another-run"
	id, created, err = db.CreateBatch(ctx, []execution.Run{run}, "key", fingerprint)
	if err != nil || created || id != "batch" {
		t.Fatal("重复提交创建了新任务", err)
	}
	if _, _, err := db.CreateBatch(ctx, []execution.Run{run}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); !errors.Is(err, execution.ErrConflict) {
		t.Fatal("不同参数未拒绝", err)
	}
	if _, err := db.GetRun(ctx, "b", "run"); !errors.Is(err, execution.ErrNotFound) {
		t.Fatal("跨租户读取", err)
	}
	if err := db.Transition(ctx, "b", "run", execution.Running, 0); !errors.Is(err, execution.ErrNotFound) {
		t.Fatal("跨租户更新", err)
	}
	if _, err := db.RunEvents(ctx, "b", "run"); !errors.Is(err, execution.ErrNotFound) {
		t.Fatal("跨租户事件读取", err)
	}
	other := sampleRun()
	other.TenantID = "b"
	if _, created, err := db.CreateBatch(ctx, []execution.Run{other}, "key", fingerprint); err != nil || !created {
		t.Fatal("租户之间幂等键互相干扰", err)
	}
}

func TestRunStateAndEventsCommitAtomically(t *testing.T) {
	db := runDB(t)
	ctx := context.Background()
	run := sampleRun()
	if _, _, err := db.CreateBatch(ctx, []execution.Run{run}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}
	// 模拟事件写入失败，状态更新必须一起回滚。
	if _, err := db.db.Exec(`CREATE TRIGGER fail_running_event BEFORE INSERT ON execution_events WHEN NEW.state='running' BEGIN SELECT RAISE(ABORT,'模拟事件写失败'); END`); err != nil {
		t.Fatal(err)
	}
	if err := db.Transition(ctx, "a", "run", execution.Running, 0); err == nil {
		t.Fatal("事件失败被忽略")
	}
	current, err := db.GetRun(ctx, "a", "run")
	if err != nil || current.State != execution.Queued || current.Version != 1 {
		t.Fatal("状态没有回滚", current, err)
	}
	if _, err := db.db.Exec(`DROP TRIGGER fail_running_event`); err != nil {
		t.Fatal(err)
	}
	for _, transition := range []struct {
		state execution.State
		step  int
	}{{execution.Running, 0}, {execution.Running, 1}, {execution.Succeeded, 3}} {
		if err := db.Transition(ctx, "a", "run", transition.state, transition.step); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Transition(ctx, "a", "run", execution.Running, 0); !errors.Is(err, execution.ErrConflict) {
		t.Fatal("终态被重新执行", err)
	}
	events, err := db.RunEvents(ctx, "a", "run")
	if err != nil || len(events) != 4 {
		t.Fatal("事件不完整", events, err)
	}
	for i, event := range events {
		if event.Sequence != int64(i+1) {
			t.Fatal("事件序号不连续")
		}
	}
}

func TestBatchRollbackAndRecovery(t *testing.T) {
	db := runDB(t)
	ctx := context.Background()
	run := sampleRun()
	invalid := run
	invalid.ID = "invalid"
	invalid.TenantID = "b"
	if _, _, err := db.CreateBatch(ctx, []execution.Run{run, invalid}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err == nil {
		t.Fatal("跨租户批次未拒绝")
	}
	if runs, err := db.ListRuns(ctx, "a", 100); err != nil || len(runs) != 0 {
		t.Fatal("失败批次遗留部分任务", runs, err)
	}
	if _, _, err := db.CreateBatch(ctx, []execution.Run{run}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}
	if err := db.Transition(ctx, "a", "run", execution.Running, 1); err != nil {
		t.Fatal(err)
	}
	if err := db.InterruptRuns(ctx); err != nil {
		t.Fatal(err)
	}
	current, err := db.GetRun(ctx, "a", "run")
	if err != nil || current.State != execution.Interrupted || current.Step != 1 {
		t.Fatal("未保存中断检查点", current, err)
	}
	if err := db.InterruptRuns(ctx); err != nil {
		t.Fatal("恢复不幂等", err)
	}
}

func TestJournalSurvivesDatabaseReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restart.db")
	ctx := context.Background()
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.InitRuns(ctx); err != nil {
		first.Close()
		t.Fatal(err)
	}
	if _, _, err := first.CreateBatch(ctx, []execution.Run{sampleRun()}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		first.Close()
		t.Fatal(err)
	}
	if err := first.Transition(ctx, "a", "run", execution.Running, 1); err != nil {
		first.Close()
		t.Fatal(err)
	}
	first.Close()
	// 使用新连接读取同一文件，验证记录不依赖队列内存。
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := reopened.InitRuns(ctx); err != nil {
		t.Fatal(err)
	}
	if err := reopened.InterruptRuns(ctx); err != nil {
		t.Fatal(err)
	}
	run, err := reopened.GetRun(ctx, "a", "run")
	if err != nil || run.State != execution.Interrupted || run.Step != 1 {
		t.Fatalf("重新打开后检查点丢失: %+v %v", run, err)
	}
	events, err := reopened.RunEvents(ctx, "a", "run")
	if err != nil || len(events) != 3 || events[2].State != execution.Interrupted {
		t.Fatal("重新打开后事件链不完整", events, err)
	}
	if _, created, err := reopened.CreateBatch(ctx, []execution.Run{sampleRun()}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil || created {
		t.Fatal("重新打开后幂等键丢失", err)
	}
}

func TestRunOutcomeAndStateCommitTogether(t *testing.T) {
	db := runDB(t)
	ctx := context.Background()
	if _, _, err := db.CreateBatch(ctx, []execution.Run{sampleRun()}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}
	if err := db.Transition(ctx, "a", "run", execution.Running, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`CREATE TRIGGER fail_outcome BEFORE INSERT ON execution_run_outcomes BEGIN SELECT RAISE(ABORT,'模拟结果详情写失败'); END`); err != nil {
		t.Fatal(err)
	}
	outcome := execution.Outcome{StopReason: "finished", SuccessBy: "model"}
	if err := db.FinishRun(ctx, "a", "run", execution.Completed, 2, outcome); err == nil {
		t.Fatal("结果详情失败未回滚终态")
	}
	current, err := db.GetRun(ctx, "a", "run")
	if err != nil || current.State != execution.Running || current.Outcome != nil {
		t.Fatal("状态和详情未原子回滚", current, err)
	}
	if _, err := db.db.Exec(`DROP TRIGGER fail_outcome`); err != nil {
		t.Fatal(err)
	}
	if err := db.FinishRun(ctx, "a", "run", execution.Completed, 2, outcome); err != nil {
		t.Fatal(err)
	}
	current, err = db.GetRun(ctx, "a", "run")
	if err != nil || current.Outcome == nil || current.Outcome.StopReason != "finished" || current.State != execution.Completed {
		t.Fatal("终态详情未保存", current, err)
	}
	events, err := db.RunEvents(ctx, "a", "run")
	if err != nil || len(events) != 3 || events[2].Outcome == nil || events[2].Outcome.SuccessBy != "model" {
		t.Fatal("历史事件丢失结果来源", events, err)
	}
}
