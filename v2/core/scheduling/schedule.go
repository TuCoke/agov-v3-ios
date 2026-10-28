// Package scheduling 定义持久定时调用；调度只预约操作，不重放结果未知的执行。
package scheduling

import (
	"autogov1/v2/core/operation"
	"errors"
)

var ErrConflict = errors.New("调度版本已变化或资源不可访问")

type Definition struct {
	Cron                string              `json:"cron,omitempty"`
	TimeZone            string              `json:"timeZone,omitempty"`
	Calendar            Calendar            `json:"calendar,omitempty"`
	CreationKey         string              `json:"-"`
	CreationFingerprint string              `json:"-"`
	TenantID            string              `json:"-"`
	ID                  string              `json:"id"`
	Name                string              `json:"name"`
	Version             int64               `json:"version"`
	Enabled             bool                `json:"enabled"`
	EverySeconds        int64               `json:"everySeconds"`
	NextAt              int64               `json:"nextAt"`
	UpdatedAt           int64               `json:"updatedAt"`
	Principal           operation.Principal `json:"-"`
	Request             operation.Request   `json:"-"`
	CapabilityVersion   string              `json:"capabilityVersion"`
}

type Occurrence struct {
	ID              string `json:"id"`
	ScheduleID      string `json:"scheduleId"`
	TenantID        string `json:"-"`
	DueAt           int64  `json:"dueAt"`
	State           string `json:"state"`
	OperationID     string `json:"operationId,omitempty"`
	BatchID         string `json:"batchId,omitempty"`
	UpdatedAt       int64  `json:"updatedAt"`
	ScheduleVersion int64  `json:"scheduleVersion"`
}
