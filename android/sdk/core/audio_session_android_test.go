package core

import (
	"runtime"
	"testing"
	"time"
)

func TestAudioSessionReplacementAndStop(t *testing.T) {
	var sessions audioSessions
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		sessions.start(func(id uint64) { close(entered); <-release })
		close(done)
	}()
	<-entered
	next := make(chan bool, 1)
	go sessions.start(func(id uint64) {
		active := sessions.active(id)
		sessions.stop()
		next <- active && !sessions.active(id)
	})
	limit := time.Now().Add(time.Second)
	for sessions.active(1) && time.Now().Before(limit) {
		runtime.Gosched()
	}
	if sessions.active(1) {
		close(release)
		t.Fatal("replacement did not cancel previous capture")
	}
	select {
	case <-next:
		close(release)
		t.Fatal("two recorders owned the hardware")
	default:
	}
	close(release)
	<-done
	select {
	case ok := <-next:
		if !ok {
			t.Fatal("stop from callback failed")
		}
	case <-time.After(time.Second):
		t.Fatal("replacement hung")
	}
}

func TestAudioCallbackCanUnsubscribe(t *testing.T) {
	defer AudioStreamSetCallback(nil)
	AudioStreamSetCallback(func([]byte, int64, bool) { AudioStreamSetCallback(nil) })
	audioCallback()(nil, 0, true)
	if audioCallback() != nil {
		t.Fatal("callback still registered")
	}
}
