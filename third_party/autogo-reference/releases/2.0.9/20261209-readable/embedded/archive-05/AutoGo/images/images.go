package images

import (
	image "image"
)

type colorInfo struct {
}

type Point struct {
	X int
	Y int
}

type matchRect struct {
}

type opRange2D struct {
}

// CaptureScreen 截取屏幕的指定区域。
//
// 参数：
//   - x1：区域左上角的 x 坐标
//   - y1：区域左上角的 y 坐标
//   - x2：区域右下角的 x 坐标，当为 0 时表示使用屏幕最大宽度
//   - y2：区域右下角的 y 坐标，当为 0 时表示使用屏幕最大高度
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func CaptureScreen(x1, y1, x2, y2 int, displayId ...int) (r0 *image.NRGBA) { return }

// Pixel 获取指定坐标点的颜色值。
//
// 参数：
//   - x：坐标点的 x 位置
//   - y：坐标点的 y 位置
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func Pixel(x, y int, displayId ...int) (r0 string) { return }

// CmpColor 比较指定坐标点 (x, y) 的颜色。
//
// 参数：
//   - x：坐标点的 x 位置
//   - y：坐标点的 y 位置
//   - colorStr：颜色字符串，格式如 "FFFFFF|CCCCCC-101010"，每种颜色用 "|" 分割，"-" 后表示偏色
//   - sim：相似度，取值范围 0.1-1.0
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func CmpColor(x, y int, colorStr string, sim float32, displayId ...int) (r0 bool) { return }

// FindColor 在指定区域内查找目标颜色。
//
// 参数：
//   - x1：区域左上角的 x 坐标
//   - y1：区域左上角的 y 坐标
//   - x2：区域右下角的 x 坐标，当为 0 时表示使用屏幕最大宽度
//   - y2：区域右下角的 y 坐标，当为 0 时表示使用屏幕最大高度
//   - colorStr：颜色格式串，例如 "FFFFFF|CCCCCC-101010"
//   - sim：相似度，取值范围 0.1-1.0
//   - dir：查找方向，0-3 分别表示不同的查找方向
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
//
// 查找方向说明：
// - 0 - 从左到右，从上到下
// - 1 - 从右到左，从上到下
// - 2 - 从左到右，从下到上
// - 3 - 从右到左，从下到上
func FindColor(x1, y1, x2, y2 int, colorStr string, sim float32, dir int, displayId ...int) (r0 int, r1 int) {
	return
}

// GetColorCountInRegion 计算指定区域内符合颜色条件的像素数量。
//
// 参数：
//   - x1：区域左上角的 x 坐标
//   - y1：区域左上角的 y 坐标
//   - x2：区域右下角的 x 坐标，当为 0 时表示使用屏幕最大宽度
//   - y2：区域右下角的 y 坐标，当为 0 时表示使用屏幕最大高度
//   - colorStr：要查找的颜色字符串，例如 "FFFFFF|CCCCCC-101010"
//   - sim：相似度，取值范围 0.1-1.0
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func GetColorCountInRegion(x1, y1, x2, y2 int, colorStr string, sim float32, displayId ...int) (r0 int) {
	return
}

// DetectsMultiColors 根据指定的颜色串信息在屏幕进行多点颜色比对（多点比色）。
//
// 参数：
//   - colors：颜色模板字符串，例如 "369,1220,ffab2d-101010,370,1221,24b1ff-101010,380,390,907efd-101010"
//   - sim：相似度，取值范围 0.1-1.0
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func DetectsMultiColors(colors string, sim float32, displayId ...int) (r0 bool) { return }

// DetectsMultiColorsFromResource 从资源多点比色，使用 resources/autogo.rc 内 compare-colors.txt 中保存的颜色坐标和相似度。
//
// 参数：
//   - name：该点阵记录等号左侧的资源名称。
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
//
// 返回值：
// 所有点符合颜色要求时返回 true；资源缺失、记录无效或不匹配时返回 false，不额外返回错误。
func DetectsMultiColorsFromResource(name string, displayId ...int) (r0 bool) { return }

// FindMultiColors 在指定区域内查找匹配的多点颜色序列（多点找色）。
//
// 参数：
//   - x1：区域左上角的 x 坐标
//   - y1：区域左上角的 y 坐标
//   - x2：区域右下角的 x 坐标，当为 0 时表示使用屏幕最大宽度
//   - y2：区域右下角的 y 坐标，当为 0 时表示使用屏幕最大高度
//   - colors：颜色模板字符串，例如 "ffccff-151515,635,978,ffab2d-101010,6,29,24b1ff-101010"
//   - sim：相似度，取值范围 0.1-1.0
//   - dir：查找方向，0-3 分别表示不同的查找方向
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func FindMultiColors(x1, y1, x2, y2 int, colors string, sim float32, dir int, displayId ...int) (r0 int, r1 int) {
	return
}

