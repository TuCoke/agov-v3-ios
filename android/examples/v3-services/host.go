package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/hud"
)

func checkHost() error {
	name := fmt.Sprintf("agov-host-api-%d", os.Getpid())
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: "@" + name, Net: "unix"})
	if e != nil {
		return e
	}
	defer l.Close()
	if e = os.Setenv("AGOV_HOST_SOCKET", name); e != nil {
		return e
	}
	defer os.Unsetenv("AGOV_HOST_SOCKET")
	s, e := apkctl.Connect()
	if e != nil {
		return e
	}
	defer s.Close()
	conn, e := l.AcceptUnix()
	if e != nil {
		return e
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(3 * time.Second))
	if e = s.Ready(); e != nil {
		return e
	}
	panel := hud.NewForSession(s, "test").SetText([]hud.TextItem{{Text: "hello"}})
	if e = panel.ShowWithError(); e != nil {
		return e
	}
	if e = panel.HideWithError(); e != nil {
		return e
	}
	for _, want := range []apkctl.Event{{Kind: "ready"}, {Kind: "hud", ContextID: "test", Message: "hello"}, {Kind: "hud", ContextID: "test"}} {
		var size uint32
		if e = binary.Read(conn, binary.BigEndian, &size); e != nil {
			return e
		}
		if size > 65536 {
			return fmt.Errorf("oversized frame")
		}
		body := make([]byte, size)
		if _, e = io.ReadFull(conn, body); e != nil {
			return e
		}
		var got apkctl.Event
		if e = json.Unmarshal(body, &got); e != nil {
			return e
		}
		if got != want {
			return fmt.Errorf("event mismatch %v", got)
		}
	}
	payload := []byte(`{"kind":"message","contextId":"test","message":"ack"}`)
	if _, e = conn.Write(append(binary.BigEndian.AppendUint32(nil, uint32(len(payload))), payload...)); e != nil {
		return e
	}
	conn.CloseWrite()
	ev, e := s.Next()
	if e != nil {
		return e
	}
	if ev.Kind != "message" || ev.ContextID != "test" || ev.Message != "ack" {
		return fmt.Errorf("reply mismatch")
	}
	return nil
}
