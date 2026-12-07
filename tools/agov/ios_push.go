package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

func cmdIOSPush(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: agov ios push <forwarded host:port> <main.go>")
	}
	source, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	conn, err := net.DialTimeout("tcp", args[0], 10*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	return runIOSPush(conn, string(source), os.Stdout)
}

func runIOSPush(conn net.Conn, source string, output io.Writer) error {
	body, err := json.Marshal(map[string]string{"cmd": "run", "src": source})
	if err != nil {
		return err
	}
	if len(body) > 16<<20 {
		return fmt.Errorf("source request exceeds 16 MiB")
	}
	frame := make([]byte, 4+len(body))
	binary.BigEndian.PutUint32(frame, uint32(len(body)))
	copy(frame[4:], body)
	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	for len(frame) > 0 {
		n, e := conn.Write(frame)
		if e != nil {
			return e
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		frame = frame[n:]
	}
	conn.SetWriteDeadline(time.Time{})
	for {
		var header [4]byte
		if _, err = io.ReadFull(conn, header[:]); err != nil {
			return fmt.Errorf("read push response: %w", err)
		}
		size := binary.BigEndian.Uint32(header[:])
		if size == 0 || size > 16<<20 {
			return fmt.Errorf("invalid push frame size %d", size)
		}
		data := make([]byte, int(size))
		if _, err = io.ReadFull(conn, data); err != nil {
			return err
		}
		var event struct {
			Event, Msg string
			Code       int
		}
		if err = json.Unmarshal(data, &event); err != nil {
			return err
		}
		switch event.Event {
		case "log":
			fmt.Fprintln(output, event.Msg)
		case "done":
			if event.Code != 0 {
				return fmt.Errorf("iOS source exited with code %d", event.Code)
			}
			return nil
		case "error":
			return fmt.Errorf("iOS source: %s", event.Msg)
		case "pong":
		default:
			return fmt.Errorf("unknown push event %q", event.Event)
		}
	}
}
