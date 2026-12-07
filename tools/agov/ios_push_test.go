package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"strings"
	"testing"
)

func TestIOSPushUsesFramedGoSourceAndReceivesLogs(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	source := "package main\n// 杭州\nfunc main(){}"
	done := make(chan error, 1)
	go func() {
		defer server.Close()
		var header [4]byte
		_, err := io.ReadFull(server, header[:])
		if err != nil {
			done <- err
			return
		}
		data := make([]byte, binary.BigEndian.Uint32(header[:]))
		_, err = io.ReadFull(server, data)
		if err != nil {
			done <- err
			return
		}
		var request map[string]string
		if err = json.Unmarshal(data, &request); err != nil {
			done <- err
			return
		}
		if request["cmd"] != "run" || request["src"] != source {
			done <- io.ErrUnexpectedEOF
			return
		}
		for _, msg := range []string{`{"event":"log","msg":"hello"}`, `{"event":"done","code":0}`} {
			binary.BigEndian.PutUint32(header[:], uint32(len(msg)))
			if _, err = server.Write(append(header[:], []byte(msg)...)); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	var output bytes.Buffer
	if err := runIOSPush(client, source, &output); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "hello") {
		t.Fatal(output.String())
	}
}
