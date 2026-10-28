package identity

import "testing"

func TestResourceScopes(t *testing.T) {
	group := Scope{TenantID: "a", Groups: []string{"sales"}}
	if !group.CanAccessDevice("a", "sales") {
		t.Fatal("own group rejected")
	}
	if group.CanAccessDevice("b", "sales") || group.CanAccessDevice("a", "finance") || group.CanAccessDevice("", "sales") {
		t.Fatal("resource boundary bypassed")
	}
	if Owns("", "") || Owns("a", "b") || !Owns("a", "a") {
		t.Fatal("ownership boundary invalid")
	}
	if !(Scope{Privileged: true}).CanAccessDevice("b", "sales") {
		t.Fatal("explicit administrative scope rejected")
	}
}
