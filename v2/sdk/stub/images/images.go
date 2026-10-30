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

// 只为注册解码器(image.Decode 靠它们识别格式);素材图多是 JPEG,不注册就解不了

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

// FindImage 在整屏灰度(screenGray, w×h)里找模板(PNG),金字塔匹配。
// thresh 为置信阈值,低于则 Found=false。
func FindImage(screenGray []byte, w, h int, tplPNG []byte, thresh float64) (Match, error) {
	var r0 Match
	var r1 error
	return r0, r1
}

// FindImageScaled 多尺度找图(金字塔加速):模板大小未知/上传图与屏上尺寸不一时用。
// 默认扫 0.35~1.8 共 16 档、降采样 2 倍粗搜。返回最佳命中(达阈值则 Found)。
func FindImageScaled(screenGray []byte, w, h int, tplPNG []byte, thresh float64) (Match, error) {
	var r0 Match
	var r1 error
	return r0, r1
}

// FindImageMultiScale 跨分辨率鲁棒版(模板尺度未知时用,较慢)。
func FindImageMultiScale(screenGray []byte, w, h int, tplPNG []byte, smin, smax float64, steps int, thresh float64) (Match, error) {
	var r0 Match
	var r1 error
	return r0, r1
}