// FindMultiColorsFromResource 从资源多点找色，使用 resources/autogo.rc 内 find-colors.txt 中保存的点阵参数。
//
// 参数：
//   - name：该点阵记录等号左侧的资源名称。
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
//
// 返回值：
// 找到时返回第一个基准点的坐标；资源缺失、记录无效或未找到时返回 (-1, -1)，不额外返回错误。
func FindMultiColorsFromResource(name string, displayId ...int) (r0 int, r1 int) { return }

// FindMultiColorsAll 在指定区域内查找匹配的多点颜色序列并返回所有符合条件的坐标。
//
// 参数：
//   - x1：区域左上角的 x 坐标
//   - y1：区域左上角的 y 坐标
//   - x2：区域右下角的 x 坐标，当为 0 时表示使用屏幕最大宽度
//   - y2：区域右下角的 y 坐标，当为 0 时表示使用屏幕最大高度
//   - colors：颜色模板字符串，例如 "ffccff-151515,635,978,ffab2d-101010,6,29,24b1ff-101010"
//   - sim：相似度，取值范围 0.1-1.0
//   - dir：查找方向，0-3 分别表示不同的查找方向
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func FindMultiColorsAll(x1, y1, x2, y2 int, colors string, sim float32, dir int, displayId ...int) (r0 []Point) {
	return
}

// ReadFromResource 读取资源图片并返回独立的 *image.NRGBA 副本，失败返回 nil。每张资源图首次使用时解码缓存，后续找图和读取共用缓存。
//
// 参数：
//   - name：资源图片名称，可省略扩展名；同名 PNG 和 BMP 同时存在时需指定扩展名
func ReadFromResource(name string) (r0 *image.NRGBA) { return }

// ReadFromPath 读取路径指定的图片文件并返回图像对象。
//
// 参数：
//   - path：要读取的图片文件路径
func ReadFromPath(path string) (r0 *image.NRGBA) { return }

// ToNrgba 将任意 image.Image 对象转换为 *image.NRGBA。
//
// 参数：
//   - img：要转换的图像对象
func ToNrgba(img image.Image) (r0 *image.NRGBA) { return }

// ReadFromBase64 解码 Base64 数据并返回解码后的图片对象。
//
// 参数：
//   - base64Str：要解码的 Base64 字符串
func ReadFromBase64(base64Str string) (r0 *image.NRGBA) { return }

// ReadFromBytes 解码字节数组并返回解码后的图片对象。
//
// 参数：
//   - data：要解码的字节数组
func ReadFromBytes(data []byte) (r0 *image.NRGBA) { return }

// Save 把图片保存到指定路径。
//
// 参数：
//   - img：要保存的图像对象
//   - path：保存图片的文件路径
//   - quality：保存图片的质量（如果适用）
func Save(img *image.NRGBA, path string, quality int) (r0 bool) { return }

// EncodeToBase64 把图像对象编码为 Base64 数据。
//
// 参数：
//   - img：要编码的图像对象
//   - fromat：编码的图片格式（如 "png", "jpg" 等）
//   - quality：编码的图片质量
func EncodeToBase64(img *image.NRGBA, fromat string, quality int) (r0 string) { return }

// EncodeToBytes 把图片编码为字节数组。
//
// 参数：
//   - img：要编码的图像对象
//   - fromat：编码的图片格式（如 "png", "jpg" 等）
//   - quality：编码的图片质量
func EncodeToBytes(img *image.NRGBA, fromat string, quality int) (r0 []byte) { return }

// Clip 从源图像中裁剪指定区域并返回新图像。
//
// 参数：
//   - img：要裁剪的图像
//   - x1：裁剪区域左上角 x 坐标
//   - y1：裁剪区域左上角 y 坐标
//   - x2：裁剪区域右下角 x 坐标
//   - y2：裁剪区域右下角 y 坐标
func Clip(img *image.NRGBA, x1, y1, x2, y2 int) (r0 *image.NRGBA) { return }

// Resize 调整图像大小。
//
// 参数：
//   - img：要调整的图像
//   - width：目标宽度
//   - height：目标高度
func Resize(img *image.NRGBA, width, height int) (r0 *image.NRGBA) { return }

// Rotate 旋转图像。
//
// 参数：
//   - img：要旋转的图像
//   - degree：旋转角度（顺时针方向）
func Rotate(img *image.NRGBA, degree int) (r0 *image.NRGBA) { return }

// Grayscale 将彩色图像转换为灰度图像。
//
// 参数：
//   - img：要转换的彩色图像
func Grayscale(img *image.NRGBA) (r0 *image.Gray) { return }

