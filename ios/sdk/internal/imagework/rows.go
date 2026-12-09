// Package imagework bounds pixel work without changing image ownership.
package imagework

import (
	"runtime"
	"sync"
)

// Rows partitions independent output rows into at most four tasks. Small
// images stay on the caller; all tasks finish before their storage is returned.
func Rows(first, last, width int, work func(int, int)) {
	height := last - first
	if height <= 0 {
		return
	}
	workers := min(4, runtime.GOMAXPROCS(0), (height+31)/32)
	if workers < 2 || width <= 0 || uint64(width)*uint64(height) < 65536 {
		work(first, last)
		return
	}
	step := (height + workers - 1) / workers
	var wg sync.WaitGroup
	for i := 1; i < workers; i++ {
		start := first + i*step
		if start >= last {
			break
		}
		end := min(last, start+step)
		wg.Add(1)
		go func() { defer wg.Done(); work(start, end) }()
	}
	work(first, min(last, first+step))
	wg.Wait()
}

// Gray8 exactly matches color.GrayModel.Convert(color.NRGBA{...}), including
// its alpha premultiplication and integer rounding, without boxing each pixel.
func Gray8(p []byte) uint8 {
	a := uint32(p[3])
	r := uint32(p[0]) * 257 * a / 255
	g := uint32(p[1]) * 257 * a / 255
	b := uint32(p[2]) * 257 * a / 255
	return uint8((19595*r + 38470*g + 7471*b + 1<<15) >> 24)
}
