package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/build"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

func iosDebugTemplate(token string) []byte {
	source := strings.ReplaceAll(strings.ReplaceAll(string(debugRuntime), "\r\n", "\n"), "\t\"syscall\"\n", "")
	start := strings.Index(source, "\tpath := filepath.Base(filepath.Dir(os.Getenv(\"AGOV_FRAMEWORK_DEX\")))")
	end := strings.Index(source[start:], "\tagovDebug.Lock()") + start
	begin := ` listener,err:=net.ListenTCP("tcp4",&net.TCPAddr{IP:net.IPv4(127,0,0,1),Port:8834})
 if err!=nil{panic(err)};defer listener.Close();listener.SetDeadline(time.Now().Add(2*time.Minute))
 var c net.Conn
 for {candidate,e:=listener.Accept();if e!=nil{panic(e)};candidate.SetReadDeadline(time.Now().Add(3*time.Second));key:=make([]byte,65);_,e=io.ReadFull(candidate,key);candidate.SetReadDeadline(time.Time{});if e==nil && string(key)==agovIOSDebugKey+"\n"{c=candidate;break};candidate.Close()}
 if _,err=io.WriteString(c,"AGOV_DAP\n");err!=nil{panic(err)}
`
	if start < 0 || end < start {
		panic("debug runtime entry changed")
	}
	return []byte(source[:start] + begin + source[end:] + "\nconst agovIOSDebugKey=" + strconv.Quote(token) + "\n")
}

func instrumentIOSDebug(project, stage string) error {
	c, err := ensureInspectorConfig(project)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(project)
	if err != nil {
		return err
	}
	names := []string{}
	ctx := build.Default
	ctx.GOOS = "ios"
	ctx.GOARCH = "arm64"
	ctx.CgoEnabled = true
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
			ok, e := ctx.MatchFile(project, entry.Name())
			if e != nil {
				return e
			}
			if ok {
				names = append(names, entry.Name())
			}
		}
	}
	debugDir, err := os.MkdirTemp(stage, ".debug-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(debugDir)
	overlay, err := createDebugOverlay(project, debugDir, names, iosDebugTemplate(c.Token))
	if err != nil {
		return err
	}
	for original, replacement := range overlay {
		if err = copyBuildFile(replacement, filepath.Join(stage, filepath.Base(original))); err != nil {
			return err
		}
	}
	return nil
}

