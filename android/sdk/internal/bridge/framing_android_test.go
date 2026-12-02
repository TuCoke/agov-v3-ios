//go:build android

package bridge

import (
	"bytes"
	"encoding/binary"
	"testing"
	"testing/iotest"
)

func TestFramingAcrossShortReads(t *testing.T) {
	const id = 0x10203040
	req := requestFrame(id, "测试")
	if binary.BigEndian.Uint32(req[:4]) != uint32(len(req)-4) || binary.BigEndian.Uint32(req[4:8]) != id || string(req[8:]) != "测试" {
		t.Fatal(req)
	}
	r := iotest.OneByteReader(bytes.NewReader(append(requestFrame(id, "ok first"), requestFrame(id+1, "ok next")...)))
	for i, want := range []string{"ok first", "ok next"} {
		b, e := readReply(r, id+uint32(i))
		if e != nil || string(b) != want {
			t.Fatal(string(b), e)
		}
	}
	for _, bad := range [][]byte{requestFrame(id+1, "ok"), {0, 0, 0, 2, 0, 0}, {0, 0, 0, 9, 1}, {0xff, 0xff, 0xff, 0xff}} {
		if _, e := readReply(bytes.NewReader(bad), id); e == nil {
			t.Fatal("invalid reply accepted", bad)
		}
	}
}
func TestDisplayHandleReplacement(t *testing.T) {
	old := RegisterDisplay(77, 4, 1)
	current := RegisterDisplay(77, 5, 2)
	defer current()
	old()
	d := LookupDisplay(77)
	if d == nil || d.handle != 5 || d.generation != 2 {
		t.Fatal(d)
	}
	current()
	if LookupDisplay(77) != nil {
		t.Fatal("leaked handle")
	}
}
