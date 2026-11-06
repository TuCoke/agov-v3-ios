package brain

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

type summaryTestBridge struct{}

func (summaryTestBridge) Perceive(context.Context, string) (Observation, error) {
	return Observation{FgApp: "test.app"}, nil
}

func (summaryTestBridge) CallAction(context.Context, string, string, map[string]any) (string, error) {
	return "已返回", nil
}

func (summaryTestBridge) Close() error { return nil }

// 覆盖真实协议解析、编排器返回和数据库收尾，防止最终汇报再次被状态提示替换。
func TestFinalSummarySurvivesOrchestrationAndJournal(t *testing.T) {
	const summary = "## 北京天气\n当前温度 9°C，晴。"
	model := &fakeModel{replies: []string{
		`<think>内部思考不作为成果</think><answer>do(action="Note", message="已读取天气页面")</answer>`,
		fmt.Sprintf(`<think>内部思考不作为成果</think><answer>finish(message=%q)</answer>`, summary),
	}}
	b := New(Config{Model: "test", MaxSteps: 3}, model, summaryTestBridge{}, nil)
	if err := b.Run(context.Background(), Task{Goal: "读取天气并汇报", DeviceID: "phone"}); err != nil {
		t.Fatal(err)
	}
	result := b.lastResult
	if result.FinalMessage != summary || result.Message() != summary || result.Human() != "执行完成" || !result.OK() || len(result.Notes) != 1 {
		t.Fatalf("最终正文或状态丢失: %+v", result)
	}
	m, db := journalManager(t)
	task := &runningTask{}
	if err := m.createRun(task, "phone", "目标", Config{Model: "test"}, RunOptions{MaxSteps: 3, Principal: operation.Principal{TenantID: "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := m.startRun(task); err != nil {
		t.Fatal(err)
	}
	if err := m.finishRun(task, result); err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(context.Background(), "a", task.run.ID)
	if err != nil {
		t.Fatal(err)
	}
	var output struct {
		Summary string   `json:"summary"`
		Notes   []string `json:"notes"`
	}
	if run.Outcome == nil || json.Unmarshal(run.Outcome.Output, &output) != nil || output.Summary != summary || len(output.Notes) != 1 {
		t.Fatalf("运行记录没有保存实际产物: %+v", run)
	}
	if run.State != execution.Completed || run.Outcome.Success != nil || strings.Contains(string(run.Outcome.Output), "内部思考") {
		t.Fatal("成果泄露推理内容或被误报为已验证成功", run)
	}
}

func TestFinalSummaryNeverFallsBackToHiddenReasoning(t *testing.T) {
	model := &fakeModel{replies: []string{`<think>这部分不是给用户的结果</think><answer>finish()</answer>`}}
	b := New(Config{Model: "test", MaxSteps: 1}, model, summaryTestBridge{}, nil)
	if err := b.Run(context.Background(), Task{DeviceID: "phone"}); err != nil {
		t.Fatal(err)
	}
	if b.lastResult.FinalMessage != "" || b.lastResult.Message() != "执行完成" || len(b.lastResult.journalOutput()) != 0 {
		t.Fatal("缺少公开答复时泄露了内部推理", b.lastResult)
	}
}

func TestFinalSummaryJournalLimitDoesNotBreakCleanup(t *testing.T) {
	result := RunResult{FinalMessage: strings.Repeat("中文<>&\"\\", 10000), Notes: []string{strings.Repeat("进度", 20000)}}
	output := result.journalOutput()
	var saved struct {
		Summary   string `json:"summary"`
		Truncated bool   `json:"truncated"`
	}
	if err := json.Unmarshal(output, &saved); err != nil || !saved.Truncated || saved.Summary == "" || !utf8.Valid(output) || !(execution.Outcome{Output: output}).Valid() {
		t.Fatalf("超长结果不能安全落库: bytes=%d, err=%v", len(output), err)
	}
	if result.Message() != result.FinalMessage || len(result.Notes) != 1 {
		t.Fatal("持久化截断污染了脚本的完整返回结果")
	}
}
