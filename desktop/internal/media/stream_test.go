package media

import (
	"bytes"
	"testing"
)

func TestParseAnnexB(t *testing.T) {
	sps := []byte{0x00, 0x00, 0x00, 0x01, 0x67, 0x42, 0xE0, 0x1F, 0x99}
	pps := []byte{0x00, 0x00, 0x00, 0x01, 0x68, 0xCE, 0x3C, 0x80}
	idr := []byte{0x00, 0x00, 0x00, 0x01, 0x65, 0x88, 0x84, 0x00, 0x11, 0x22}
	pfr := []byte{0x00, 0x00, 0x01, 0x41, 0x9A, 0x11, 0x22, 0x33}

	var stream []byte
	stream = append(stream, sps...)
	stream = append(stream, pps...)
	stream = append(stream, idr...)
	stream = append(stream, pfr...)

	var got [][]byte
	if err := ParseAnnexB(bytes.NewReader(stream), func(nal []byte) {
		got = append(got, nal)
	}); err != nil {
		t.Fatalf("ParseAnnexB error: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("expected 4 NALs, got %d", len(got))
	}
	if got[0][4]&0x1F != 7 || got[1][4]&0x1F != 8 || got[2][4]&0x1F != 5 || got[3][3]&0x1F != 1 {
		t.Fatalf("unexpected NAL types: %x %x %x %x", got[0], got[1], got[2], got[3])
	}
}
