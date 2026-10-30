package images

// 找色/比色/多点比色 —— 对标 AutoGo images 的 API 面与格式(实现闭源,只对标 API+行为,算法自写)。
// rgb 为紧凑 RGB(w*h*3,来自 capture.ScreencapRGB),行主序,左上原点。
//
// 颜色串格式(照 AutoGo):
//   单色:  "RRGGBB" 或 "RRGGBB-偏色"(偏色为每通道允许误差的 16 进制,如 "-101010")。
//   多选:  "FFFFFF|CCCCCC-101010"( "|" 分隔的若干候选,命中任一即算匹配)。
//   sim:   相似度 0.1-1.0,越大越严。实际每通道容差 = 偏色 + round((1-sim)*255)(封 255)。
//   dir:   查找方向 0=左→右上→下 1=右→左上→下 2=左→右下→上 3=右→左下→上。

type colorSpec struct{ r, g, b, dr, dg, db int } // 基色 + 每通道偏色

// parseSpec 解析 "RRGGBB" 或 "RRGGBB-oooooo"。

// parseList 解析 "|" 分隔的候选颜色。

// matchPx 像素(索引 i)是否命中任一候选色。base = round((1-sim)*255)。

// Pixel 取 (x,y) 颜色 "RRGGBB"。
func Pixel(rgb []byte, w, h, x, y int) string { var r0 string; return r0 }

// CmpColor 判断 (x,y) 是否命中 colorStr(支持 | 多选、- 偏色)。
func CmpColor(rgb []byte, w, h, x, y int, colorStr string, sim float64) bool { var r0 bool; return r0 }

// iterRegion 按 dir 遍历区域,命中回调返回 true 则停。

// 下→上

// 右→左

// FindColor 区域内按 dir 找首个命中像素,返回坐标,找不到 (-1,-1)。
func FindColor(rgb []byte, w, h, x1, y1, x2, y2 int, colorStr string, sim, _dir float64) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}

// GetColorCountInRegion 区域内命中像素计数。
func GetColorCountInRegion(rgb []byte, w, h, x1, y1, x2, y2 int, colorStr string, sim float64) int {
	var r0 int
	return r0
}

// mcPoint 多点比色的一个点:绝对/相对坐标 + 颜色候选。
type mcPoint struct {
	x, y  int
	specs []colorSpec
}

// parseAbsMulti 解析 "x,y,color,x,y,color,..."(DetectsMultiColors 用,绝对坐标)。

// DetectsMultiColors 绝对多点比色:所有点都命中各自颜色 → true。
func DetectsMultiColors(rgb []byte, w, h int, colors string, sim float64) bool {
	var r0 bool
	return r0
}

// parseRelMulti 解析 "anchorColor,dx,dy,color,dx,dy,color,...":首为参考色,其后 (dx,dy,color) 三元组。

// FindMultiColors 相对多点找色:区域内按 dir 找参考色,且各相对偏移点都命中 → 返回参考点。
// FindMultiColorsAll 多点找色的"找全部"版(对标 AutoGo FindMultiColorsAll)。
// 返回区域内所有命中的锚点像素坐标(光栅顺序,不受 dir 影响)。无命中返回 nil。
func FindMultiColorsAll(rgb []byte, w, h, x1, y1, x2, y2 int, colors string, sim float64) [][2]int {
	var r0 [][2]int
	return r0
}

func FindMultiColors(rgb []byte, w, h, x1, y1, x2, y2 int, colors string, sim, _dir float64) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}
