package tasks

import (
	"autogov1/v2/core/identity/access"
	"testing"
)

func TestJobOwnershipAndCurrentDeviceScope(t *testing.T) {
	m := New(nil)
	m.jobs = []*Job{{ID: "j", TenantID: "a", Tasks: []*Task{{DeviceID: "phone"}}}}
	owner := "a"
	resolve := func(string) (string, string) { return owner, "sales" }
	viewer := perm.Identity{TenantID: "a", Role: perm.RoleViewer, Scope: perm.ScopeGroup, Groups: []string{"sales"}}
	if len(m.JobsFor(viewer, resolve)) != 1 || !m.CanAccess(viewer, "j", resolve) {
		t.Fatal("本租户授权任务不可见")
	}
	other := viewer
	other.TenantID = "b"
	if len(m.JobsFor(other, resolve)) != 0 || m.CanAccess(other, "j", resolve) {
		t.Fatal("跨租户访问任务")
	}
	other = viewer
	other.Groups = []string{"finance"}
	if len(m.JobsFor(other, resolve)) != 0 || m.CanAccess(other, "j", resolve) {
		t.Fatal("跨设备组访问任务")
	}
	owner = "b"
	other.TenantID = "b"
	other.Groups = []string{"sales"}
	if len(m.JobsFor(other, resolve)) != 0 || m.CanAccess(viewer, "j", resolve) {
		t.Fatal("设备转租改变了历史任务归属")
	}
}

func TestCreateForRejectsUnauthorizedBeforeFlowLookup(t *testing.T) {
	m := New(nil)
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOperator, Scope: perm.ScopeAll}
	resolve := func(string) (string, string) { return "b", "sales" }
	if _, err := m.CreateFor(actor, resolve, "missing", "", []string{"phone"}, []string{"content"}, nil); err == nil {
		t.Fatal("不应允许跨租户创建")
	}
	if len(m.Jobs()) != 0 {
		t.Fatal("拒绝后仍创建了任务")
	}
}

func TestRetryActiveJobDoesNotClearStopOrTakeover(t *testing.T) {
	m := New(nil)
	m.jobs = []*Job{{ID: "j", Tasks: []*Task{{DeviceID: "phone", State: Running}}}}
	m.stopped["j"], m.takeover["phone"] = true, true
	m.RetryOne("j", "phone")
	if !m.stopped["j"] || !m.takeover["phone"] {
		t.Fatal("重试活动任务不能解除停止或接管")
	}
}
