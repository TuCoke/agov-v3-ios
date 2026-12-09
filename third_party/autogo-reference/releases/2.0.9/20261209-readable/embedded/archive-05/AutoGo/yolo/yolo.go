package yolo

import (
	image "image"
)

type Yolo struct {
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

// New 创建一个 Yolo 实例对象。成功返回实例对象*Yolo，如果加载失败则返回 nil。
//
// 参数：
//   - version：模型版本，目前仅支持v5和v8
//   - cpuThreadNum：用于模型推理的 CPU 线程数。
//   - paramPath：模型参数文件路径。
//   - binPath：模型二进制文件路径。
//   - labels：标签文本，多个标签使用,进行隔开。
func New(version string, cpuThreadNum int, paramPath, binPath, labels string) (r0 *Yolo) { return }

// Detect 在屏幕指定区域进行目标检测。
//
// 参数：
//   - x1：区域左上角的 x 坐标
//   - y1：区域左上角的 y 坐标
//   - x2：区域右下角的 x 坐标，当为 0 时表示使用屏幕最大宽度
//   - y2：区域右下角的 y 坐标，当为 0 时表示使用屏幕最大高度
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func (y *Yolo) Detect(x1, y1, x2, y2 int, displayId ...int) (r0 []Result) { return }

// DetectFromImage 从图像对象进行目标检测。
//
// 参数：
//   - img：要检测的图像对象
func (y *Yolo) DetectFromImage(img *image.NRGBA) (r0 []Result) { return }

// DetectFromBase64 从Base64编码的图像数据进行目标检测。
//
// 参数：
//   - b64：Base64编码的图像数据
func (y *Yolo) DetectFromBase64(b64 string) (r0 []Result) { return }

// DetectFromPath 从图像文件路径进行目标检测。
//
// 参数：
//   - path：图像文件路径
func (y *Yolo) DetectFromPath(path string) (r0 []Result) { return }

// Close 关闭 YOLO 模型实例，释放相关资源。
func (y *Yolo) Close() {}
