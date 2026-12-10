package storage

import (
	"path/filepath"
	"testing"
	"time"

	"autogov.dev/agov-cloud/shared/protocol"
)

func TestStoreCRUD(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "agov.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer st.Close()

	groups, err := st.ListGroups()
	if err != nil || len(groups) != 1 || groups[0].ID != "default" {
		t.Fatalf("expected default group, got %+v err=%v", groups, err)
	}

	if err := st.UpsertGroup(protocol.DeviceGroup{ID: "vip", Name: "VIP测试组", SortOrder: 1}); err != nil {
		t.Fatalf("UpsertGroup: %v", err)
	}

	dev := protocol.Device{
		ID:        "6301f9c4",
		Platform:  protocol.PlatformAndroid,
		Transport: protocol.TransportUSB,
		Endpoint:  "6301f9c4",
		Model:     "Xiaomi 13",
		GroupID:   "vip",
		LastSeen:  time.Now(),
	}
	if err := st.UpsertDevice(dev); err != nil {
		t.Fatalf("UpsertDevice: %v", err)
	}

	alias := "小米13主力机"
	if err := st.UpdateDeviceMeta("6301f9c4", protocol.UpdateDeviceRequest{Alias: &alias}); err != nil {
		t.Fatalf("UpdateDeviceMeta: %v", err)
	}

	list, err := st.ListDevices()
	if err != nil || len(list) != 1 || list[0].Alias != alias {
		t.Fatalf("unexpected devices: %+v err=%v", list, err)
	}

	if err := st.SaveWindowGeometry(protocol.WindowGeometry{DeviceID: "6301f9c4", X: 100, Y: 50, Width: 420, Height: 880, Pinned: true}); err != nil {
		t.Fatalf("SaveWindowGeometry: %v", err)
	}
	g, err := st.GetWindowGeometry("6301f9c4")
	if err != nil || g == nil || !g.Pinned || g.Width != 420 {
		t.Fatalf("unexpected geometry: %+v err=%v", g, err)
	}
}
