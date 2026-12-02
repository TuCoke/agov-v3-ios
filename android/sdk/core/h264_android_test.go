//go:build android

package core

import (
	"bytes"
	"testing"
)

func TestH264CallbackReplacementAndRemoval(t *testing.T) {
	defer H264StreamSetCallback(nil)
	packets := 0
	H264StreamSetCallback(func(id int, b []byte) {
		if id != 8 || !bytes.Equal(b, []byte{1, 3, 4}) {
			t.Fatal(id, b)
		}
		packets++
		H264StreamSetCallback(nil)
	})
	deliverH264(8, []byte{1, 3, 4})
	deliverH264(9, nil)
	H264StreamSetCallback(func(id int, b []byte) {
		packets++
		if id != 9 {
			t.Fatal(id)
		}
	})
	deliverH264(9, nil)
	if packets != 2 {
		t.Fatal(packets)
	}
}
