package images

// CropGray 从灰度屏(w×h,行主序)裁出像素区域 [x1,y1,x2,y2) 的新灰度缓冲。
// 整屏(区域==全屏)时零拷贝直接返回原缓冲。调用方须保证区域已夹紧合法。
func CropGray(gray []byte, w, h, x1, y1, x2, y2 int) ([]byte, int, int) {
	if x1 == 0 && y1 == 0 && x2 == w && y2 == h {
		return gray, w, h
	}
	cw, ch := x2-x1, y2-y1
	out := make([]byte, cw*ch)
	for y := 0; y < ch; y++ {
		srcOff := (y1+y)*w + x1
		copy(out[y*cw:(y+1)*cw], gray[srcOff:srcOff+cw])
	}
	return out, cw, ch
}

// FindImageRegion 在屏灰度的指定像素区域内找图,命中坐标换算回全帧(改进#4)。
// x2/y2<=0 或越界表示到边界;区域非法/等于全屏则退化为整屏 FindImage。
// 收益:搜索面积小→更快,且避免别处误命中。
func FindImageRegion(screenGray []byte, w, h, x1, y1, x2, y2 int, tplPNG []byte, thresh float64) (Match, error) {
	// 夹紧区域
	if x1 < 0 {
		x1 = 0
	}
	if y1 < 0 {
		y1 = 0
	}
	if x2 <= 0 || x2 > w {
		x2 = w
	}
	if y2 <= 0 || y2 > h {
		y2 = h
	}
	if x1 >= x2 || y1 >= y2 || (x1 == 0 && y1 == 0 && x2 == w && y2 == h) {
		return FindImage(screenGray, w, h, tplPNG, thresh) // 非法或全屏 → 整屏找
	}
	crop, cw, ch := CropGray(screenGray, w, h, x1, y1, x2, y2)
	m, err := FindImage(crop, cw, ch, tplPNG, thresh)
	if err != nil {
		return m, err
	}
	// FindImage 返回的是【裁剪图】内的中心像素坐标;换算回全帧坐标 + 归一化。
	m.X += x1
	m.Y += y1
	m.NX = float64(m.X) / float64(w)
	m.NY = float64(m.Y) / float64(h)
	return m, nil
}
