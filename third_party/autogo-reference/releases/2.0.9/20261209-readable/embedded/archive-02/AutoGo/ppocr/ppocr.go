package ppocr

import (
	image "image"
)

type Ppocr struct {
}

type Result struct {
	X       int     `json:"X"`
	Y       int     `json:"Y"`
	Width   int     `json:"宽"`
	Height  int     `json:"高"`
	Label   string  `json:"标签"`
	Score   float64 `json:"精度"`
	CenterX int     `json:"-"`
	CenterY int     `json:"-"`
}

// New 创建一个 Ppocr 实例对象。成功返回实例对象*Ppocr，如果加载失败则返回 nil。
//
// 参数：
//   - version：模型版本，目前仅支持v2和v5
func New(version string) (r0 *Ppocr) { return }

// Ocr 在屏幕指定区域进行OCR文字识别。
//
// 参数：
//   - x1：区域左上角的 x 坐标
//   - y1：区域左上角的 y 坐标
//   - x2：区域右下角的 x 坐标，当为 0 时表示使用屏幕最大宽度
//   - y2：区域右下角的 y 坐标，当为 0 时表示使用屏幕最大高度
//   - colorStr：文字颜色范围，格式如 "FFFFFF" 或 "FFFFFF-101010"，"-" 后表示偏色范围，如果不需要指定则直接传入空字符串""
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func (p *Ppocr) Ocr(x1, y1, x2, y2 int, colorStr string, displayId ...int) (r0 []Result) { return }

// OcrFromImage 从图像对象进行OCR文字识别。
//
// 参数：
//   - img：要识别的图像对象
//   - colorStr：文字颜色范围，格式如 "FFFFFF" 或 "FFFFFF-101010"
func (p *Ppocr) OcrFromImage(img *image.NRGBA, colorStr string) (r0 []Result) { return }

// OcrFromBase64 从Base64编码的图像数据进行OCR文字识别。
//
// 参数：
//   - b64：Base64编码的图像数据
//   - colorStr：文字颜色范围，格式如 "FFFFFF" 或 "FFFFFF-101010"
func (p *Ppocr) OcrFromBase64(b64 string, colorStr string) (r0 []Result) { return }

// OcrFromPath 从图像文件路径进行OCR文字识别。
//
// 参数：
//   - path：图像文件路径
//   - colorStr：文字颜色范围，格式如 "FFFFFF" 或 "FFFFFF-101010"
func (p *Ppocr) OcrFromPath(path string, colorStr string) (r0 []Result) { return }

// Close 关闭 PPOCR 实例。
func (p *Ppocr) Close() {}
