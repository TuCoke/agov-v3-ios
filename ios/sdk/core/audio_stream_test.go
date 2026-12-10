package core

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestAudioStreamCallbackAndCopySemantics(t *testing.T) {
	defer AudioStreamSetCallback(nil)

	type packet struct {
		data     []byte
		pts      int64
		isConfig bool
	}
	var got []packet
	AudioStreamSetCallback(func(data []byte, pts int64, isConfig bool) {
		got = append(got, packet{data: data, pts: pts, isConfig: isConfig})
	})

	// Nil and zero-length inputs must be ignored safely.
	WriteAudioStream(nil, 4, 0, true)
	raw := []byte{0x11, 0x90}
	WriteAudioStream(unsafe.Pointer(&raw[0]), 0, 0, true)
	if len(got) != 0 {
		t.Fatalf("expected 0 packets for nil/empty input, got %d", len(got))
	}

	// Config packet must be copied so mutating the source buffer does not affect callback data.
	WriteAudioStream(unsafe.Pointer(&raw[0]), len(raw), 0, true)
	raw[0] = 0xFF

	frame := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	WriteAudioStream(unsafe.Pointer(&frame[0]), len(frame), 123456, false)

	if len(got) != 2 {
		t.Fatalf("expected 2 packets, got %d", len(got))
	}
	if !got[0].isConfig || got[0].pts != 0 || !bytes.Equal(got[0].data, []byte{0x11, 0x90}) {
		t.Fatalf("unexpected config packet: %+v", got[0])
	}
	if got[1].isConfig || got[1].pts != 123456 || !bytes.Equal(got[1].data, []byte{0xDE, 0xAD, 0xBE, 0xEF}) {
		t.Fatalf("unexpected audio frame packet: %+v", got[1])
	}

	// Clearing callback stops further deliveries.
	AudioStreamSetCallback(nil)
	WriteAudioStream(unsafe.Pointer(&frame[0]), len(frame), 200000, false)
	if len(got) != 2 {
		t.Fatalf("expected no packets after clearing callback, got %d", len(got))
	}
}
