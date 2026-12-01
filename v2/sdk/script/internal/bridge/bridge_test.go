package bridge

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

func TestLostReplyInvalidatesGeneration(t *testing.T) {
	client, peer := net.Pipe()
	resetLocked()
	conn, generation = client, 12
	t.Cleanup(resetLocked)
	go func() {
		defer peer.Close()
		_, _ = readFrameFrom(peer)
	}()
	reply, _, ok := ExecAt("ui.clickh 1", 12)
	if ok || reply != UnknownReply || !errors.Is(lastFailure, io.EOF) {
		t.Fatalf("lost reply: %q, success=%v, cause=%v", reply, ok, lastFailure)
	}
	if conn != nil || !retryAfter.After(time.Now()) {
		t.Fatal("failed connection must close and enter cooldown")
	}
	reply, _, ok = ExecAt("ui.clickh 1", 12)
	if ok || reply != "err stale_handle" {
		t.Fatalf("stale handle: %q, success=%v", reply, ok)
	}
}

func TestLocalTimeoutDoesNotDispatchSecondRequest(t *testing.T) {
	entered := make(chan string, 2)
	release := make(chan struct{})
	localExchange = func(line string) ([]byte, error) {
		entered <- line
		<-release
		return []byte("ok"), nil
	}
	t.Cleanup(func() {
		close(release)
		localExchange = nil
		pendingLocal = nil
	})
	_, uncertain, err := exchange("first", 20*time.Millisecond)
	if !uncertain || !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("first request: uncertain=%v, err=%v", uncertain, err)
	}
	if _, uncertain, err := exchange("second", time.Second); !uncertain || err == nil {
		t.Fatalf("second request: uncertain=%v, err=%v", uncertain, err)
	}
	select {
	case got := <-entered:
		if got != "first" {
			t.Fatalf("unexpected request %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("first request did not reach backend")
	}
	select {
	case got := <-entered:
		t.Fatalf("second request reached backend: %q", got)
	default:
	}
}

func TestWrongReplyIDRejectsAcknowledgment(t *testing.T) {
	client, peer := net.Pipe()
	resetLocked()
	conn, generation = client, 13
	t.Cleanup(resetLocked)
	go func() {
		defer peer.Close()
		request, err := readFrameFrom(peer)
		if err != nil {
			return
		}
		id := binary.BigEndian.Uint32(request[:4])
		_, _ = peer.Write(requestFrame(id+1, "ok"))
	}()
	reply, _, ok := ExecAt("ui.clickh 1", 13)
	if ok || reply != UnknownReply || conn != nil {
		t.Fatalf("mismatched reply: %q, success=%v, connection=%v", reply, ok, conn)
	}
}
