package hub

import (
	"autogov1/v2/protocol/compat"
	"testing"
)

func TestOldConnectionCannotBecomeNewTenantDevice(t *testing.T) {
	previous := TenantResolver
	t.Cleanup(func() { TenantResolver = previous })
	owner := "a"
	TenantResolver = func(string) string { return owner }
	h := New()
	d := &Device{ID: "phone", AuthTenant: "a", conn: &SafeConn{closed: true}}
	h.devices[d.ID] = d
	if !h.CurrentDevice(d) {
		t.Fatal("原连接应有效")
	}
	owner = "b"
	if h.CurrentDevice(d) {
		t.Fatal("旧连接继承了新租户身份")
	}
	if err := h.SendCmdResult(d.ID, &proto.Cmd{Cmd: "device_info"}); err == nil {
		t.Fatal("旧连接仍能接受命令")
	}
	if got := h.Snapshot("b"); len(got) != 0 {
		t.Fatal("旧设备数据泄漏到新租户快照")
	}
}
