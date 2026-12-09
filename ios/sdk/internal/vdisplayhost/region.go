package vdisplayhost

import "image"

func smallRegion(w, h, x1, y1, x2, y2 int) (image.Rectangle, int) {
	if w <= 0 || h <= 0 {
		return image.Rectangle{}, -2
	}
	if x2 == 0 || x2 > w {
		x2 = w
	}
	if y2 == 0 || y2 > h {
		y2 = h
	}
	if x1 < 0 || y1 < 0 || x1 >= x2 || y1 >= y2 {
		return image.Rectangle{}, -2
	}
	region := image.Rect(x1, y1, x2, y2)
	if region.Dx()*region.Dy() > w*h/4 {
		return image.Rectangle{}, -1
	}
	return region, 0
}
