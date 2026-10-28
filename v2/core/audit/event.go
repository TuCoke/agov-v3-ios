// Package audit 定义操作审计事件；审计请求不等于证明设备副作用已完成。
package audit

import "context"

type Event struct {
	ID         string `json:"id"`
	TenantID   string `json:"-"`
	ActorID    string `json:"actorId"`
	Source     string `json:"source"`
	Action     string `json:"action"`
	TargetKind string `json:"targetKind"`
	TargetID   string `json:"targetId"`
	RunID      string `json:"runId,omitempty"`
	Phase      string `json:"phase"`
	At         int64  `json:"at"`
}

type Page struct {
	Items    []Event `json:"items"`
	BeforeAt int64   `json:"beforeAt,omitempty"`
	BeforeID string  `json:"beforeId,omitempty"`
}

type Store interface {
	AppendAuditEvents(context.Context, []Event) error
	AuditEvents(context.Context, string, string, int64, string, int) (Page, error)
}
