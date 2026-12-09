package templatecache

import (
	"image"
	"sync"
	"testing"
)

func TestContentMutationAndBounds(t *testing.T) {
	c := New(8, 2)
	calls := 0
	decode := func(data []byte) *image.NRGBA {
		calls++
		im := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		im.Pix[0] = data[0]
		return im
	}
	data := []byte{1}
	first := c.Get(data, decode)
	if c.Get(data, decode) != first || calls != 1 {
		t.Fatal("missed reuse")
	}
	data[0] = 2
	if c.Get(data, decode).Pix[0] != 2 || first.Pix[0] != 1 {
		t.Fatal("mutable input aliased decoded cache")
	}
	c.Get([]byte{3}, decode)
	_, _, used, count := c.Stats()
	if used > 8 || count > 2 {
		t.Fatal("cache exceeded budget")
	}
	c.Clear()
	_, _, used, count = c.Stats()
	if used != 0 || count != 0 {
		t.Fatal("clear failed")
	}
}
func TestConcurrentReaders(t *testing.T) {
	c := New(1024, 4)
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			im := c.Get([]byte{1}, func([]byte) *image.NRGBA { return image.NewNRGBA(image.Rect(0, 0, 2, 2)) })
			if im.Bounds().Dx() != 2 {
				t.Error("invalid image")
			}
		}()
	}
	wg.Wait()
	_, _, used, count := c.Stats()
	if used != 16 || count != 1 {
		t.Fatal("duplicate retained storage")
	}
}
func TestClearDoesNotRepublishInflightDecode(t *testing.T) {
	c := New(1024, 4)
	im := c.Get([]byte{1}, func([]byte) *image.NRGBA { c.Clear(); return image.NewNRGBA(image.Rect(0, 0, 2, 2)) })
	if im == nil {
		t.Fatal("inflight result lost")
	}
	_, _, used, count := c.Stats()
	if used != 0 || count != 0 {
		t.Fatal("cleared cache repopulated by old decode")
	}
}
