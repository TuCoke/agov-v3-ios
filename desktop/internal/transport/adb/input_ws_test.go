package adb

import (
	"encoding/binary"
	"testing"
)

func TestEncodeBinaryTouchPacket(t *testing.T) {
	pkt := EncodeBinaryTouchPacket(TouchActionMove, 2, 1, 0.5, 1.2, 66, 123456)
	if len(pkt) != TouchPacketSize {
		t.Fatalf("expected %d bytes, got %d", TouchPacketSize, len(pkt))
	}
	if pkt[0] != TouchActionMove || pkt[1] != 2 {
		t.Fatalf("unexpected action/finger: %d/%d", pkt[0], pkt[1])
	}
	if got := binary.BigEndian.Uint16(pkt[2:4]); got != 1 {
		t.Fatalf("expected displayId=1, got %d", got)
	}
	if got := binary.BigEndian.Uint16(pkt[4:6]); got < 32767 || got > 32768 {
		t.Fatalf("expected xNorm ~32768, got %d", got)
	}
	if got := binary.BigEndian.Uint16(pkt[6:8]); got != 65535 {
		t.Fatalf("expected yNorm clamped to 65535, got %d", got)
	}
	if got := binary.BigEndian.Uint32(pkt[8:12]); got != 66 {
		t.Fatalf("expected param1=66, got %d", got)
	}
	if got := binary.BigEndian.Uint32(pkt[12:16]); got != 123456 {
		t.Fatalf("expected ts=123456, got %d", got)
	}
}
