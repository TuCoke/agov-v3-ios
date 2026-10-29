package dispatch

import "autogov1/v2/core/execution"

var ErrOverloaded = execution.ErrDispatchCapacity

// Limits 在创建队列时固定，运行中修改会破坏并发预算。
// 排队容量包含正在执行的项目；历史展示批次不占排队容量。
type Limits struct {
	MaxActive       int
	MaxTenantActive int
	MaxQueued       int
	MaxTenantQueued int
}

func (l Limits) normalized() Limits {
	if l.MaxActive <= 0 {
		l.MaxActive = 32
	}
	if l.MaxTenantActive <= 0 {
		l.MaxTenantActive = 8
	}
	if l.MaxTenantActive > l.MaxActive {
		l.MaxTenantActive = l.MaxActive
	}
	if l.MaxQueued <= 0 {
		l.MaxQueued = 2000
	}
	if l.MaxTenantQueued <= 0 {
		l.MaxTenantQueued = 500
	}
	if l.MaxTenantQueued > l.MaxQueued {
		l.MaxTenantQueued = l.MaxQueued
	}
	return l
}
