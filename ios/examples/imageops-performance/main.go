//go:build ios && cgo

package main

/*
#include <sys/resource.h>
static double ops_cpu(void) {struct rusage r;if(getrusage(RUSAGE_SELF,&r))return -1;return r.ru_utime.tv_sec+r.ru_utime.tv_usec/1e6+r.ru_stime.tv_sec+r.ru_stime.tv_usec/1e6;}
*/
import "C"

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"math/rand"
	"runtime"
	"sync"
	"time"

	"gomaton.dev/sdk/images"
)

type result struct {
	Name                        string
	Round, Width, Height, Calls int
	WallSeconds, CPUSeconds     float64
	AllocatedBytes, GCCount     uint64
}

func emit(name string, round, w, h, n int, op func()) {
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	r := result{Name: name, Round: round, Width: w, Height: h, Calls: n}
	start := time.Now()
	cpu := float64(C.ops_cpu())
	for i := 0; i < n; i++ {
		op()
	}
	r.WallSeconds = time.Since(start).Seconds()
	r.CPUSeconds = float64(C.ops_cpu()) - cpu
	runtime.ReadMemStats(&b)
	r.AllocatedBytes = b.TotalAlloc - a.TotalAlloc
	r.GCCount = uint64(b.NumGC - a.NumGC)
	data, _ := json.Marshal(r)
	fmt.Println("[IMAGEOPS-PERF]", string(data))
}
func digest(im image.Image) [32]byte {
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		panic(err)
	}
	return sha256.Sum256(b.Bytes())
}
func scalarGray(im *image.NRGBA) *image.Gray {
	b := im.Bounds()
	out := image.NewGray(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.Set(x, y, color.GrayModel.Convert(im.At(x, y)))
		}
	}
	return out
}
func scalarAdaptive(im *image.NRGBA, gaussian bool) *image.Gray {
	g := scalarGray(im)
	b := im.Bounds()
	out := image.NewGray(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			var sum, weight float64
			for j := -2; j <= 2; j++ {
				for i := -2; i <= 2; i++ {
					xx, yy := x+i, y+j
					if xx >= b.Min.X && xx < b.Max.X && yy >= b.Min.Y && yy < b.Max.Y {
						v := float64(g.GrayAt(xx, yy).Y)
						if gaussian {
							w := math.Exp(-float64(i*i+j*j) / (2 * 25.0))
							sum += v * w
							weight += w
						} else {
							sum += v
							weight++
						}
					}
				}
			}
			mean := sum / 25
			if gaussian {
				mean = sum / weight
			}
			v := uint8(0)
			if float64(g.GrayAt(x, y).Y) > mean-7 {
				v = 223
			}
			out.SetGray(x, y, color.Gray{Y: v})
		}
	}
	return out
}
func checkCase(name string, round int, im *image.NRGBA, rgba *image.RGBA, n int) {
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	var expected image.Image
	var call func() image.Image
	switch name {
	case "to-nrgba":
		o := image.NewNRGBA(rgba.Bounds())
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r, g, b, a := rgba.At(x, y).RGBA()
				o.SetNRGBA(x, y, color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)})
			}
		}
		expected = o
		call = func() image.Image { return images.ToNrgba(rgba) }
	case "clip":
		o := image.NewNRGBA(image.Rect(0, 0, w-24, h-26))
		draw.Draw(o, o.Bounds(), im, image.Pt(13, 17), draw.Src)
		expected = o
		call = func() image.Image { return images.Clip(im, 13, 17, w-11, h-9) }
	case "gray":
		expected = scalarGray(im)
		call = func() image.Image { return images.Grayscale(im) }
	case "binary", "threshold":
		o := scalarGray(im)
		for i, v := range o.Pix {
			if v > 117 {
				if name == "binary" {
					o.Pix[i] = 255
				} else {
					o.Pix[i] = 241
				}
			} else {
				o.Pix[i] = 0
			}
		}
		expected = o
		if name == "binary" {
			call = func() image.Image { return images.ApplyBinarization(im, 117) }
		} else {
			call = func() image.Image { return images.ApplyThreshold(im, 117, 241, "BINARY") }
		}
	case "adaptive-mean", "adaptive-gaussian":
		gaussian := name == "adaptive-gaussian"
		expected = scalarAdaptive(im, gaussian)
		method := "MEAN_C"
		if gaussian {
			method = "GAUSSIAN_C"
		}
		call = func() image.Image { return images.ApplyAdaptiveThreshold(im, 223, method, "BINARY", 5, 7) }
	}
	want := digest(expected)
	expected = nil
	var last image.Image
	emit(name, round, w, h, n, func() { last = call() })
	if digest(last) != want {
		panic(fmt.Sprintf("%s output differs from scalar reference", name))
	}
	fmt.Printf("[IMAGEOPS-CHECK] %s %dx%d scalar pixels PASS\n", name, w, h)
}
func main() {
	fmt.Printf("[IMAGEOPS-BEGIN] NumCPU=%d GOMAXPROCS=%d; deterministic generated pixels; no screen or input\n", runtime.NumCPU(), runtime.GOMAXPROCS(0))
	for round := 1; round <= 3; round++ {
		for _, size := range [][2]int{{320, 240}, {720, 1280}} {
			w, h := size[0], size[1]
			im := image.NewNRGBA(image.Rect(0, 0, w, h))
			r := rand.New(rand.NewSource(20409))
			r.Read(im.Pix)
			rgba := image.NewRGBA(im.Bounds())
			draw.Draw(rgba, rgba.Bounds(), im, image.Point{}, draw.Src)
			for _, name := range []string{"to-nrgba", "clip", "gray", "threshold", "binary", "adaptive-mean", "adaptive-gaussian"} {
				n := 6
				if w > 320 {
					n = 2
				}
				if name == "adaptive-mean" || name == "adaptive-gaussian" {
					n = 1
				}
				checkCase(name, round, im, rgba, n)
			}
		}
	}
	im := image.NewNRGBA(image.Rect(0, 0, 640, 480))
	rand.New(rand.NewSource(20409)).Read(im.Pix)
	for i := 3; i < len(im.Pix); i += 4 {
		im.Pix[i] = 255
	}
	tpl := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	draw.Draw(tpl, tpl.Bounds(), im, image.Pt(110, 80), draw.Src)
	var encoded bytes.Buffer
	png.Encode(&encoded, tpl)
	data := encoded.Bytes()
	for round := 1; round <= 3; round++ {
		emit("concurrent-match-4x5", round, 640, 480, 1, func() {
			var wg sync.WaitGroup
			for k := 0; k < 4; k++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for n := 0; n < 5; n++ {
						if x, y := images.FindImageFromImage(im, &data, false, false, .999); x != 110 || y != 80 {
							panic("concurrent match coordinate mismatch")
						}
					}
				}()
			}
			wg.Wait()
		})
	}
	fmt.Println("[IMAGEOPS-DONE]")
}
