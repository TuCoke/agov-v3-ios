package dispatch

import "autogov1/v2/core/workflow/engine"

// Job 一台设备要跑的一份活。
type Job struct {
	Revision   string `json:"flowRevision,omitempty"`
	work       *WorkJob
	DeviceID   string            `json:"deviceId"`
	MaterialID string            `json:"materialId"`
	Title      string            `json:"title"`
	Steps      []flows.Step      `json:"steps"`
	Params     map[string]string `json:"params"`
}

// Plan 派发计划:每台设备一份,展开好、可直接执行。
