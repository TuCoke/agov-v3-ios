package ime

import (
	"encoding/base64"
	"net"
	"os"
	"syscall"
	"testing"
	"time"
)

func noKeyboardConn() *keyboardConn { return nil }

func TestKeyboardBroadcastMapsOperations(t *testing.T) {
	for _, tt := range []struct {
		kind             byte
		value, operation string
	}{
		{keyboardText, "中文🙂\n'\"", "text"},
		{keyboardText, "", "text"},
		{keyboardSetClip, "", "setclip"},
		{keyboardEditorAction, "6", "editor_action"},
	} {
		expected := keyboardBroadcastPrefix + tt.operation + " --es value64 '" + base64.StdEncoding.EncodeToString([]byte(tt.value)) + "'"
		got := dispatchKeyboard(noKeyboardConn, func(command string) string {
			if command != expected {
				t.Fatalf("command: %q, expected %q", command, expected)
			}
			return "Broadcasting: Intent { ... }\nBroadcast completed: result=-1, data=\"ok\""
		}, tt.kind, tt.value)
		if !got.handled || !got.ok {
			t.Fatalf("not acknowledged: %+v", got)
		}
	}
}

func TestKeyboardBroadcastOnlyAcceptsAcknowledgedClipboard(t *testing.T) {
	for _, tt := range []struct {
		output, text string
		handled      bool
	}{
		{"Broadcast completed: result=-1, data=\"中文\"", "", false},
		{"Broadcast completed: result=-1, data=\"\"", "", true},
		{"Broadcast completed: result=-1, data=\"" + base64.StdEncoding.EncodeToString([]byte("测试🙂")) + "\"\r\n", "测试🙂", true},
		{"Broadcast completed: result=-1, data=YWJj", "abc", true},
		{"Broadcast completed: result=0, data=\"YWJj\"", "", false},
		{"Broadcast completed: result=-1x, data=\"YWJj\"", "", false},
		{"Broadcast completed: result=-1", "", false},
		{"Broadcasting: Intent { warning=result=-1 }", "", false},
	} {
		got := dispatchKeyboard(noKeyboardConn, func(command string) string {
			if command != keyboardBroadcastPrefix+"getclip" {
				t.Fatalf("command: %s", command)
			}
			return tt.output
		}, keyboardGetClip, "")
		if got.handled != tt.handled || got.ok != tt.handled || got.text != tt.text {
			t.Fatalf("%q => %+v", tt.output, got)
		}
	}
}

func TestKeyboardUnixDoesNotReplayEvenOnWriteFailure(t *testing.T) {
	client, server := testKeyboardPipe(t)
	send := func() keyboardResult {
		return dispatchKeyboard(func() *keyboardConn { return client }, func(string) string {
			t.Error("replayed a Unix operation via broadcast")
			return ""
		}, keyboardText, "send once")
	}
	reply := make(chan keyboardResult, 1)
	go func() { reply <- send() }()
	if frame := readTestKeyboardFrame(t, server); frame.kind != keyboardText || frame.body != "send once" {
		t.Fatalf("wire frame: %+v", frame)
	}
	if result := <-reply; !result.handled || !result.ok {
		t.Fatalf("Unix result: %+v", result)
	}

	_ = server.Close()
	<-client.done
	if result := send(); !result.handled || result.ok {
		t.Fatalf("failed write result: %+v", result)
	}
}

func TestKeyboardPermissionDenialDisablesOnlyUnixAttempts(t *testing.T) {
	for _, tt := range []struct {
		errno         syscall.Errno
		expectedCalls int
	}{
		{syscall.EACCES, 1}, {syscall.EPERM, 1}, {syscall.ECONNREFUSED, 2},
	} {
		var link keyboardLink
		calls := 0
		dial := func(network, address string, _ time.Duration) (net.Conn, error) {
			calls++
			if network != "unix" || address != "@com.ailin.input.ime.v1" {
				t.Fatalf("unexpected dial: %s %s", network, address)
			}
			return nil, &net.OpError{Op: "dial", Net: network, Err: &os.SyscallError{Syscall: "connect", Err: tt.errno}}
		}
		for i := 0; i < 2; i++ {
			got := dispatchKeyboard(func() *keyboardConn { return link.connect(dial) }, func(string) string { return "Broadcast completed: result=-1" }, keyboardText, "ok")
			if !got.ok {
				t.Fatalf("broadcast failed after Unix error %v", tt.errno)
			}
		}
		if calls != tt.expectedCalls {
			t.Fatalf("errno=%v dial calls: %d", tt.errno, calls)
		}
	}
}
