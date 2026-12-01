// 找色（C 实现随包内联）：对标 AutoGo 2.x 把像素算法直接编进 SDK 二进制的做法，
// 不再链接 libagovkit.so。Go 侧只做参数编组。
package images

/*
#include "agovkit.h"
*/

// spec 一个颜色候选（基色 + 每通道偏色）。
type spec struct{ R, G, B, Dr, Dg, Db int }

// relPt 相对多点找色的一个偏移点。
type relPt struct {
	Dx, Dy int
	Specs  []spec
}

// cmpColor (x,y) 是否命中任一候选色。

// findColor 区域内按 dir 找首个命中像素。

// countColor 区域内命中像素数。

// flatRel 把 []relPt 摊平成扁平数组（避免 cgo 嵌套指针）。

// findMultiColor 相对多点找色，返回首个锚点。

// findMultiColorAll 相对多点找色找全部。
