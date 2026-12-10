package db

import (
	"path/filepath"
	"testing"
)

func TestServerStoreFlow(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "server.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	u, token, err := st.Authenticate("admin", "admin123")
	if err != nil || token == "" || u.Role != "admin" {
		t.Fatalf("Authenticate admin failed: %v", err)
	}

	lics, err := st.GenerateLicenses(2, "enterprise", 30, 100, 50, true, true)
	if err != nil || len(lics) != 2 {
		t.Fatalf("GenerateLicenses: %v", err)
	}

	u2, err := st.CreateUser("studio01", "pass1234", "user", "free", 5, 2, false, false, 1)
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	upgraded, err := st.RedeemLicense(u2.ID, lics[0].Code)
	if err != nil || upgraded.MaxDevices != 100 || !upgraded.AllowRelay {
		t.Fatalf("RedeemLicense failed: %+v err=%v", upgraded, err)
	}

	ticket, _, err := st.IssueRelayTicket(u2.ID)
	if err != nil || !st.ValidateRelayTicket(ticket) {
		t.Fatalf("relay ticket validation failed")
	}

	_ = st.RecordHeartbeat(u2.ID, u2.Username, "PC-01", 12, 3, 5)
	_ = st.RecordScriptStat(u2.ID, "demo", "android", true)

	ov, err := st.Overview()
	if err != nil || ov.OnlineAndroid != 12 || ov.OnlineIOS != 3 || ov.ActiveVDisplays != 5 || ov.ScriptRunsToday != 1 {
		t.Fatalf("unexpected overview: %+v err=%v", ov, err)
	}
}
