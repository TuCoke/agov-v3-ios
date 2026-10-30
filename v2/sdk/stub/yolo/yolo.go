// Package yolo 目标检测(仿 AutoGo yolo 包的 API 形状)。
// 后端 = ncnn(与 AutoGo 一致);模型为 ncnn 的 .param/.bin。
// 编译需 ncnn 头/库,经 CGO_CPPFLAGS/CGO_LDFLAGS 传入(见 run.bat / 构建脚本)。
package yolo

/*
#include <stdlib.h>
typedef struct { int x, y, w, h, cls; float score; } YoloBox;
int  yolo_load(const char* paramPath, const char* binPath, int targetSize);
int  yolo_detect(const unsigned char* rgb, int width, int height, float prob_thr, float nms_thr, YoloBox* out, int maxOut);
void yolo_close();
*/

// Result 检测结果(仿 AutoGo yolo.Result)。X/Y/Width/Height 为原图像素,Center 为中心点。
type Result struct {
	X, Y, Width, Height int
	Label               string
	Score               float64
	CenterX, CenterY    int
}

// Yolo 是一个已加载的检测器实例。
type Yolo struct {
	labels    []string
	conf, nms float32
	loaded    bool
}

// New 加载 ncnn 模型。labelsPath 可空(空则用内置 COCO80)。targetSize 一般 640。
func New(paramPath, binPath, labelsPath string, targetSize int, conf, nms float32) (*Yolo, error) {
	var r0 *Yolo
	var r1 error
	return r0, r1
}

// DetectRGB 对 RGB 缓冲(w*h*3)做检测。
func (y *Yolo) DetectRGB(rgb []byte, w, h int) []Result { var r0 []Result; return r0 }

// Close 释放模型。
func (y *Yolo) Close() {}

// COCO 80 类(与 yolov8n 预训练模型一致)。
var cocoLabels = []string{
	"person", "bicycle", "car", "motorcycle", "airplane", "bus", "train", "truck", "boat", "traffic light",
	"fire hydrant", "stop sign", "parking meter", "bench", "bird", "cat", "dog", "horse", "sheep", "cow",
	"elephant", "bear", "zebra", "giraffe", "backpack", "umbrella", "handbag", "tie", "suitcase", "frisbee",
	"skis", "snowboard", "sports ball", "kite", "baseball bat", "baseball glove", "skateboard", "surfboard",
	"tennis racket", "bottle", "wine glass", "cup", "fork", "knife", "spoon", "bowl", "banana", "apple",
	"sandwich", "orange", "broccoli", "carrot", "hot dog", "pizza", "donut", "cake", "chair", "couch",
	"potted plant", "bed", "dining table", "toilet", "tv", "laptop", "mouse", "remote", "keyboard", "cell phone",
	"microwave", "oven", "toaster", "sink", "refrigerator", "book", "clock", "vase", "scissors", "teddy bear",
	"hair drier", "toothbrush",
}
