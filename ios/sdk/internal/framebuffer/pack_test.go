package framebuffer

import (
	"bytes"
	"math"
	"testing"
)

func TestPack(t *testing.T) {
	for _, d := range [][3]int{{2, 3, 12}, {3, 2, 12}, {1, 1, 16}} {
		w, h, s := d[0], d[1], d[2]
		want := make([]byte, w*h*4)
		src := make([]byte, (h-1)*s+w*4)
		for i := range want {
			want[i] = byte(i + 1)
			src[i/(w*4)*s+i%(w*4)] = want[i]
		}
		got := Pack(src, w, h, s)
		clear(src)
		if !bytes.Equal(got, want) {
			t.Fatalf("%v: got %v, want %v", d, got, want)
		}
		if Pack(src[:len(src)-1], w, h, s) != nil {
			t.Fatal("accepted short frame")
		}
	}
}
func TestInvalidSize(t *testing.T) {
	for _, d := range [][3]int{{0, 1, 4}, {1, 0, 4}, {2, 1, 4}, {1, 1, -1}, {math.MaxInt, 1, 4}, {1, math.MaxInt, 8}} {
		if SourceSize(d[0], d[1], d[2]) != 0 {
			t.Fatal(d)
		}
	}
}