// ApplyThreshold 对图像应用阈值处理。
//
// 参数：
//   - img：要处理的图像
//   - threshold：阈值
//   - maxVal：超过阈值后应用的值
//   - typ：阈值类型，如 "BINARY", "BINARY_INV" 等
func ApplyThreshold(img *image.NRGBA, threshold, maxVal int, typ string) (r0 *image.Gray) { return }

// ApplyAdaptiveThreshold 应用自适应阈值处理。
//
// 参数：
//   - img：要处理的图像
//   - maxValue：最大值
//   - adaptiveMethod：自适应方法，如 "MEAN_C", "GAUSSIAN_C"
//   - thresholdType：阈值类型，如 "BINARY", "BINARY_INV"
//   - blockSize：用于计算阈值的像素邻域大小
//   - C：从平均值或加权平均值中减去的常量
func ApplyAdaptiveThreshold(img *image.NRGBA, maxValue float64, adaptiveMethod string, thresholdType string, blockSize int, C float64) (r0 *image.Gray) {
	return
}

// ApplyBinarization 应用二值化处理。
//
// 参数：
//   - img：要处理的图像
//   - threshold：阈值
func ApplyBinarization(img *image.NRGBA, threshold int) (r0 *image.Gray) { return }

// FindImage 在指定区域内查找匹配的图片模板。返回找到的图片左上角坐标，如果未找到则返回 (-1, -1)。
//
// 参数：
//   - x1：区域左上角的坐标。
//   - y1：区域左上角的坐标。
//   - x2：区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - y2：区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - template：模板图片的字节数组指针，表示要在区域内查找的图片。
//   - isGray：是否将图像转换为灰度图进行匹配。
//   - isTransparent：是否按透明图处理。为 true 时，模板左上角第一个像素的 RGB 颜色会被当作透明色，匹配时忽略模板中所有同色像素。
//   - sim：相似度阈值，取值范围为 0.1 到 1.0，值越高表示匹配要求越精确。
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func FindImage(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId ...int) (r0 int, r1 int) {
	return
}

// FindImageFromResource 从资源找图，按名称使用预加载的 PNG/BMP 模板，返回匹配的左上角坐标。资源位于项目的 resources/autogo.rc 中。
//
// 参数：
//   - x1：查找区域左上角的坐标。
//   - y1：查找区域左上角的坐标。
//   - x2：查找区域右下角的坐标，为 0 时使用屏幕最大宽度或高度。
//   - y2：查找区域右下角的坐标，为 0 时使用屏幕最大宽度或高度。
//   - name：images/ 内的图片资源名称，可带或不带 .png、.bmp；同名两种格式同时存在时必须带扩展名。
//   - isGray：是否将图像转换为灰度图进行匹配。
//   - isTransparent：是否将模板左上角像素的 RGB 颜色作为透明色，忽略所有同色像素。
//   - sim：相似度阈值，取值范围为 0.0 到 1.0。
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
//
// 返回值：
// 找到时返回坐标 (x, y)；资源缺失或未找到时返回 (-1, -1)，不额外返回错误。
func FindImageFromResource(x1, y1, x2, y2 int, name string, isGray, isTransparent bool, sim float32, displayId ...int) (r0 int, r1 int) {
	return
}

// FindImageFromImage 在给定图像中查找匹配的图片模板。参数含义与 FindImage 相同，但 img 直接作为待匹配图像，不会进行屏幕截图。
//
// 参数：
//   - img：待匹配图像。
//   - template：模板图片的字节数组指针。
//   - isGray：是否将图像转换为灰度图进行匹配。
//   - isTransparent：是否按透明图处理。为 true 时，模板左上角第一个像素的 RGB 颜色会被当作透明色。
//   - sim：相似度阈值，取值范围为 0.1 到 1.0。
func FindImageFromImage(img *image.NRGBA, template *[]byte, isGray, isTransparent bool, sim float32) (r0 int, r1 int) {
	return
}

// FindImageAll 在指定区域内查找匹配的图片模板，返回所有符合条件的坐标。
//
// 参数：
//   - x1：区域左上角的坐标。
//   - y1：区域左上角的坐标。
//   - x2：区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - y2：区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - template：模板图片的字节数组指针，表示要在区域内查找的图片。
//   - isGray：是否将图像转换为灰度图进行匹配。
//   - isTransparent：是否按透明图处理。为 true 时，模板左上角第一个像素的 RGB 颜色会被当作透明色。
//   - sim：相似度阈值，取值范围为 0.1 到 1.0，值越高表示匹配要求越精确。
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func FindImageAll(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId ...int) (r0 []Point) {
	return
}
