package jsrunner

import (
	"autogov1/v2/core/operation"
	"encoding/json"
	"errors"
	"testing"
)

func TestPartialReportKeepsFailureAndOutput(t *testing.T) {
	output := json.RawMessage(`{"execution":{"state":"failed","reason":"列表超时"},"data":{"recordedCount":3}}`)
	gateCalled := false
	outcome, err := scriptOutcome(output, func(int, int) error { gateCalled = true; return nil })
	if !errors.Is(err, operation.ErrExecutionFailed) || outcome.StopReason != "script_partial_failed" || string(outcome.Output) != string(output) || gateCalled {
		t.Fatalf("部分成果不应变成完成: %+v %v gate=%v", outcome, err, gateCalled)
	}
}
func TestNormalScriptOutputStillCompletes(t *testing.T) {
	called := false
	outcome, err := scriptOutcome(json.RawMessage(`{"data":{"recordedCount":3}}`), func(step, total int) error { called = step == 1 && total == 1; return nil })
	if err != nil || !called || outcome.StopReason != "script_returned" {
		t.Fatalf("%+v %v", outcome, err)
	}
}
