package vdisplayhost

import (
	"encoding/json"
	"testing"
)

func TestSourceFlagSupportsOldAndNewNativeHosts(t *testing.T) {
	for _, raw := range []string{`{"pending":true,"attached":false}`, `{"pending":1,"attached":0}`} {
		var row struct {
			Pending  sourceFlag  `json:"pending"`
			Attached *sourceFlag `json:"attached"`
		}
		if err := json.Unmarshal([]byte(raw), &row); err != nil || !bool(row.Pending) || row.Attached == nil || bool(*row.Attached) {
			t.Fatalf("%s: %+v %v", raw, row, err)
		}
	}
	for _, raw := range []string{`2`, `"true"`, `null`} {
		var f sourceFlag
		if json.Unmarshal([]byte(raw), &f) == nil {
			t.Fatal("accepted", raw)
		}
	}
}
