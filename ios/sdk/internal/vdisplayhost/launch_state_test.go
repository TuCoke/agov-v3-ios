package vdisplayhost

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLaunchWaitsForStableRemoteSource(t *testing.T) {
	ready := launchSource{ContextSource: "frontboard", BundleID: "test.app", SceneID: "scene", ContextID: 7, PID: 42, Generation: 3}
	pending := ready
	pending.Pending = true
	replaced := ready
	replaced.ContextID = 8
	sources := []launchSource{pending, ready, replaced, replaced}
	calls := 0
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := waitLaunchSource(ctx, "test.app", 3, 0, func() (launchSource, error) {
		if calls == len(sources) {
			t.Fatal("wait did not recognize the stable source")
		}
		source := sources[calls]
		calls++
		return source, nil
	})
	if err != nil || calls != 4 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestLaunchRejectsStaleOrFailedSource(t *testing.T) {
	base := launchSource{ContextSource: "frontboard", BundleID: "test.app", SceneID: "scene", ContextID: 7, PID: 42, Generation: 3}
	for _, change := range []func(*launchSource){
		func(s *launchSource) { s.Generation++ },
		func(s *launchSource) { s.ContextSource = "local" },
		func(s *launchSource) { s.BundleID = "other.app" },
		func(s *launchSource) { s.Error = "transaction cancelled" },
	} {
		source := base
		change(&source)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		err := waitLaunchSource(ctx, "test.app", 3, 0, func() (launchSource, error) { return source, nil })
		cancel()
		if err == nil {
			t.Fatalf("accepted invalid source: %+v", source)
		}
	}
	transport := errors.New("disconnected")
	if err := waitLaunchSource(context.Background(), "test.app", 3, 0, func() (launchSource, error) { return base, transport }); !errors.Is(err, transport) {
		t.Fatal(err)
	}
}

func TestLaunchNoContextTimesOutAndCancellationDoesNotPoll(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := waitLaunchSource(ctx, "test.app", 3, 0, func() (launchSource, error) { t.Fatal("polled after cancellation"); return launchSource{}, nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	err = waitLaunchSource(ctx, "test.app", 3, time.Millisecond, func() (launchSource, error) {
		return launchSource{ContextSource: "frontboard", BundleID: "test.app", Generation: 3}, nil
	})
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "render context") {
		t.Fatal(err)
	}
}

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

func TestLaunchTimeoutReportsColdStartStage(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	err := waitLaunchSource(ctx, "test.app", 3, time.Millisecond, func() (launchSource, error) {
		return launchSource{ContextSource: "frontboard", BundleID: "test.app", Generation: 3,
			LaunchMode: "cold-start", LaunchPhase: "waiting-render-context", PreviousPID: 41,
			PID: 42, TargetRestarted: true}, nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	for _, part := range []string{"mode=cold-start", "phase=waiting-render-context", "previousPID=41", "pid=42", "context=0", "restarted=true"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("missing %q: %v", part, err)
		}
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
