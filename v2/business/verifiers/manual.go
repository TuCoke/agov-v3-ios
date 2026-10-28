// Package verifiers 定义业务结果的核对规则，不能把动作回执直接解释为业务成功。
package verifiers

import (
	"fmt"
	"strings"
	"time"

	"autogov1/v2/core/artifact"
	"autogov1/v2/core/execution"
)

// Manual 只能使用入口认证后装配的身份及仓库读取的证据，不能接受客户端自报摘要。
func Manual(run execution.Run, actor, verdict, note string, evidence []artifact.Metadata, now time.Time) (execution.Verification, error) {
	result := execution.Verification{}
	note = strings.TrimSpace(note)
	if run.TenantID == "" || run.ID == "" || actor == "" || len(actor) > 128 || run.State != execution.Completed {
		return result, fmt.Errorf("只允许核对已完成且待验证的运行")
	}
	if (verdict != "confirmed" && verdict != "rejected") || len(note) < 1 || len(note) > 2000 || len(evidence) < 1 || len(evidence) > 20 {
		return result, fmt.Errorf("核对需要明确结论、说明及 1 至 20 份证据")
	}
	result = execution.Verification{TenantID: run.TenantID, RunID: run.ID, RunVersion: run.Version, ActorID: actor, Verdict: verdict, Source: "human", Note: note, CreatedAt: now.UnixMilli(), Evidence: []execution.VerificationEvidence{}}
	seen := map[string]bool{}
	for _, item := range evidence {
		if item.TenantID != run.TenantID || item.RunID != run.ID || item.DeviceID != run.DeviceID || item.ExpiresAt <= now.UnixMilli() || len(item.SHA256) != 64 || seen[item.ID] {
			return execution.Verification{}, fmt.Errorf("证据已到期、重复或不属于当前运行")
		}
		seen[item.ID] = true
		result.Evidence = append(result.Evidence, execution.VerificationEvidence{ID: item.ID, SHA256: item.SHA256})
	}
	return result, nil
}