func readDAP(r *bufio.Reader) (map[string]any, error) {
	size := 0
	for {
		line, e := r.ReadString('\n')
		if e != nil {
			return nil, e
		}
		if len(line) > 8192 {
			return nil, errors.New("DAP header too large")
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(k, "Content-Length") {
			size, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	if size < 1 || size > 4<<20 {
		return nil, errors.New("invalid DAP message length")
	}
	b := make([]byte, size)
	if _, e := io.ReadFull(r, b); e != nil {
		return nil, e
	}
	var m map[string]any
	e := json.Unmarshal(b, &m)
	return m, e
}
func writeDAP(w io.Writer, m map[string]any) error {
	b, e := json.Marshal(m)
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(b), b)
	return e
}

func cmdIOSDAP(root, chain string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	previousContext := buildCommandContext
	buildCommandContext = ctx
	defer func() { buildCommandContext = previousContext }()
	var output sync.Mutex
	seq := 0
	send := func(m map[string]any) {
		output.Lock()
		defer output.Unlock()
		seq++
		m["seq"] = seq
		_ = writeDAP(os.Stdout, m)
	}
	reply := func(req map[string]any, ok bool, message string) {
		m := map[string]any{"type": "response", "command": req["command"], "request_seq": req["seq"], "success": ok, "body": map[string]any{}}
		if message != "" {
			m["message"] = message
		}
		send(m)
	}
	requests := make(chan map[string]any)
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		r := bufio.NewReader(os.Stdin)
		for {
			m, e := readDAP(r)
			if e != nil {
				return
			}
			select {
			case requests <- m:
			case <-ctx.Done():
				return
			}
		}
	}()
	type connection struct {
		conn net.Conn
		err  error
		stop func()
	}
	ready := make(chan connection, 1)
	messages := make(chan map[string]any)
	disconnected := make(chan struct{}, 1)
	var backend net.Conn
	var cleanup func()
	var started bool
	pending := []map[string]any{}
	acknowledged := map[float64]bool{}
	defer func() {
		cancel()
		if backend != nil {
			backend.Close()
		}
		if cleanup != nil {
			cleanup()
		}
	}()
	buildBackend := func() {
		var session nativeIOSSession
		raw, e := os.ReadFile(".agov-ios-session.json")
		if e == nil {
			e = json.Unmarshal(raw, &session)
		}
		if e != nil {
			ready <- connection{err: errors.New("connect the iPhone in this project first")}
			return
		}
		old := os.Getenv("AGOV_IOS_DEBUG")
		os.Setenv("AGOV_IOS_DEBUG", "1")
		e = buildNativeIOSForRun(root, chain)
		os.Setenv("AGOV_IOS_DEBUG", old)
		if e != nil {
			ready <- connection{err: e}
			return
		}
		if ctx.Err() != nil {
			return
		}
		base, stop, e := forwardIOS(session)
		if e != nil {
			ready <- connection{err: e}
			return
		}
		archive, e := nativeIOSArchive()
		if e != nil {
			stop()
			ready <- connection{err: e}
			return
		}
		sum := sha256.Sum256(archive)
		owned := hex.EncodeToString(sum[:])
		retire := func() {
			if raw, e := nativeIOSRequest(base, session, "GET", "/v1/status", nil); e == nil {
				var status struct{ Selected string }
				if json.Unmarshal(raw, &status) == nil && status.Selected == owned {
					_, _ = nativeIOSRequest(base, session, "POST", "/v1/stop", nil)
				}
			}
			stop()
		}
		if ctx.Err() != nil {
			stop()
			return
		}
		_, e = nativeIOSRequest(base, session, "PUT", "/v1/program", archive)
		if e == nil && ctx.Err() == nil {
			_, e = nativeIOSRequest(base, session, "POST", "/v1/start", nil)
		}
		if e != nil {
			retire()
			ready <- connection{err: e}
			return
		}
		address, stopDebug, e := forwardAcceptancePort(session, 8834)
		if e != nil {
			retire()
			ready <- connection{err: e}
			return
		}
		finish := func() { stopDebug(); retire() }
		var conn net.Conn
		for end := time.Now().Add(20 * time.Second); ctx.Err() == nil && time.Now().Before(end); time.Sleep(150 * time.Millisecond) {
			conn, e = net.DialTimeout("tcp", address, 500*time.Millisecond)
			if e == nil {
				c, err := ensureInspectorConfig(".")
				if err != nil {
					e = err
					conn.Close()
					break
				}
				_, e = io.WriteString(conn, c.Token+"\n")
				if e == nil {
					conn.SetReadDeadline(time.Now().Add(time.Second))
					ack := make([]byte, 9)
					_, e = io.ReadFull(conn, ack)
					conn.SetReadDeadline(time.Time{})
					if e == nil && string(ack) == "AGOV_DAP\n" {
						break
					}
					e = errors.New("debug server handshake failed")
				}
				conn.Close()
			}
		}
		if e != nil || ctx.Err() != nil {
			finish()
			ready <- connection{err: fmt.Errorf("debug transport unavailable: %v", e)}
			return
		}
		ready <- connection{conn: conn, stop: finish}
	}
	for {
		select {
		case <-closed:
			return nil
		case r := <-requests:
			command, _ := r["command"].(string)
			switch command {
			case "initialize":
				send(map[string]any{"type": "response", "command": command, "request_seq": r["seq"], "success": true, "body": map[string]any{"supportsConfigurationDoneRequest": true, "supportsTerminateRequest": true}})
			case "launch", "attach":
				if started {
					reply(r, false, "a debug session is already running")
					continue
				}
				started = true
				reply(r, true, "")
				send(map[string]any{"type": "event", "event": "initialized"})
				send(map[string]any{"type": "event", "event": "output", "body": map[string]any{"category": "console", "output": "Compiling iOS debug program…\n"}})
				go buildBackend()
			case "disconnect", "terminate":
				reply(r, true, "")
				return nil
			default:
				if backend == nil {
					if len(pending) >= 512 {
						reply(r, false, "Too many pending debug requests")
						continue
					}
					if command == "configurationDone" || command == "setExceptionBreakpoints" {
						reply(r, true, "")
						if n, ok := r["seq"].(float64); ok {
							acknowledged[n] = true
						}
					}
					if command == "setBreakpoints" {
						args, _ := r["arguments"].(map[string]any)
						points, _ := args["breakpoints"].([]any)
						rows := []map[string]any{}
						for _, point := range points {
							if p, ok := point.(map[string]any); ok {
								rows = append(rows, map[string]any{"verified": false, "line": p["line"], "message": "Waiting for compilation"})
							}
						}
						send(map[string]any{"type": "response", "command": command, "request_seq": r["seq"], "success": true, "body": map[string]any{"breakpoints": rows}})
						if n, ok := r["seq"].(float64); ok {
							acknowledged[n] = true
						}
					}
					pending = append(pending, r)
				} else if e := writeDAP(backend, r); e != nil {
					return e
				}
			}
		case result := <-ready:
			if result.err != nil {
				send(map[string]any{"type": "event", "event": "output", "body": map[string]any{"category": "stderr", "output": result.err.Error() + "\n"}})
				send(map[string]any{"type": "event", "event": "terminated"})
				return result.err
			}
			backend = result.conn
			cleanup = result.stop
			_ = writeDAP(backend, map[string]any{"seq": -1, "type": "request", "command": "initialize"})
			_ = writeDAP(backend, map[string]any{"seq": -2, "type": "request", "command": "launch"})
			for _, r := range pending {
				if e := writeDAP(backend, r); e != nil {
					return e
				}
			}
			pending = nil
			go func() {
				reader := bufio.NewReader(backend)
				for {
					m, e := readDAP(reader)
					if e != nil {
						disconnected <- struct{}{}
						return
					}
					if n, ok := m["request_seq"].(float64); ok && n < 0 {
						continue
					}
					if m["event"] == "initialized" {
						continue
					}
					select {
					case messages <- m:
					case <-ctx.Done():
						return
					}
				}
			}()
		case m := <-messages:
			if n, ok := m["request_seq"].(float64); ok && acknowledged[n] {
				delete(acknowledged, n)
				if m["command"] == "setBreakpoints" {
					body, _ := m["body"].(map[string]any)
					points, _ := body["breakpoints"].([]any)
					for _, point := range points {
						send(map[string]any{"type": "event", "event": "breakpoint", "body": map[string]any{"reason": "changed", "breakpoint": point}})
					}
				}
				continue
			}
			send(m)
			if m["event"] == "terminated" {
				return nil
			}
		case <-disconnected:
			send(map[string]any{"type": "event", "event": "terminated"})
			return nil
		}
	}
}
