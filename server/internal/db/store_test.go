package db

import (
	"encoding/base32"
	"errors"
	"path/filepath"
	"testing"
	"time"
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

	// Relay devices registration & lookup
	if err := st.PutRelayDevices(u2.ID, "PC-01", []RelayDevice{
		{DeviceID: "dev-1", Name: "Mi13", Platform: "android"},
	}); err != nil {
		t.Fatalf("PutRelayDevices: %v", err)
	}
	rdevs, err := st.ListRelayDevices(u2.ID)
	if err != nil || len(rdevs) != 1 || rdevs[0].DeviceID != "dev-1" {
		t.Fatalf("ListRelayDevices: %+v err=%v", rdevs, err)
	}

	// TOTP setup / enable / login check
	secret, uri, err := st.TOTPSetup(u2.ID)
	if err != nil || secret == "" || uri == "" {
		t.Fatalf("TOTPSetup: %v", err)
	}
	rawSec, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	code := totpCode(rawSec, uint64(time.Now().Unix()/30))
	if err := st.TOTPEnable(u2.ID, code); err != nil {
		t.Fatalf("TOTPEnable: %v", err)
	}
	if _, _, err := st.AuthenticateWithTOTP("studio01", "pass1234", ""); !errors.Is(err, ErrTOTPRequired) {
		t.Fatalf("expected ErrTOTPRequired, got %v", err)
	}
	if _, tok, err := st.AuthenticateWithTOTP("studio01", "pass1234", code); err != nil || tok == "" {
		t.Fatalf("AuthenticateWithTOTP failed: %v", err)
	}

	// ChangePassword invalidates old password
	if err := st.ChangePassword(u2.ID, "pass1234", "newpass5678"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if _, _, err := st.AuthenticateWithTOTP("studio01", "pass1234", code); err == nil {
		t.Fatalf("old password should fail")
	}
	if _, _, err := st.AuthenticateWithTOTP("studio01", "newpass5678", code); err != nil {
		t.Fatalf("new password failed: %v", err)
	}

	_ = st.RecordHeartbeat(u2.ID, u2.Username, "PC-01", 12, 3, 5)
	_ = st.RecordScriptStat(u2.ID, "demo", "android", true)

	ov, err := st.Overview()
	if err != nil || ov.OnlineAndroid != 12 || ov.OnlineIOS != 3 || ov.ActiveVDisplays != 5 || ov.ScriptRunsToday != 1 {
		t.Fatalf("unexpected overview: %+v err=%v", ov, err)
	}
}
