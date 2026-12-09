package imagework

import (
	"image/color"
	"math/rand"
	"sync/atomic"
	"testing"
)

func TestGrayMatchesStandardModel(t *testing.T) {
	r := rand.New(rand.NewSource(20409))
	var p [4]byte
	for i := 0; i < 100000; i++ {
		r.Read(p[:])
		if i < 256 {
			p[3] = byte(i)
		}
		want := color.GrayModel.Convert(color.NRGBA{p[0], p[1], p[2], p[3]}).(color.Gray).Y
		if got := Gray8(p[:]); got != want {
			t.Fatalf("%v: %d != %d", p, got, want)
		}
	}
}
func TestRowsCoverExactlyOnce(t *testing.T) {
	for _, height := range []int{0, 1, 31, 63, 64, 97, 1792} {
		rows := make([]atomic.Int32, height)
		var calls atomic.Int32
		Rows(17, 17+height, 720, func(a, b int) {
			calls.Add(1)
			if a < 17 || b > 17+height || a >= b {
				t.Error("bad chunk")
			}
			for y := a; y < b; y++ {
				rows[y-17].Add(1)
			}
		})
		if calls.Load() > 4 {
			t.Fatal("unbounded tasks")
		}
		for i := range rows {
			if rows[i].Load() != 1 {
				t.Fatalf("row %d visited %d times", i, rows[i].Load())
			}
		}
	}
	if n := testing.AllocsPerRun(100, func() { Rows(0, 8, 8, func(int, int) {}) }); n != 0 {
		t.Fatalf("small image allocated %v", n)
	}
}
