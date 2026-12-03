package core

import (
	"testing"
	"unsafe"
)

func TestWriteBitmapOwnsPixelsAndRejectsInvalidFrames(t *testing.T) {
	const id = 9301
	defer func() { bitmaps.Lock(); delete(Capimg, id); bitmaps.Unlock() }()
	data := []byte{19, 23, 29, 255}
	WriteBitmap(id, 1, 1, unsafe.Pointer(&data[0]), len(data))
	data[0] = 0
	got := GetCapimg(id)
	if got == nil || got.Pix[0] != 19 {
		t.Fatal("borrowed native pixels were not copied")
	}
	WriteBitmap(id, 2, 1, unsafe.Pointer(&data[0]), len(data))
	if GetCapimg(id) != got {
		t.Fatal("short frame replaced a valid bitmap")
	}
}
func TestEncoderParamChangeCancelsActiveSession(t *testing.T) {
	encoders.Lock()
	size, bit, fps := encoders.size, encoders.bitrate, encoders.fps
	canceled := false
	encoders.live[9302] = &encoding{cancel: func() { canceled = true }}
	encoders.Unlock()
	defer SetEncoderParams(size, bit, fps)
	SetEncoderParams(size, bit, fps)
	if canceled {
		t.Fatal("identical parameters interrupted the stream")
	}
	SetEncoderParams(size, bit+1, fps)
	if !canceled {
		t.Fatal("changed parameters kept the old encoder running")
	}
}
