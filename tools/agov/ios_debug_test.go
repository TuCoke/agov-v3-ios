package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestIOSDebugRuntimeBreakpointsAndLocals(t *testing.T) {
	project := t.TempDir()
	stage := t.TempDir()
	original := filepath.Join(project, "main.go")
	if e := os.WriteFile(original, []byte("package main\nfunc main() {\n n := 7\n n++\n println(n)\n}\n"), 0600); e != nil {
		t.Fatal(e)
	}
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	key := strings.Repeat("a", 64)
	template := strings.ReplaceAll(string(iosDebugTemplate(key)), "Port:8834", fmt.Sprintf("Port:%d", port))
	overlay, e := createDebugOverlay(project, stage, []string{"main.go"}, []byte(template))
	if e != nil {
		t.Fatal(e)
	}
	exe := filepath.Join(stage, "program")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	files := []string{}
	for _, f := range overlay {
		files = append(files, f)
	}
	args := append([]string{"build", "-o", exe}, files...)
	cmd := exec.Command(resolveEnv().goBin, args...)
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("compile: %v\n%s", e, b)
	}
	program := exec.Command(exe)
	program.Stdout = io.Discard
	program.Stderr = io.Discard
	if e = program.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = program.Process.Kill(); _ = program.Wait() }()
	var conn net.Conn
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		conn, e = net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond)
		if e == nil {
			break
		}
	}
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(8 * time.Second))
	io.WriteString(conn, key+"\n")
	ack := make([]byte, 9)
	if _, e = io.ReadFull(conn, ack); e != nil || string(ack) != "AGOV_DAP\n" {
		t.Fatalf("handshake %q %v", ack, e)
	}
	reader := bufio.NewReader(conn)
	seq := 0
	send := func(command string, args map[string]any) {
		t.Helper()
		seq++
		if e := writeDAP(conn, map[string]any{"seq": seq, "type": "request", "command": command, "arguments": args}); e != nil {
			t.Fatal(e)
		}
	}
	receive := func(event string) map[string]any {
		t.Helper()
		for {
			m, e := readDAP(reader)
			if e != nil {
				t.Fatal(e)
			}
			if m["event"] == event || m["command"] == event {
				return m
			}
		}
	}
	send("initialize", nil)
	receive("initialize")
	send("launch", nil)
	receive("launch")
	receive("initialized")
	send("setBreakpoints", map[string]any{"source": map[string]any{"path": original}, "breakpoints": []map[string]any{{"line": 4}}})
	m := receive("setBreakpoints")
	points := m["body"].(map[string]any)["breakpoints"].([]any)
	if !points[0].(map[string]any)["verified"].(bool) {
		t.Fatal("breakpoint not verified")
	}
	send("configurationDone", nil)
	receive("configurationDone")
	receive("stopped")
	send("variables", nil)
	m = receive("variables")
	values := m["body"].(map[string]any)["variables"].([]any)
	if len(values) != 1 || values[0].(map[string]any)["name"] != "n" || values[0].(map[string]any)["value"] != "7" {
		t.Fatalf("locals %v", values)
	}
	send("next", nil)
	receive("next")
	receive("stopped")
	send("variables", nil)
	m = receive("variables")
	values = m["body"].(map[string]any)["variables"].([]any)
	if values[0].(map[string]any)["value"] != "8" {
		t.Fatalf("step locals %v", values)
	}
	send("continue", nil)
	receive("continue")
	receive("terminated")
}
