package ime

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

type testKeyboardFrame struct {
	id   uint64
	kind byte
	body string
}

func testKeyboardPipe(t *testing.T) (*keyboardConn, net.Conn) {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() { _ = server.Close(); _ = client.Close() })
	if err := server.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return openKeyboardConn(client), server
}

func readTestKeyboardFrame(t *testing.T, from io.Reader) testKeyboardFrame {
	t.Helper()
	var header [17]byte
	if _, err := io.ReadFull(from, header[:]); err != nil {
		t.Fatal(err)
	}
	size := binary.LittleEndian.Uint64(header[:8])
	if size > 4*1024*1024 {
		t.Fatalf("wrong wire length: %d", size)
	}
	body := make([]byte, int(size))
	if _, err := io.ReadFull(from, body); err != nil {
		t.Fatal(err)
	}
	return testKeyboardFrame{binary.LittleEndian.Uint64(header[8:16]), header[16], string(body)}
}

func writeTestKeyboardFrame(t *testing.T, to io.Writer, frame testKeyboardFrame) {
	t.Helper()
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint64(len(frame.body)))
	_ = binary.Write(&buf, binary.LittleEndian, frame.id)
	buf.WriteByte(frame.kind)
	buf.WriteString(frame.body)
	data := buf.Bytes()
	if _, err := to.Write(data[:5]); err != nil {
		t.Fatal(err)
	}
	if _, err := to.Write(data[5:]); err != nil {
		t.Fatal(err)
	}
}

func TestKeyboardTextClipboardAndActionFrames(t *testing.T) {
	client, server := testKeyboardPipe(t)
	for _, expected := range []testKeyboardFrame{
		{0, 1, "你好🙂\n"},
		{0, 2, "剪贴板 '"},
		{0, 4, "6"},
		{0, 1, ""},
	} {
		sent := make(chan error, 1)
		go func() { sent <- client.send(expected.id, expected.kind, expected.body) }()
		if got := readTestKeyboardFrame(t, server); got != expected {
			t.Fatalf("got %+v, want %+v", got, expected)
		}
		if err := <-sent; err != nil {
			t.Fatal(err)
		}
	}
	if err := client.send(0, 1, string(make([]byte, keyboardMaxBody+1))); !errors.Is(err, errKeyboardFrameTooLarge) {
		t.Fatalf("oversized write: %v", err)
	}
}

type testClipboardResult struct {
	text string
	err  error
}

func readClipboardAsync(c *keyboardConn) <-chan testClipboardResult {
	ch := make(chan testClipboardResult, 1)
	go func() { text, err := c.getClipboard(); ch <- testClipboardResult{text, err} }()
	return ch
}

func TestKeyboardClipboardRepliesByID(t *testing.T) {
	client, server := testKeyboardPipe(t)
	first := readClipboardAsync(client)
	firstReq := readTestKeyboardFrame(t, server)
	second := readClipboardAsync(client)
	secondReq := readTestKeyboardFrame(t, server)
	if firstReq.kind != 3 || secondReq.kind != 3 || firstReq.id == 0 || secondReq.id == firstReq.id ||
		firstReq.body != "" || secondReq.body != "" {
		t.Fatalf("bad clipboard request: %+v %+v", firstReq, secondReq)
	}
	writeTestKeyboardFrame(t, server, testKeyboardFrame{0, 5, `{"editorActive":true}`})
	writeTestKeyboardFrame(t, server, testKeyboardFrame{secondReq.id, 3, "第二条🙂"})
	writeTestKeyboardFrame(t, server, testKeyboardFrame{firstReq.id, 3, ""})
	_ = server.Close()
	if got := <-first; got != (testClipboardResult{"", nil}) {
		t.Fatalf("first: %+v", got)
	}
	if got := <-second; got != (testClipboardResult{"第二条🙂", nil}) {
		t.Fatalf("second: %+v", got)
	}
}

func TestKeyboardDisconnectUnblocksClipboard(t *testing.T) {
	client, server := testKeyboardPipe(t)
	done := readClipboardAsync(client)
	_ = readTestKeyboardFrame(t, server)
	_ = server.Close()
	select {
	case result := <-done:
		if !errors.Is(result.err, net.ErrClosed) {
			t.Fatalf("got %+v", result)
		}
	case <-time.After(time.Second):
		t.Fatal("clipboard still waiting after disconnect")
	}
}

func TestKeyboardOversizedIncomingFrameClosesConnection(t *testing.T) {
	client, server := testKeyboardPipe(t)
	var header [17]byte
	binary.LittleEndian.PutUint64(header[:8], 4*1024*1024+1)
	header[16] = 3
	if _, err := server.Write(header[:]); err != nil {
		t.Fatal(err)
	}
	select {
	case <-client.done:
	case <-time.After(time.Second):
		t.Fatal("oversized frame was not rejected")
	}
}
