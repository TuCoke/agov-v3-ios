package vdisplayhost

import (
	"image"
	"testing"
)

func TestDirectCaptureContract(t *testing.T) {
	valid := virtualCaptureTarget{DisplayID: 7, ContextID: 9, SceneID: "page", Width: 2, Height: 3, Scale: 3, ConnectionEpoch: 1}
	for _, tc := range []struct {
		name             string
		id               int
		lookupOK         bool
		change           func(*virtualCaptureTarget)
		replace          bool
		native, status   int
		source           bool
		queries, renders int
	}{
		{"invalid ID", 0, true, nil, false, 0, -1, false, 0, 0},
		{"unavailable", 7, false, nil, false, 0, -1, false, 1, 0},
		{"no source", 7, true, func(t *virtualCaptureTarget) { t.ContextID = 0 }, false, 0, -2, false, 1, 0},
		{"wrong display", 7, true, func(t *virtualCaptureTarget) { t.DisplayID++ }, false, 0, -2, true, 1, 0},
		{"unsupported scale", 7, true, func(t *virtualCaptureTarget) { t.Scale = 1 }, false, 0, -1, true, 1, 0},
		{"unsupported renderer", 7, true, nil, false, -1, -1, true, 1, 1},
		{"native error", 7, true, nil, false, -3, -3, true, 1, 1},
		{"source replaced", 7, true, nil, true, 0, -5, true, 2, 1},
		{"success", 7, true, nil, false, 0, 0, true, 2, 1},
		{"two-times display", 7, true, func(t *virtualCaptureTarget) { t.Scale = 2 }, false, 0, 0, true, 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			queries, renders := 0, 0
			img, status, has, err := captureDirect(tc.id, func(int) (virtualCaptureTarget, bool) {
				queries++
				target := valid
				if tc.change != nil {
					tc.change(&target)
				}
				if queries == 2 && tc.replace {
					target.Generation++
				}
				return target, tc.lookupOK
			}, func(_ virtualCaptureTarget, img *image.NRGBA) int { renders++; img.Pix[0] = 99; return tc.native })
			if status != tc.status || has != tc.source || (err == nil) != (status == 0) || queries != tc.queries || renders != tc.renders {
				t.Fatalf("status=%d hasSource=%t err=%v queries=%d renders=%d", status, has, err, queries, renders)
			}
			if status == 0 {
				if img == nil || img.Bounds() != image.Rect(0, 0, 2, 3) || img.Pix[0] != 99 {
					t.Fatal("invalid output pixels")
				}
			} else if img != nil {
				t.Fatal("published failed frame")
			}
		})
	}
}

func TestEncoderLocalTargetGuards(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*virtualCaptureTarget)
		stale  bool
		want   int
	}{
		{"local", nil, false, 0},
		{"no generation", func(v *virtualCaptureTarget) { v.Generation = 0 }, false, -1},
		{"remote", func(v *virtualCaptureTarget) { v.ContextSource = "remote" }, false, -1},
		{"different context", func(v *virtualCaptureTarget) { v.ContextID++ }, false, -1},
		{"different scene", func(v *virtualCaptureTarget) { v.SceneID = "other" }, false, -1},
		{"retired", nil, true, -5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := virtualCaptureTarget{DisplayID: 7, ContextID: 7, SceneID: "7", Generation: 1, Width: 2, Height: 3, Scale: 1, ConnectionEpoch: 1}
			if tc.change != nil {
				tc.change(&v)
			}
			queries := 0
			img, status, _, _ := captureDirectFormat(7, func(int) (virtualCaptureTarget, bool) {
				queries++
				if queries == 2 && tc.stale {
					v.Generation++
				}
				return v, true
			}, func(virtualCaptureTarget, *image.NRGBA) int { return 0 }, true)
			if status != tc.want || (img != nil) != (status == 0) {
				t.Fatalf("status=%d image=%v", status, img != nil)
			}
		})
	}
}
