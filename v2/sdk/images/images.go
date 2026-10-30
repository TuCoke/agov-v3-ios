// Package images 找图(仿 AutoGo images 包)。底层 cgo 调 OpenCV matchTemplate。
// 找图是纯计算:不需要 root、不需要 Java。截图由 capture 包提供,这里只做匹配。
package images

/*
int cv_match_pyramid(const unsigned char* img, int iw, int ih,
                     const unsigned char* tpl, int tw, int th,
                     int f, int* ox, int* oy, double* oscore);
int cv_match_scaled(const unsigned char* img, int iw, int ih,
                    const unsigned char* tpl, int tw, int th,
                    double smin, double smax, int steps, int f,
                    int* ox, int* oy, double* oscore);
int cv_match_multiscale(const unsigned char* img, int iw, int ih,
                        const unsigned char* tpl, int tw, int th,
                        double smin, double smax, int steps,
                        int* ox, int* oy, double* oscore);
*/
import "C"

import (
	"bytes"
	"fmt"
	"image"
	// 只为注册解码器(image.Decode 靠它们识别格式);素材图多是 JPEG,不注册就解不了
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"unsafe"
)

// Match 找图结果。X/Y 为原图像素,NX/NY 为归一化 0..1(跨分辨率点击用)。
type Match struct {
	Found  bool
	X, Y   int
	NX, NY float64
	Score  float64
}

// pngToGray 把图片解码成灰度缓冲。
//
// 名字保留 png 前缀是为了不惊动调用方,实际走通用解码:PNG / JPEG / GIF 都认。
// 原来硬用 png.Decode,传 JPG 就报 "png: invalid format: not a PNG file" ——
// 而素材图绝大多数是 JPG,等于这条路对真实素材根本用不了(真机上撞到过)。
func pngToGray(data []byte) ([]byte, int, int, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	g := make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, gg, bb, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			g[y*w+x] = byte((int(r>>8)*299 + int(gg>>8)*587 + int(bb>>8)*114) / 1000)
		}
	}
	return g, w, h, nil
}

// FindImage 在整屏灰度(screenGray, w×h)里找模板(PNG),金字塔匹配。
// thresh 为置信阈值,低于则 Found=false。
func FindImage(screenGray []byte, w, h int, tplPNG []byte, thresh float64) (Match, error) {
	if len(screenGray) < w*h {
		return Match{}, fmt.Errorf("屏幕灰度缓冲过小")
	}
	tpl, tw, th, err := GrayTemplate(tplPNG)
	if err != nil {
		return Match{}, fmt.Errorf("模板解码失败: %v", err)
	}
	if tw > w || th > h || tw < 8 || th < 8 {
		return Match{}, fmt.Errorf("模板尺寸不合法 %dx%d(屏 %dx%d)", tw, th, w, h)
	}
	var ox, oy C.int
	var score C.double
	C.cv_match_pyramid(
		(*C.uchar)(unsafe.Pointer(&screenGray[0])), C.int(w), C.int(h),
		(*C.uchar)(unsafe.Pointer(&tpl[0])), C.int(tw), C.int(th),
		4, &ox, &oy, &score)
	x, y := int(ox), int(oy)
	m := Match{
		Found: float64(score) >= thresh,
		X:     x, Y: y,
		NX: float64(x) / float64(w), NY: float64(y) / float64(h),
		Score: float64(score),
	}
	return m, nil
}

// FindImageScaled 多尺度找图(金字塔加速):模板大小未知/上传图与屏上尺寸不一时用。
// 默认扫 0.35~1.8 共 16 档、降采样 2 倍粗搜。返回最佳命中(达阈值则 Found)。
func FindImageScaled(screenGray []byte, w, h int, tplPNG []byte, thresh float64) (Match, error) {
	if len(screenGray) < w*h || w <= 0 || h <= 0 {
		return Match{}, fmt.Errorf("屏幕灰度缓冲过小")
	}
	tpl, tw, th, err := GrayTemplate(tplPNG)
	if err != nil {
		return Match{}, fmt.Errorf("模板解码失败: %v", err)
	}
	if tw < 8 || th < 8 {
		return Match{}, fmt.Errorf("模板过小 %dx%d", tw, th)
	}
	var ox, oy C.int
	var score C.double
	C.cv_match_scaled(
		(*C.uchar)(unsafe.Pointer(&screenGray[0])), C.int(w), C.int(h),
		(*C.uchar)(unsafe.Pointer(&tpl[0])), C.int(tw), C.int(th),
		0.35, 1.8, 16, 2, &ox, &oy, &score)
	x, y := int(ox), int(oy)
	return Match{
		Found: float64(score) >= thresh, X: x, Y: y,
		NX: float64(x) / float64(w), NY: float64(y) / float64(h), Score: float64(score),
	}, nil
}

// FindImageMultiScale 跨分辨率鲁棒版(模板尺度未知时用,较慢)。
func FindImageMultiScale(screenGray []byte, w, h int, tplPNG []byte, smin, smax float64, steps int, thresh float64) (Match, error) {
	if len(screenGray) < w*h || w <= 0 || h <= 0 {
		return Match{}, fmt.Errorf("屏幕灰度缓冲过小")
	}
	tpl, tw, th, err := GrayTemplate(tplPNG)
	if err != nil {
		return Match{}, err
	}
	if tw < 8 || th < 8 {
		return Match{}, fmt.Errorf("模板过小 %dx%d", tw, th)
	}
	var ox, oy C.int
	var score C.double
	C.cv_match_multiscale(
		(*C.uchar)(unsafe.Pointer(&screenGray[0])), C.int(w), C.int(h),
		(*C.uchar)(unsafe.Pointer(&tpl[0])), C.int(tw), C.int(th),
		C.double(smin), C.double(smax), C.int(steps), &ox, &oy, &score)
	x, y := int(ox), int(oy)
	return Match{
		Found: float64(score) >= thresh, X: x, Y: y,
		NX: float64(x) / float64(w), NY: float64(y) / float64(h), Score: float64(score),
	}, nil
}
