package main

import (
	"bytes"
	"fmt"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/templatecache"
	"image"
	"image/draw"
	"image/png"
	"math/rand"
)

func templateMutationCheck() {
	im := image.NewNRGBA(image.Rect(0, 0, 256, 192))
	rand.New(rand.NewSource(209)).Read(im.Pix)
	for i := 3; i < len(im.Pix); i += 4 {
		im.Pix[i] = 255
	}
	encode := func(x, y int) []byte {
		t := image.NewNRGBA(image.Rect(0, 0, 16, 16))
		draw.Draw(t, t.Bounds(), im, image.Pt(x, y), draw.Src)
		var b bytes.Buffer
		if err := png.Encode(&b, t); err != nil {
			panic(err)
		}
		return b.Bytes()
	}
	a, b := encode(20, 30), encode(180, 120)
	storage := make([]byte, max(len(a), len(b)))
	copy(storage, a)
	data := storage[:len(a)]
	templatecache.Default.Clear()
	hits, _, _, _ := templatecache.Default.Stats()
	for i := 0; i < 10; i++ {
		x, y := images.FindImageFromImage(im, &data, false, false, .999)
		if x != 20 || y != 30 {
			panic("template cached match coordinate")
		}
	}
	copy(storage, b)
	data = storage[:len(b)]
	x, y := images.FindImageFromImage(im, &data, false, false, .999)
	if x != 180 || y != 120 {
		panic("same-address template mutation returned stale content")
	}
	after, _, used, count := templatecache.Default.Stats()
	if after-hits < 9 || used > 16<<20 || count > 128 {
		panic("template cache budget/reuse")
	}
	fmt.Printf("[TEMPLATE-CACHE-PASS] hits=%d retainedBytes=%d entries=%d; same backing slice mutated, new coordinates verified\n", after-hits, used, count)
	templatecache.Default.Clear()
}
