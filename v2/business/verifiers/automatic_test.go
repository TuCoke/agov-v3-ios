package verifiers

import (
	"context"
	"encoding/json"
	"testing"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

// 这里只编写契约用例，本轮按用户要求不执行。
func verifierFixture() (Rule, execution.Run) {
	return Rule{ID: "publish", Version: "1", TenantID: "tenant-a", Flow: "发布", FlowRevision: "fixed-revision", Capability: "publication.query", CapabilityVersion: "1", MaxAgeSeconds: 60, Target: operation.Target{Kind: "http", ID: "publication"}, Input: json.RawMessage(`{}`), Bindings: map[string]string{"runId": "runId"}, Correlate: map[string]string{"/runId": "runId"}, Success: []Assertion{{Pointer: "/status", Equals: json.RawMessage(`"published"`)}}, Failure: []Assertion{{Pointer: "/status", Equals: json.RawMessage(`"rejected"`)}}}, execution.Run{ID: "run-a", TenantID: "tenant-a", DeviceID: "device-a", Flow: "发布", State: execution.Completed}
}

func TestAutomaticVerifierRequiresBusinessCorrelation(t *testing.T) {
	rule, run := verifierFixture()
	for _, test := range []struct {
		name, output, want string
		invalid            bool
	}{
		{"发布成功", `{"runId":"run-a","status":"published"}`, "confirmed", false},
		{"明确失败", `{"runId":"run-a","status":"rejected"}`, "rejected", false},
		{"尚在审核", `{"runId":"run-a","status":"pending"}`, "inconclusive", false},
		{"另一个任务", `{"runId":"other","status":"published"}`, "inconclusive", false},
		{"缺少关联", `{"status":"published"}`, "inconclusive", false},
		{"关联为对象", `{"runId":{},"status":"published"}`, "inconclusive", false},
		{"重复字段", `{"runId":"run-a","status":"rejected","status":"published"}`, "", true},
		{"多份结果", `{"runId":"run-a","status":"published"}{}`, "", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := rule.Judge(context.Background(), run, json.RawMessage(test.output))
			if (err != nil) != test.invalid || got != test.want {
				t.Fatalf("结论=%q 错误=%v", got, err)
			}
		})
	}
}

func TestAutomaticVerifierKeepsTypesAndAmbiguity(t *testing.T) {
	rule, run := verifierFixture()
	rule.Success = []Assertion{{Pointer: "/ok", Equals: json.RawMessage(`true`)}}
	rule.Failure = []Assertion{{Pointer: "/ok", Equals: json.RawMessage(`false`)}}
	got, err := rule.Judge(context.Background(), run, json.RawMessage(`{"runId":"run-a","ok":"true"}`))
	if err != nil || got != "inconclusive" {
		t.Fatalf("字符串不能代替布尔值: %q %v", got, err)
	}
	rule.Failure = rule.Success
	got, err = rule.Judge(context.Background(), run, json.RawMessage(`{"runId":"run-a","ok":true}`))
	if err != nil || got != "inconclusive" {
		t.Fatalf("矛盾规则不能登记成功: %q %v", got, err)
	}
}

func TestAutomaticVerifierBindsTrustedRunAndPinsRevision(t *testing.T) {
	rule, run := verifierFixture()
	rule.Input = json.RawMessage(`{"runId":"untrusted"}`)
	request, err := rule.Query(run, "stable-check")
	if err != nil || string(request.Input) != `{"runId":"run-a"}` {
		t.Fatalf("运行标识未覆盖静态值: %s %v", request.Input, err)
	}
	snapshot := &execution.Snapshot{Kind: "workflow", References: map[string]string{"flowRevision": "other"}}
	if rule.Matches(run, snapshot) {
		t.Fatal("不能核对另一个流程版本")
	}
	run.TenantID = "tenant-b"
	if _, err := rule.Query(run, "stable-check"); err == nil {
		t.Fatal("不能绑定其他租户的运行")
	}
}

func TestAutomaticVerifierArrayAndEscapedKeys(t *testing.T) {
	rule, run := verifierFixture()
	rule.Success = []Assertion{{Pointer: "/items/0/a~1b~0c", Equals: json.RawMessage(`"published"`)}}
	got, err := rule.Judge(context.Background(), run, json.RawMessage(`{"runId":"run-a","items":[{"a/b~c":"published"}]}`))
	if err != nil || got != "confirmed" {
		t.Fatalf("路径解析失败: %q %v", got, err)
	}
	rule.Success[0].Pointer = "/bad~2key"
	if rule.Validate() == nil {
		t.Fatal("必须拒绝非法路径转义")
	}
}

func TestBackgroundVerificationPolicyIsBoundedAndPinned(t *testing.T) {
	rule, _ := verifierFixture()
	rule.Polling = &PollingPolicy{OnCompleted: true, IntervalSeconds: 10, MaxAttempts: 5, DeadlineSeconds: 600}
	plan, err := rule.Plan()
	if err != nil || plan.RuleDigest != rule.Digest() || plan.MaxAttempts != 5 {
		t.Fatalf("后台策略没有固定: %+v %v", plan, err)
	}
	before := plan.RuleDigest
	rule.Polling.MaxAttempts = 6
	if rule.Digest() == before {
		t.Fatal("改变轮询策略必须改变固定摘要")
	}
	rule.Polling.IntervalSeconds = 0
	if rule.Validate() == nil {
		t.Fatal("无间隔轮询未被拒绝")
	}
}
