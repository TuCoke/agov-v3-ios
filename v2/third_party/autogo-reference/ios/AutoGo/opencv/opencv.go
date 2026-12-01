package opencv

import (
	"fmt"
	"github.com/Dasongzi1366/AutoGo/resource"
	"image"
	"image/color"
	"math"

	"github.com/Dasongzi1366/AutoGo/images"
)

// FindImage 在指定区域内查找匹配的图片模板。
//
// 参数：
//   - x1, y1: 区域左上角的坐标。
//   - x2, y2: 区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - template: 模板图片的字节数组指针，表示要在区域内查找的图片。
//   - isGray: 布尔值，指示是否将图像转换为灰度图进行匹配。
//   - sim: 相似度阈值，取值范围为 0.1 到 1.0，值越高表示匹配要求越精确。
//   - isTransparent: 是否按透明图处理。为 true 时，模板左上角第一个像素的 RGB 颜色会被当作透明色。
//
// 返回值：
//   - (int, int): 返回找到的图片左上角坐标。如果未找到则返回 (-1, -1)。
func FindImage(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32) (int, int) {
	points := findImages(images.CaptureScreen(x1, y1, x2, y2), x1, y1, template, isGray, sim, isTransparent, 1)
	if len(points) == 0 {
		return -1, -1
	}
	return points[0].X, points[0].Y
}

// FindImageFromResource 从资源查找匹配的图片模板。
//
// 参数：
//   - x1, y1: 查找区域左上角的坐标。
//   - x2, y2: 查找区域右下角的坐标，为 0 时使用屏幕最大宽度或高度。
//   - name: 图片资源名称，支持 PNG、BMP，可省略扩展名；两种格式同名时必须指定扩展名。
//   - isGray: 是否将图像转换为灰度图进行匹配。
//   - isTransparent: 是否将模板左上角像素的 RGB 颜色作为透明色，忽略所有同色像素。
//   - sim: 相似度阈值，范围为 0.0 到 1.0。
//
// 返回值：
//   - (int, int): 匹配位置的左上角坐标；资源缺失或未找到时返回 (-1, -1)。
//
// 图片字节在项目启动时预加载，调用时不重复读取文件或解压资源。
// 模板解码、灰度及透明色处理、匹配算法与 FindImage 一致。
func FindImageFromResource(x1, y1, x2, y2 int, name string, isGray, isTransparent bool, sim float32) (int, int) {
	template := resource.Image(name)
	if template == nil {
		return -1, -1
	}
	return FindImage(x1, y1, x2, y2, template, isGray, isTransparent, sim)
}

func FindImageFromImage(img *image.NRGBA, template *[]byte, isGray, isTransparent bool, sim float32) (int, int) {
	points := findImages(img, 0, 0, template, isGray, sim, isTransparent, 1)
	if len(points) == 0 {
		return -1, -1
	}
	return points[0].X, points[0].Y
}

func FindImageAll(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32) []images.Point {
	return findImages(images.CaptureScreen(x1, y1, x2, y2), x1, y1, template, isGray, sim, isTransparent, 0)
}

func findImages(img *image.NRGBA, x1, y1 int, template *[]byte, isGray bool, sim float32, isTransparent bool, limit int) []images.Point {
	if img == nil {
		return nil
	}

	mat2, mat3 := byte2mat(template, isGray, isTransparent)
	defer mat2.Close()
	defer mat3.Close()

	if mat2.Empty() {
		return nil
	}

	bounds := img.Bounds()

	if bounds.Dx() < mat2.Cols() || bounds.Dy() < mat2.Rows() {
		return nil
	}

	mat1, err := NewMatFromBytes(bounds.Dy(), bounds.Dx(), MatTypeCV8UC4, img.Pix)
	if err != nil {
		return nil
	}

	if isGray {
		mat1 = matGray(mat1)
	}
	defer mat1.Close()

	result := NewMat()
	defer result.Close()

	MatchTemplate(mat1, mat2, &result, TmCcoeffNormed, mat3)
	sanitizeMatchResult(&result)
	threshold := 0.5 + sim*0.5
	var points []images.Point
	templateWidth := mat2.Cols()
	templateHeight := mat2.Rows()

	for {
		_, maxVal, _, maxLoc := MinMaxLoc(result)
		if maxVal < threshold {
			break
		}

		points = append(points, images.Point{
			X: maxLoc.X + x1,
			Y: maxLoc.Y + y1,
		})

		suppressMatchedRegion(&result, maxLoc, templateWidth, templateHeight)
		if limit > 0 && len(points) >= limit {
			break
		}
	}

	return points
}

func sanitizeMatchResult(result *Mat) {
	data, err := result.DataPtrFloat32()
	if err == nil {
		for i, v := range data {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				data[i] = -1
			}
		}
		return
	}

	for y := 0; y < result.Rows(); y++ {
		for x := 0; x < result.Cols(); x++ {
			v := result.GetFloatAt(y, x)
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				result.SetFloatAt(y, x, -1)
			}
		}
	}
}

func suppressMatchedRegion(result *Mat, loc image.Point, width, height int) {
	if width <= 0 || height <= 0 {
		return
	}

	left := maxInt(loc.X-width+1, 0)
	top := maxInt(loc.Y-height+1, 0)
	right := minInt(loc.X+width, result.Cols())
	bottom := minInt(loc.Y+height, result.Rows())
	if left >= right || top >= bottom {
		result.SetFloatAt(loc.Y, loc.X, -1)
		return
	}

	region := result.Region(image.Rect(left, top, right, bottom))
	defer region.Close()
	region.SetTo(NewScalar(-1, -1, -1, -1))
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func byte2mat(pngData *[]byte, isGray bool, isTransparent bool) (Mat, Mat) {
	img := images.ReadFromBytes(*pngData)
	if img == nil {
		fmt.Println("图像解码失败")
		return NewMat(), NewMat()
	}

	bounds := img.Bounds()
	templateMat, _ := NewMatFromBytes(bounds.Dy(), bounds.Dx(), MatTypeCV8UC4, img.Pix)

	if isGray {
		templateMat = matGray(templateMat)
	}

	var maskMat Mat
	if isTransparent {
		maskMat = createMask(img)
	} else {
		maskMat = NewMat()
	}

	return templateMat, maskMat
}

func matGray(mat Mat) Mat {
	grayMat := NewMat()
	CvtColor(mat, &grayMat, ColorBGRToGray)
	_ = mat.Close()
	return grayMat
}

func createMask(img *image.NRGBA) Mat {
	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	// 左上角第一个像素作为透明色，模板中同色像素在匹配时会被忽略。
	c0 := getRGB(img.At(0, 0))

	mask := NewMatWithSize(height, width, MatTypeCV8U)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if getRGB(img.At(x, y)) == c0 {
				mask.SetUCharAt(y, x, 0)
			} else {
				mask.SetUCharAt(y, x, 255)
			}
		}
	}

	return mask
}

func getRGB(c color.Color) color.RGBA {
	r, g, b, _ := c.RGBA() // 忽略 Alpha 通道
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), 255}
}
