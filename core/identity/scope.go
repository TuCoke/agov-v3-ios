// Package identity 定义与传输方式无关的资源范围授权规则。
package identity

// Scope 是经过认证的身份范围，不能直接从工具参数构造。
type Scope struct {
	TenantID   string
	AllDevices bool
	Groups     []string
	Privileged bool
}

func (s Scope) CanAccessDevice(tenant, group string) bool {
	if s.Privileged {
		return true
	}
	if tenant == "" || s.TenantID == "" || tenant != s.TenantID {
		return false
	}
	if s.AllDevices {
		return true
	}
	for _, allowed := range s.Groups {
		if allowed == group {
			return true
		}
	}
	return false
}

// Owns 检查资源的原始租户归属，特权身份也不能隐式绕过。
// 跨租户管理必须通过明确的管理用例执行。
func Owns(tenant, resourceTenant string) bool {
	return tenant != "" && resourceTenant != "" && tenant == resourceTenant
}
