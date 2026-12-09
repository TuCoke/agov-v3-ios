//go:build android || ios

package images

/*
#cgo CFLAGS: -O3 -fvisibility=hidden
#include "ios_match.h"
*/
import "C"
import (
	"gomaton.dev/sdk/internal/matchwork"
	"gomaton.dev/sdk/internal/templatecache"
	"image"
	"math"
	"sort"
	"unsafe"
)

// One result workspace, at most 4 MiB retained; larger searches are not cached.
var scoreWorkspace = matchwork.NewScorePool(1 << 20)

func firstMatch(p []Point) (int, int) {
	if len(p) == 0 {
		return -1, -1
	}
	return p[0].X, p[0].Y
}

func matchLayout(im *image.NRGBA) bool {
	if im == nil {
		return false
	}
	w, h := im.Rect.Dx(), im.Rect.Dy()
	return w > 0 && h > 0 && w <= math.MaxInt32/4 && h <= math.MaxInt32 && im.Stride >= 4*w && im.Stride <= math.MaxInt32 && len(im.Pix) >= 4*w && h-1 <= (len(im.Pix)-4*w)/im.Stride
}

func matchImage(img *image.NRGBA, ox, oy int, b *[]byte, gray, key bool, sim float32, all bool) []Point {
	if !matchLayout(img) || b == nil || len(*b) == 0 || math.IsNaN(float64(sim)) {
		return nil
	}
	release := matchwork.Enter()
	defer release()
	return matchDecodedImageCore(img, ox, oy, templatecache.Default.Get(*b, ReadFromBytes), gray, key, sim, all)
}

func matchDecodedImage(img *image.NRGBA, ox, oy int, t *image.NRGBA, gray, key bool, sim float32, all bool) []Point {
	release := matchwork.Enter()
	defer release()
	return matchDecodedImageCore(img, ox, oy, t, gray, key, sim, all)
}
func matchDecodedImageCore(img *image.NRGBA, ox, oy int, t *image.NRGBA, gray, key bool, sim float32, all bool) []Point {
	if !matchLayout(img) || math.IsNaN(float64(sim)) || !matchLayout(t) {
		return nil
	}
	w, h, tw, th := img.Rect.Dx(), img.Rect.Dy(), t.Rect.Dx(), t.Rect.Dy()
	nx, ny := w-tw+1, h-th+1
	if nx <= 0 || ny <= 0 || int64(nx)*int64(ny) > math.MaxInt32/4 || int64(tw)*int64(th) > math.MaxInt32/4 {
		return nil
	}
	var g, k C.int
	if gray {
		g = 1
	}
	if key {
		k = 1
	}
	scores := scoreWorkspace.Get(nx * ny)
	defer scoreWorkspace.Put(scores)
	threshold := float32(.5) + sim*.5
	if C.ag_match_scores((*C.uint8_t)(unsafe.Pointer(&img.Pix[0])), C.int(w), C.int(h), C.int(img.Stride), (*C.uint8_t)(unsafe.Pointer(&t.Pix[0])), C.int(tw), C.int(th), C.int(t.Stride), g, k, (*C.float)(unsafe.Pointer(&scores[0]))) == 0 {
		return nil
	}
	if !all {
		best := -1
		for i, v := range scores {
			if v >= threshold && (best < 0 || v > scores[best]) {
				best = i
			}
		}
		if best < 0 {
			return nil
		}
		return []Point{{X: ox + best%nx, Y: oy + best/nx}}
	}
	var indices []int
	for i, v := range scores {
		if v >= threshold {
			indices = append(indices, i)
		}
	}
	sort.Slice(indices, func(i, j int) bool {
		a, b := indices[i], indices[j]
		if scores[a] == scores[b] {
			return a < b
		}
		return scores[a] > scores[b]
	})
	var out []Point
	for _, i := range indices {
		if math.IsInf(float64(scores[i]), -1) {
			continue
		}
		x, y := i%nx, i/nx
		out = append(out, Point{X: ox + x, Y: oy + y})
		l, r := max(0, x-tw+1), min(nx, x+tw)
		for row := max(0, y-th+1); row < min(ny, y+th); row++ {
			s := scores[row*nx+l : row*nx+r]
			for j := range s {
				s[j] = float32(math.Inf(-1))
			}
		}
	}
	return out
}
