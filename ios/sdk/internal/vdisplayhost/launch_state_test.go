package vdisplayhost

import (
	"encoding/json"
	"testing"
)

func TestNativeSourceAcknowledgement(t *testing.T) {
	var reply struct{ Source launchSource }
	if err := json.Unmarshal([]byte(`{"source":{"contextSource":"frontboard","bundleId":"test.app","pending":1}}`), &reply); err != nil {
		t.Fatal(err)
	}
	if ready, _ := reply.Source.readiness("test.app"); ready {
		t.Fatal("pending launch was reported as rendered")
	}
	var traced struct {
		launchSource
		Attached sourceFlag `json:"presentationAttached"`
	}
	if err := json.Unmarshal([]byte(`{"contextSource":"frontboard","bundleId":"test.app","sceneId":"scene","contextId":12,"pid":42,"presentationAttached":1}`), &traced); err != nil {
		t.Fatal(err)
	}
	if ready, err := traced.readiness("test.app"); !ready || err != nil || !bool(traced.Attached) {
		t.Fatalf("unexpected trace: %+v err=%v", traced, err)
	}
}

func TestLaunchNeedsTargetRenderContext(t *testing.T) {
	base := launchSource{ContextSource: "frontboard", BundleID: "test.app", SceneID: "scene", PID: 42, ContextID: 7}
	for _, tc := range []struct {
		name           string
		change         func(*launchSource)
		ready, invalid bool
	}{
		{"connected", func(*launchSource) {}, true, false},
		{"accepted without pixels", func(s *launchSource) { s.ContextID = 0 }, false, false},
		{"still pending", func(s *launchSource) { s.Pending = true }, false, false},
		{"wrong app", func(s *launchSource) { s.BundleID = "other.app" }, false, true},
		{"missing scene", func(s *launchSource) { s.SceneID = "" }, false, false},
		{"invalid pid", func(s *launchSource) { s.PID = 0 }, false, false},
		{"native failure", func(s *launchSource) { s.Error = "unavailable" }, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := base
			tc.change(&s)
			ready, err := s.readiness("test.app")
			if ready != tc.ready || (err != nil) != tc.invalid {
				t.Fatalf("ready=%v err=%v", ready, err)
			}
		})
	}
}
