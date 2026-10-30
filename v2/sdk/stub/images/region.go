package images

// CropGray 从灰度屏(w×h,行主序)裁出像素区域 [x1,y1,x2,y2) 的新灰度缓冲。
// 整屏(区域==全屏)时零拷贝直接返回原缓冲。调用方须保证区域已夹紧合法。
func CropGray(gray []byte, w, h, x1, y1, x2, y2 int) ([]byte, int, int) {
	var r0 []byte
	var r1 int
	var r2 int
	return r0, r1, r2
}

// FindImageRegion 在屏灰度的指定像素区域内找图,命中坐标换算回全帧(改进#4)。
// x2/y2<=0 或越界表示到边界;区域非法/等于全屏则退化为整屏 FindImage。
// 收益:搜索面积小→更快,且避免别处误命中。
func FindImageRegion(screenGray []byte, w, h, x1, y1, x2, y2 int, tplPNG []byte, thresh float64) (Match, error) {
	var r0 Match
	var r1 error
	return r0,
		// 夹紧区域
		r1
}

// 非法或全屏 → 整屏找

// FindImage 返回的是【裁剪图】内的中心像素坐标;换算回全帧坐标 + 归一化。
