package vdisplayhost

import "testing"

func TestPreparedFrameIdentity(t *testing.T) {
	for _, tc := range []struct {
		name                string
		change              func(*virtualCaptureTarget)
		stale               bool
		native, want, calls int
	}{
		{"valid", nil, false, 0, 0, 1},
		{"replaced", nil, true, 0, -5, 1},
		{"native unsupported", nil, false, -1, -1, 1},
		{"no generation", func(v *virtualCaptureTarget) { v.Generation = 0 }, false, 0, -2, 0},
		{"different screen", func(v *virtualCaptureTarget) { v.DisplayID = 8 }, false, 0, -2, 0},
		{"invalid geometry", func(v *virtualCaptureTarget) { v.Width = 0 }, false, 0, -2, 0},
		{"remote scale one", func(v *virtualCaptureTarget) { v.ContextSource = "remote" }, false, 0, -1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := virtualCaptureTarget{DisplayID: 7, ContextID: 7, SceneID: "7", Generation: 1, ConnectionEpoch: 1, Width: 32, Height: 16, Scale: 1}
			if tc.change != nil {
				tc.change(&v)
			}
			queries, calls := 0, 0
			s, e := prepareEncoderTarget(7, func() (virtualCaptureTarget, bool) {
				queries++
				if queries == 2 && tc.stale {
					v.Generation++
				}
				return v, true
			}, func(int, uint64, int, int) int { calls++; return tc.native })
			if s != tc.want || calls != tc.calls || (e == nil) != (s == 0) {
				t.Fatalf("status=%d calls=%d err=%v", s, calls, e)
			}
		})
	}
}
