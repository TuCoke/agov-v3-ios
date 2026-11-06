package store

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/results"
)

func resultDB(t *testing.T) *DB {
	t.Helper()
	t.Setenv("AUTOGO_V2_TOKEN_KEY", strings.Repeat("12", 32))
	if err := InitSecretKey(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	d, err := Open(filepath.Join(t.TempDir(), "results.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := d.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestResultsPrivateIsolationAndIdempotency(t *testing.T) {
	d := resultDB(t)
	ctx := context.Background()
	c, err := d.SaveResultCategory(ctx, "tenant", "alice", results.Category{Name: "内容研究"})
	if err != nil {
		t.Fatal(err)
	}
	input := results.Create{CategoryID: c.ID, Title: "每日研究", Markdown: "# 真实结果", Data: json.RawMessage(`{"count":null}`), Tags: []string{"美食"}}
	r, err := d.CreateResultReport(ctx, "tenant", "alice", "request-1", input)
	if err != nil {
		t.Fatal(err)
	}
	again, err := d.CreateResultReport(ctx, "tenant", "alice", "request-1", input)
	if err != nil || again.ID != r.ID {
		t.Fatal("重复提交创建了另一份成果", err)
	}
	input.Title = "修改后的参数"
	if _, err := d.CreateResultReport(ctx, "tenant", "alice", "request-1", input); !errors.Is(err, results.ErrConflict) {
		t.Fatal("同键不同参数未拒绝", err)
	}
	for _, actor := range []struct{ tenant, owner string }{{"other", "alice"}, {"tenant", "bob"}} {
		if _, err := d.GetResultReport(ctx, actor.tenant, actor.owner, r.ID); !errors.Is(err, results.ErrNotFound) {
			t.Fatal("跨租户或跨用户读取", err)
		}
		if err := d.AppendResultItem(ctx, actor.tenant, actor.owner, r.ID, results.Item{Key: "a", Kind: "observation"}); !errors.Is(err, results.ErrNotFound) {
			t.Fatal("跨身份写入", err)
		}
		if _, err := d.CreateResultReport(ctx, actor.tenant, actor.owner, "request-2", input); !errors.Is(err, results.ErrNotFound) {
			t.Fatal("使用其他用户分类", err)
		}
	}
	item := results.Item{Key: "source-1", Kind: "observation", Markdown: "实际观察", Data: json.RawMessage(`{"views":null}`)}
	if err := d.AppendResultItem(ctx, "tenant", "alice", r.ID, item); err != nil {
		t.Fatal(err)
	}
	if err := d.AppendResultItem(ctx, "tenant", "alice", r.ID, item); err != nil {
		t.Fatal(err)
	}
	item.Markdown = "不同数据"
	if err := d.AppendResultItem(ctx, "tenant", "alice", r.ID, item); !errors.Is(err, results.ErrConflict) {
		t.Fatal("资料幂等键冲突未拒绝", err)
	}
	saved, err := d.GetResultReport(ctx, "tenant", "alice", r.ID)
	if err != nil || len(saved.Items) != 1 {
		t.Fatal(saved, err)
	}
	if err := d.UpdateResultContent(ctx, "tenant", "alice", r.ID, r.Version, "过期版本", nil); !errors.Is(err, results.ErrConflict) {
		t.Fatal("过期正文覆盖了新资料", err)
	}
	if err := d.UpdateResultContent(ctx, "tenant", "alice", r.ID, saved.Version, "更新后的正文", saved.Data); err != nil {
		t.Fatal(err)
	}
	page, err := d.ListResultReports(ctx, "tenant", "alice", results.Filter{Tag: "美食"})
	if err != nil || len(page.Items) != 1 {
		t.Fatal(page, err)
	}
}

func TestResultsArchiveIsAtomicAndSurvivesCancellation(t *testing.T) {
	d := resultDB(t)
	ctx := context.Background()
	c, err := d.SaveResultCategory(ctx, "a", "user", results.Category{Name: "每日汇报"})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := execution.NewSnapshot("script", nil, map[string]string{"query": "测试"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := results.Attach(snapshot, operation.Principal{TenantID: "a", ActorID: "user"}, &results.Destination{Enabled: true, CategoryID: c.ID, Subject: "项目A"}); err != nil {
		t.Fatal(err)
	}
	run := execution.Run{ID: "archive-run", TenantID: "a", BatchID: "archive-batch", DeviceID: "phone", Flow: "通用工作流", Title: "测试", Steps: 1, Snapshot: snapshot}
	if _, _, err := d.CreateBatch(ctx, []execution.Run{run}, "archive-key", strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	id := results.RunReportID("a", run.ID)
	r, err := d.GetResultReport(ctx, "a", "user", id)
	if err != nil || r.State != "collecting" {
		t.Fatal(r, err)
	}
	if err := d.AppendResultItem(ctx, "a", "user", id, results.Item{Key: "first", Kind: "observation", Markdown: "中断前已保存"}); err != nil {
		t.Fatal(err)
	}
	if err := d.FinishRun(ctx, "a", run.ID, execution.Canceled, 0, execution.Outcome{StopReason: "user_canceled", SuccessBy: "none"}); err != nil {
		t.Fatal(err)
	}
	if err := d.ProjectResultReports(ctx); err != nil {
		t.Fatal(err)
	}
	r, err = d.GetResultReport(ctx, "a", "user", id)
	if err != nil || r.State != "canceled" || len(r.Items) != 1 || !strings.Contains(r.Markdown, "canceled") {
		t.Fatal(r, err)
	}
	// 已提交的自定义分析不会被后台状态投影覆盖。
	if err := d.UpdateResultContent(ctx, "a", "user", id, r.Version, "保留的人工摘要", json.RawMessage(`{"verified":false}`)); err != nil {
		t.Fatal(err)
	}
	if err := d.ProjectResultReports(ctx); err != nil {
		t.Fatal(err)
	}
	r, err = d.GetResultReport(ctx, "a", "user", id)
	if err != nil || r.Markdown != "保留的人工摘要" {
		t.Fatal(r, err)
	}
	// 不可用分类让整个任务预约回滚，不能留下无归档的已排队任务。
	run.ID = "invalid-run"
	run.BatchID = "invalid-batch"
	copySnapshot := *snapshot
	copySnapshot.References = map[string]string{}
	if err := results.Attach(&copySnapshot, operation.Principal{TenantID: "a", ActorID: "user"}, &results.Destination{Enabled: true, CategoryID: "missing"}); err != nil {
		t.Fatal(err)
	}
	run.Snapshot = &copySnapshot
	if _, _, err := d.CreateBatch(ctx, []execution.Run{run}, "invalid-key", strings.Repeat("b", 64)); !errors.Is(err, results.ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := d.GetRun(ctx, "a", run.ID); !errors.Is(err, execution.ErrNotFound) {
		t.Fatal("归档失败时仍创建了任务", err)
	}
}

func TestResultsCipherBoundToOwnerAndReport(t *testing.T) {
	d := resultDB(t)
	ctx := context.Background()
	c, _ := d.SaveResultCategory(ctx, "a", "alice", results.Category{Name: "私有"})
	r, err := d.CreateResultReport(ctx, "a", "alice", "one", results.Create{CategoryID: c.ID, Title: "凭据以外的私有业务数据", Markdown: "不可跨用户替换"})
	if err != nil {
		t.Fatal(err)
	}
	var sealed []byte
	if err := d.db.QueryRowContext(ctx, `SELECT body FROM result_reports WHERE id=?`, r.ID).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sealed), "不可跨用户替换") {
		t.Fatal("正文以明文落库")
	}
	var body resultBody
	if err := openResult("a", "bob", r.ID, sealed, &body); !errors.Is(err, results.ErrNotFound) {
		t.Fatal("密文没有绑定所属用户", err)
	}
}

func TestResultsProjectsMarkdownWithoutUpgradingModelVerification(t *testing.T) {
	d := resultDB(t)
	ctx := context.Background()
	c, err := d.SaveResultCategory(ctx, "a", "author", results.Category{Name: "运营成果"})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, _ := execution.NewSnapshot("script", nil, nil, nil)
	if err := results.Attach(snapshot, operation.Principal{TenantID: "a", ActorID: "author"}, &results.Destination{Enabled: true, CategoryID: c.ID, TitleTemplate: "固定名称"}); err != nil {
		t.Fatal(err)
	}
	run := execution.Run{ID: "md-run", TenantID: "a", BatchID: "md-batch", DeviceID: "phone", Title: "脚本名", Flow: "通用脚本", Steps: 1, Snapshot: snapshot}
	if _, _, err := d.CreateBatch(ctx, []execution.Run{run}, "md-key", strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if err := d.Transition(ctx, "a", run.ID, execution.Running, 0); err != nil {
		t.Fatal(err)
	}
	if err := d.FinishRun(ctx, "a", run.ID, execution.Completed, 1, execution.Outcome{StopReason: "script_returned", SuccessBy: "model", Output: json.RawMessage(`{"markdown":"## 实际摘要","data":{"schemaVersion":1,"unknownMetric":null}}`)}); err != nil {
		t.Fatal(err)
	}
	if err := d.ProjectResultReports(ctx); err != nil {
		t.Fatal(err)
	}
	r, err := d.GetResultReport(ctx, "a", "author", results.RunReportID("a", run.ID))
	if err != nil || r.Markdown != "## 实际摘要" || r.Title != "固定名称" || r.ExecutionState != "completed" || r.SuccessBy != "model" || !strings.Contains(string(r.Data), `"unknownMetric":null`) {
		t.Fatal(r, err)
	}
	var stored execution.Run
	stored, err = d.GetRun(ctx, "a", run.ID)
	if err != nil || stored.State != execution.Completed || stored.Outcome.Success != nil {
		t.Fatal("归档提升了业务成功等级", stored, err)
	}
}

// 旧的只读模板只返回 message，新工具可返回 summary；两者都应展示正文并保留原始数据。
func TestResultsProjectsTextOutputWithoutBusinessSpecificTemplate(t *testing.T) {
	for _, field := range []string{"message", "summary"} {
		t.Run(field, func(t *testing.T) {
			d := resultDB(t)
			ctx := context.Background()
			c, err := d.SaveResultCategory(ctx, "a", "author", results.Category{Name: "通用成果"})
			if err != nil {
				t.Fatal(err)
			}
			snapshot, _ := execution.NewSnapshot("script", nil, nil, nil)
			if err := results.Attach(snapshot, operation.Principal{TenantID: "a", ActorID: "author"}, &results.Destination{Enabled: true, CategoryID: c.ID}); err != nil {
				t.Fatal(err)
			}
			run := execution.Run{ID: "text-run", TenantID: "a", BatchID: "text-batch", DeviceID: "phone", Title: "脚本", Flow: "通用脚本", Steps: 1, Snapshot: snapshot}
			if _, _, err := d.CreateBatch(ctx, []execution.Run{run}, "text-key", strings.Repeat("d", 64)); err != nil {
				t.Fatal(err)
			}
			if err := d.Transition(ctx, "a", run.ID, execution.Running, 0); err != nil {
				t.Fatal(err)
			}
			output, _ := json.Marshal(map[string]any{field: "## 实际汇报\n读取到的内容", "steps": 2})
			if err := d.FinishRun(ctx, "a", run.ID, execution.Completed, 1, execution.Outcome{StopReason: "script_returned", SuccessBy: "none", Output: output}); err != nil {
				t.Fatal(err)
			}
			if err := d.ProjectResultReports(ctx); err != nil {
				t.Fatal(err)
			}
			r, err := d.GetResultReport(ctx, "a", "author", results.RunReportID("a", run.ID))
			if err != nil || !strings.Contains(r.Markdown, "## 实际汇报\n读取到的内容") || !strings.Contains(r.Markdown, "不代表业务效果已经验证") || string(r.Data) != string(output) || r.SuccessBy != "none" {
				t.Fatal("正文未展示、数据被改写或误报验证成功", r, err)
			}
			if _, err := d.GetResultReport(ctx, "a", "other-user", r.ID); !errors.Is(err, results.ErrNotFound) {
				t.Fatal("展示公开答复改变了报告归属", err)
			}
		})
	}
}
