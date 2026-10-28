package tasks

import (
	"autogov1/v2/core/identity/access"
	"fmt"
)

// CanAccess 同时检查任务原始归属和设备当前授权。
// 设备转租不会把历史任务的归属一起转移。
func (m *Manager) CanAccess(actor perm.Identity, jobID string, resolve func(string) (string, string)) bool {
	for _, j := range m.Jobs() {
		if j.ID != jobID {
			continue
		}
		if j.TenantID == "" || actor.TenantID != j.TenantID || resolve == nil {
			return false
		}
		for _, task := range j.Tasks {
			tenant, group := resolve(task.DeviceID)
			if tenant == "" || !actor.CanTouchDevice(tenant, group) {
				return false
			}
		}
		return len(j.Tasks) > 0
	}
	return false
}

func (m *Manager) JobsFor(actor perm.Identity, resolve func(string) (string, string)) []*Job {
	jobs := m.Jobs()
	out := make([]*Job, 0, len(jobs))
	for _, j := range jobs {
		if !actor.Can(perm.DeviceView) || j.TenantID == "" || actor.TenantID != j.TenantID || resolve == nil {
			continue
		}
		allowed := len(j.Tasks) > 0
		for _, task := range j.Tasks {
			tenant, group := resolve(task.DeviceID)
			if tenant == "" || !actor.CanTouchDevice(tenant, group) {
				allowed = false
				break
			}
		}
		if allowed {
			out = append(out, j)
		}
	}
	return out
}

func (m *Manager) CreateFor(actor perm.Identity, resolve func(string) (string, string), flow, variable string, devices, contents []string, names map[string]string) (*Job, error) {
	if actor.TenantID == "" || !actor.Can(perm.DeviceControl) || resolve == nil {
		return nil, fmt.Errorf("无权创建任务")
	}
	for _, device := range devices {
		tenant, group := resolve(device)
		if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			return nil, fmt.Errorf("设备不存在或无权访问")
		}
	}
	return m.create(actor.TenantID, flow, variable, devices, contents, names, func(device string) bool {
		tenant, group := resolve(device)
		return tenant == actor.TenantID && actor.CanTouchDevice(tenant, group)
	}, actor.OperationPrincipal())
}
