package execution

import (
	"autogov1/v2/core/operation"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
)

// VerificationPlan 是提交时固定的核对策略，存入私有派发信封，不向客户端返回规则正文。
type VerificationPlan struct {
	RuleID          string          `json:"ruleId"`
	RuleDigest      string          `json:"ruleDigest"`
	Rule            json.RawMessage `json:"rule"`
	IntervalSeconds int64           `json:"intervalSeconds"`
	MaxAttempts     int             `json:"maxAttempts"`
	DeadlineSeconds int64           `json:"deadlineSeconds"`
	DelaySeconds    int64           `json:"delaySeconds"`
}

// VerificationJob 独立于手机运行终态，轮询只查询业务状态，绝不重发原发布动作。
type VerificationJob struct {
	ID              string              `json:"id"`
	TenantID        string              `json:"-"`
	RunID           string              `json:"runId"`
	RuleID          string              `json:"ruleId"`
	RuleDigest      string              `json:"ruleDigest"`
	State           string              `json:"state"`
	Version         int64               `json:"version"`
	Attempts        int                 `json:"attempts"`
	ExpectedVersion int64               `json:"expectedVersion"`
	NextAt          int64               `json:"nextAt"`
	Deadline        int64               `json:"deadline"`
	CreatedAt       int64               `json:"createdAt"`
	UpdatedAt       int64               `json:"updatedAt"`
	ErrorCode       string              `json:"errorCode,omitempty"`
	LastOperationID string              `json:"lastOperationId,omitempty"`
	Plan            VerificationPlan    `json:"-"`
	Principal       operation.Principal `json:"-"`
}

type VerificationJobLease struct {
	Job   VerificationJob
	Owner string
	Token string
}

type VerificationJobEvent struct {
	Sequence    int64  `json:"sequence"`
	State       string `json:"state"`
	Attempt     int    `json:"attempt"`
	ErrorCode   string `json:"errorCode,omitempty"`
	OperationID string `json:"operationId,omitempty"`
	At          int64  `json:"at"`
}

func VerificationAttemptID(job VerificationJob) string {
	return "check-" + job.ID + "-" + strconv.Itoa(job.Attempts)
}

func VerificationOperationKey(tenant, run, actor, digest string, version int64, check string) string {
	body, _ := json.Marshal([]any{tenant, run, actor, digest, version, check})
	sum := sha256.Sum256(body)
	return "verify:" + hex.EncodeToString(sum[:])
}
