package vdisplayhost

import (
	"image"
	"testing"
)

func TestSmallRegionContract(t *testing.T) {
	for _, tc := range []struct {
		x1, y1, x2, y2, status int
		want                   image.Rectangle
	}{
		{2, 3, 12, 13, 0, image.Rect(2, 3, 12, 13)},
		{-1, 0, 8, 8, -2, image.Rectangle{}},
		{0, 0, 0, 0, -1, image.Rectangle{}},
		{95, 95, 200, 200, 0, image.Rect(95, 95, 100, 100)},
		{90, 0, 0, 10, 0, image.Rect(90, 0, 100, 10)},
		{12, 0, 8, 8, -2, image.Rectangle{}},
	} {
		r, status := smallRegion(100, 100, tc.x1, tc.y1, tc.x2, tc.y2)
		if status != tc.status || status == 0 && r != tc.want {
			t.Fatalf("%+v got %v status %d", tc, r, status)
		}
	}
}
