package images

import (
	"github.com/Dasongzi1366/AutoGo/resource"
	"image"
)

type Point struct {
	X int
	Y int
}

// SetCallback 设置一个新图像数据到达的回调。
//
// 参数：
//   - callback: 当新图像数据到达时调用的函数。
//     若传入 nil，则会移除当前设置的回调。
//
// 注意事项：
//   - 回调函数应避免执行耗时操作，否则可能导致后续图像数据处理延迟。
//   - 回调函数内部如需进行耗时操作（如文件写入或网络请求），
//     建议启动新的 goroutine 处理，避免阻塞回调执行。
func SetCallback(callback func(img *image.NRGBA, displayId int)) {

}

// CaptureScreen 截取屏幕的指定区域。
//
// 参数：
// - x1, y1: 区域的左上角坐标。
// - x2, y2: 区域的右下角坐标，当 x2 或 y2 为 0 时，表示使用屏幕的最大宽度或高度。
// - displayId: 屏幕ID。
//
// 返回值：
// - *image.NRGBA: 返回截取区域的 image.NRGBA 指针。
func CaptureScreen(x1, y1, x2, y2, displayId int) *image.NRGBA {
	return nil
}

// Pixel 获取指定坐标点的颜色值。
//
// 参数：
// - x, y: 坐标点的位置。
// - displayId: 屏幕ID。
//
// 返回值：
// - string: 表示颜色值的 "RRGGBB" 格式字符串。
func Pixel(x, y, displayId int) string {
	return ""
}

// CmpColor 比较指定坐标点 (x, y) 的颜色。
//
// 参数：
// - x, y: 坐标点的位置。
// - colorStr: 颜色字符串，格式如 "FFFFFF|CCCCCC-101010"。每种颜色用 "|" 分割。
// - sim: 相似度，取值范围 0.1-1.0。
// - displayId: 屏幕ID。
//
// 返回值：
// - bool: true 表示颜色匹配，false 表示颜色不匹配。
func CmpColor(x, y int, colorStr string, sim float32, displayId int) bool {
	return false
}

// FindColor 在指定区域内查找目标颜色。
//
// 参数：
//   - x1, y1: 区域左上角的坐标。
//   - x2, y2: 区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - colorStr: 颜色格式串，例如 "FFFFFF|CCCCCC-101010"。其中 "|" 分割不同的颜色，"-" 后表示颜色的偏移值（即允许的误差范围）。
//   - sim: 相似度，取值范围 0.1-1.0，值越高表示颜色要求越精确。
//   - dir: 查找方向，取值如下：
//     0 - 从左到右，从上到下
//     1 - 从右到左，从上到下
//     2 - 从左到右，从下到上
//     3 - 从右到左，从下到上
//
// - displayId: 屏幕ID。
//
// 返回值：
//   - (int, int): 返回找到颜色的坐标，如果未找到则返回 (-1, -1)。
func FindColor(x1, y1, x2, y2 int, colorStr string, sim float32, dir, displayId int) (int, int) {
	return 0, 0
}

// GetColorCountInRegion 计算指定区域内符合颜色条件的像素数量。
//
// 参数：
//   - x1, y1: 区域左上角的坐标。
//   - x2, y2: 区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//
// - color: 要查找的颜色字符串，格式为 #RGB，例如: "FFFFFF|CCCCCC-101010"。
//   - sim: 相似度，取值范围 0.1-1.0，值越高表示颜色要求越精确。
//
// - displayId: 屏幕ID。
//
// 返回值：
// - 返回符合条件的颜色像素数量，如果未找到符合条件的像素，则返回 0。
func GetColorCountInRegion(x1, y1, x2, y2 int, colorStr string, sim float32, displayId int) int {
	return 0
}

// DetectsMultiColors 根据指定的颜色串信息在屏幕进行多点颜色比对(多点比色)。
//
// 参数：
//   - colors: 颜色模板字符串，例如 "369,1220,ffab2d-101010,370,1221,24b1ff-101010,380,390,907efd-101010"。
//     该格式中，每三个一组依次为坐标点的 x 坐标、y 坐标以及对应的颜色值。
//   - sim: 相似度，取值范围 0.1-1.0，值越高表示颜色要求越精确。
//
// - displayId: 屏幕ID。
//
// 返回值：
//   - bool: true 表示比对成功，false 表示比对失败。
func DetectsMultiColors(colors string, sim float32, displayId int) bool {
	return false
}

// DetectsMultiColorsFromResource 使用资源中的点阵参数进行多点比色。
//
// 参数：
//   - name: compare-colors.txt 中等号左侧的资源名称。
//
// 返回值：
//   - bool: 所有点符合颜色要求时返回 true；资源缺失、记录无效或不匹配时返回 false。
//
// 颜色坐标和相似度使用保存的资源参数，匹配逻辑与 DetectsMultiColors 一致。
// 屏幕 ID 同样使用资源参数。
func DetectsMultiColorsFromResource(name string) bool {
	entry, ok := resource.CompareColors(name)
	if !ok {
		return false
	}
	return DetectsMultiColors(entry.Colors, entry.Sim, entry.DisplayID)
}

// FindMultiColors 在指定区域内查找匹配的多点颜色序列(多点找色)。
//
// 参数：
//   - x1, y1: 区域左上角的坐标。
//   - x2, y2: 区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - colors: 颜色模板字符串，例如 "ffccff-151515,635,978,ffab2d-101010,6,29,24b1ff-101010,68,35,907efd-101010"。
//     该格式中，第一个颜色为参考颜色，其后由偏移坐标和颜色组成，偏移量和颜色成对出现。
//     例如，"635,978,ffab2d-101010" 表示在参考点偏移 (635,978) 处，查找颜色 ffab2d，允许误差为 101010。
//   - sim: 相似度，取值范围 0.1-1.0，值越高表示颜色要求越精确。
//   - dir: 查找方向，取值如下：
//     0 - 从左到右，从上到下
//     1 - 从右到左，从上到下
//     2 - 从左到右，从下到上
//     3 - 从右到左，从下到上
//
// - displayId: 屏幕ID。
//
// 返回值：
//   - (int, int): 返回匹配的首个颜色点的屏幕坐标。如果未找到匹配的颜色序列，则返回 (-1, -1)。
func FindMultiColors(x1, y1, x2, y2 int, colors string, sim float32, dir, displayId int) (int, int) {
	return 0, 0
}

// FindMultiColorsFromResource 使用资源中的点阵参数进行多点找色。
//
// 参数：
//   - name: find-colors.txt 中等号左侧的资源名称。
//
// 返回值：
//   - (int, int): 找到的第一个基准点坐标；资源缺失、记录无效或未找到时返回 (-1, -1)。
//
// 查找范围、颜色序列、相似度和方向均使用保存的资源参数，匹配逻辑与 FindMultiColors 一致。
// 屏幕 ID 同样使用资源参数。
func FindMultiColorsFromResource(name string) (int, int) {
	entry, ok := resource.FindColors(name)
	if !ok {
		return -1, -1
	}
	return FindMultiColors(entry.X1, entry.Y1, entry.X2, entry.Y2, entry.Colors, entry.Sim, entry.Dir, entry.DisplayID)
}

// FindMultiColorsAll 在指定区域内查找匹配的多点颜色序列并返回所有符合条件的坐标。
//
// 参数：
//   - x1, y1: 区域左上角的坐标。
//   - x2, y2: 区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - colors: 颜色模板字符串，例如 "ffccff-151515,635,978,ffab2d-101010,6,29,24b1ff-101010,68,35,907efd-101010"。
//     该格式中，第一个颜色为参考颜色，其后由偏移坐标和颜色组成，偏移量和颜色成对出现。
//     例如，"635,978,ffab2d-101010" 表示在参考点偏移 (635,978) 处，查找颜色 ffab2d，允许误差为 101010。
//   - sim: 相似度，取值范围 0.1-1.0，值越高表示颜色要求越精确。
//   - dir: 查找方向，取值如下：
//     0 - 从左到右，从上到下
//     1 - 从右到左，从上到下
//     2 - 从左到右，从下到上
//     3 - 从右到左，从下到上
//
// - displayId: 屏幕ID。
//
// 返回值：
//   - (int, int): 返回匹配的首个颜色点的屏幕坐标。如果未找到匹配的颜色序列，则返回 (-1, -1)。
func FindMultiColorsAll(x1, y1, x2, y2 int, colors string, sim float32, dir, displayId int) []Point {
	return nil
}

// ReadFromPath 读取在路径path的图片文件并返回一个Image对象。
// 如果文件不存在或者文件无法解码则返回nil。
//
// 参数:
// - path: 要读取的图片文件路径。
//
// 返回值:
// - 成功时返回指向image.NRGBA对象的指针，否则返回nil。
func ReadFromPath(path string) *image.NRGBA {
	return nil
}

// ReadFromBase64 解码Base64数据并返回解码后的图片Image对象。
// 如果base64无法解码则返回nil。
//
// 参数:
// - base64Str: 要解码的Base64字符串。
//
// 返回值:
// - 成功时返回指向image.NRGBA对象的指针，否则返回nil。
func ReadFromBase64(base64Str string) *image.NRGBA {
	return nil
}

// ReadFromBytes 解码字节数组并返回解码后的图片Image对象。
// 如果字节数组无法解码则返回nil。
//
// 参数:
// - data: 要解码的字节数组。
//
// 返回值:
// - 成功时返回指向image.NRGBA对象的指针，否则返回nil。
func ReadFromBytes(data []byte) *image.NRGBA {
	return nil
}

// Save 把图片image保存到path中。
// 如果文件不存在会被创建；文件存在会被覆盖。
//
// 参数:
// - img: 要保存的image.NRGBA对象。
// - path: 保存图片的文件路径。
// - quality: 保存图片的质量。
//
// 返回值:
// - 成功时返回true，否则返回false。
func Save(img *image.NRGBA, path string, quality int) bool {
	return false
}

// EncodeToBase64 把Image对象编码为Base64数据并返回。
//
// 参数:
// - img: 要编码的image.NRGBA对象。
// - fromat: 编码的图片格式（如"png", "jpg"等）。
// - quality: 编码的图片质量。
//
// 返回值:
// - 编码后的Base64字符串。
func EncodeToBase64(img *image.NRGBA, fromat string, quality int) string {
	return ""
}

// EncodeToBytes 把图片编码为字节数组并返回。
//
// 参数:
// - img: 要编码的image.NRGBA对象。
// - fromat: 编码的图片格式（如"png", "jpg"等）。
// - quality: 编码的图片质量。
//
// 返回值:
// - 编码后的字节数组。

func EncodeToBytes(img *image.NRGBA, fromat string, quality int) []byte {
	return nil
}

// ToNrgba 把image.Image对象转为image.NRGBA
//
// 参数:
// - img: 要转换的image.Image对象。
//
// 返回值:
// - image.NRGBA对象。
func ToNrgba(img image.Image) *image.NRGBA {
	return nil
}

// Clip 从图片img的位置(x1, y1)处剪切至(x2, y2)区域，并返回该剪切区域的新图片。
//
// 参数:
// - img: 要剪切的image.NRGBA对象。
// - x1, y1: 剪切区域的左上角坐标。
// - x2, y2: 剪切区域的右下角坐标。为0时默认使用图片最大宽高
//
// 返回值:
// - 剪切后的image.NRGBA对象。

func Clip(img *image.NRGBA, x1, y1, x2, y2 int) *image.NRGBA {
	return nil
}

// Resize 调整图片大小，并返回调整后的图片。
//
// 参数:
// - img: 要调整大小的image.NRGBA对象。
// - width: 调整后的宽度。
// - height: 调整后的高度。
//
// 返回值:
// - 调整大小后的image.NRGBA对象。
func Resize(img *image.NRGBA, width, height int) *image.NRGBA {
	return nil
}

// Rotate 将图片顺时针旋转degree度，返回旋转后的图片对象。
//
// 参数:
// - img: 要旋转的image.NRGBA对象。
// - degree: 顺时针旋转的角度。
//
// 返回值:
// - 旋转后的image.NRGBA对象。
func Rotate(img *image.NRGBA, degree int) *image.NRGBA {
	return nil
}

// Grayscale 将图片灰度化，并返回灰度化后的图片。
//
// 参数:
// - img: 要灰度化的image.NRGBA对象。
//
// 返回值:
// - 灰度化后的image.Gray对象。
func Grayscale(img *image.NRGBA) *image.Gray {
	return nil
}

// ApplyThreshold 将图片阈值化，并返回处理后的图像。
//
// 参数:
// - img: 要处理的image.NRGBA对象。
// - threshold: 阈值。
// - maxVal: 阈值化后的最大值。
// - typ: 阈值化类型（如"BINARY", "BINARY_INV", "TRUNC", "TOZERO", "TOZERO_INV"）。
//
// 返回值:
// - 阈值化处理后的image.Gray对象。
func ApplyThreshold(img *image.NRGBA, threshold, maxVal int, typ string) *image.Gray {
	return nil
}

// ApplyAdaptiveThreshold 将图像进行自适应阈值化处理，并返回处理后的图像。
//
// 参数:
// - img: 要处理的image.NRGBA对象。
// - maxValue: 阈值化后的最大值。
// - adaptiveMethod: 自适应方法（如"MEAN_C", "GAUSSIAN_C"）。
// - thresholdType: 阈值化类型（如"BINARY", "BINARY_INV"）。
// - blockSize: 计算阈值的区域大小。
// - C: 常数值，用于调整计算出的阈值。
//
// 返回值:
// - 自适应阈值化处理后的image.Gray对象。
func ApplyAdaptiveThreshold(img *image.NRGBA, maxValue float64, adaptiveMethod string, thresholdType string, blockSize int, C float64) *image.Gray {
	return nil
}

// ApplyBinarization 将图像进行二值化处理，颜色值大于threshold的变成255，否则变成0。
//
// 参数:
// - img: 要处理的image.NRGBA对象。
// - threshold: 阈值。
//
// 返回值:
// - 二值化处理后的image.Gray对象。
func ApplyBinarization(img *image.NRGBA, threshold int) *image.Gray {
	return nil
}

// FindImage 在指定区域内查找匹配的图片模板，支持透明图像处理。
//
// 参数：
//   - x1, y1: 区域左上角的坐标。
//   - x2, y2: 区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - template: 模板图片的字节数组指针，表示要在区域内查找的图片。
//   - isGray: 布尔值，指示是否将图像转换为灰度图进行匹配，提升匹配速度和鲁棒性。
//   - isTransparent: 是否按透明图处理。为 true 时，模板左上角第一个像素的 RGB 颜色会被当作透明色。
//   - sim: 相似度阈值，取值范围为 0.1 到 1.0，值越高表示匹配要求越精确。
//
// 返回值：
//   - (int, int): 返回找到的图片左上角坐标。如果未找到则返回 (-1, -1)。
//
// 透明图说明：
//   - isTransparent 为 false 时，按普通图片匹配，不生成遮罩。
//   - isTransparent 为 true 时，按透明图片匹配，忽略模板中与左上角像素同 RGB 的区域。
func FindImage(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId int) (int, int) {
	return 0, 0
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
//   - displayId: 屏幕 ID，0 表示主屏幕。
//
// 返回值：
//   - (int, int): 匹配位置的左上角坐标；资源缺失或未找到时返回 (-1, -1)。
//
// 图片字节在项目启动时预加载，调用时不重复读取文件或解压资源。
// 模板解码、灰度及透明色处理、匹配算法与 FindImage 一致。
func FindImageFromResource(x1, y1, x2, y2 int, name string, isGray, isTransparent bool, sim float32, displayId int) (int, int) {
	template := resource.Image(name)
	if template == nil {
		return -1, -1
	}
	return FindImage(x1, y1, x2, y2, template, isGray, isTransparent, sim, displayId)
}

// FindImageFromImage 在给定图像中查找匹配的图片模板。
//
// 参数含义与 FindImage 相同，但 img 直接作为待匹配图像，不会进行屏幕截图。
func FindImageFromImage(img *image.NRGBA, template *[]byte, isGray, isTransparent bool, sim float32) (int, int) {
	return 0, 0
}

// FindImageAll 在指定区域内查找匹配的图片模板，返回所有符合条件的坐标。
//
// 参数：
//   - x1, y1: 区域左上角的坐标。
//   - x2, y2: 区域右下角的坐标。当 x2 或 y2 为 0 时，表示使用图像的最大宽度或高度。
//   - template: 模板图片的字节数组指针，表示要在区域内查找的图片。
//   - isGray: 布尔值，指示是否将图像转换为灰度图进行匹配，提升匹配速度和鲁棒性。
//   - isTransparent: 是否按透明图处理。为 true 时，模板左上角第一个像素的 RGB 颜色会被当作透明色。
//   - sim: 相似度阈值，取值范围为 0.1 到 1.0，值越高表示匹配要求越精确。
//
// 返回值：
//   - []Point: 返回所有符合条件的坐标。
func FindImageAll(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId int) []Point {
	return nil
}

// The radix 2, 3, 4 and 5 arithmetic in match_butterflies.h is adapted to standalone C from modules/core/src/dxt.cpp (OpenCV 4.10.0). No OpenCV headers, object files or libraries are used.
// https://github.com/opencv/opencv/blob/4.10.0/modules/core/src/dxt.cpp
/*M///////////////////////////////////////////////////////////////////////////////////////
//
//  IMPORTANT: READ BEFORE DOWNLOADING, COPYING, INSTALLING OR USING.
//
//  By downloading, copying, installing or using the software you agree to this license.
//  If you do not agree to this license, do not download, install,
//  copy or use the software.
//
//
//                        Intel License Agreement
//                For Open Source Computer Vision Library
//
// Copyright (C) 2000, Intel Corporation, all rights reserved.
// Third party copyrights are property of their respective owners.
//
// Redistribution and use in source and binary forms, with or without modification,
// are permitted provided that the following conditions are met:
//
//   * Redistribution's of source code must retain the above copyright notice,
//     this list of conditions and the following disclaimer.
//
//   * Redistribution's in binary form must reproduce the above copyright notice,
//     this list of conditions and the following disclaimer in the documentation
//     and/or other materials provided with the distribution.
//
//   * The name of Intel Corporation may not be used to endorse or promote products
//     derived from this software without specific prior written permission.
//
// This software is provided by the copyright holders and contributors "as is" and
// any express or implied warranties, including, but not limited to, the implied
// warranties of merchantability and fitness for a particular purpose are disclaimed.
// In no event shall the Intel Corporation or contributors be liable for any direct,
// indirect, incidental, special, exemplary, or consequential damages
// (including, but not limited to, procurement of substitute goods or services;
// loss of use, data, or profits; or business interruption) however caused
// and on any theory of liability, whether in contract, strict liability,
// or tort (including negligence or otherwise) arising in any way out of
// the use of this software, even if advised of the possibility of such damage.
//
//M*/

/*
                                 Apache License
                           Version 2.0, January 2004
                        http://www.apache.org/licenses/

   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION

   1. Definitions.

      "License" shall mean the terms and conditions for use, reproduction,
      and distribution as defined by Sections 1 through 9 of this document.

      "Licensor" shall mean the copyright owner or entity authorized by
      the copyright owner that is granting the License.

      "Legal Entity" shall mean the union of the acting entity and all
      other entities that control, are controlled by, or are under common
      control with that entity. For the purposes of this definition,
      "control" means (i) the power, direct or indirect, to cause the
      direction or management of such entity, whether by contract or
      otherwise, or (ii) ownership of fifty percent (50%) or more of the
      outstanding shares, or (iii) beneficial ownership of such entity.

      "You" (or "Your") shall mean an individual or Legal Entity
      exercising permissions granted by this License.

      "Source" form shall mean the preferred form for making modifications,
      including but not limited to software source code, documentation
      source, and configuration files.

      "Object" form shall mean any form resulting from mechanical
      transformation or translation of a Source form, including but
      not limited to compiled object code, generated documentation,
      and conversions to other media types.

      "Work" shall mean the work of authorship, whether in Source or
      Object form, made available under the License, as indicated by a
      copyright notice that is included in or attached to the work
      (an example is provided in the Appendix below).

      "Derivative Works" shall mean any work, whether in Source or Object
      form, that is based on (or derived from) the Work and for which the
      editorial revisions, annotations, elaborations, or other modifications
      represent, as a whole, an original work of authorship. For the purposes
      of this License, Derivative Works shall not include works that remain
      separable from, or merely link (or bind by name) to the interfaces of,
      the Work and Derivative Works thereof.

      "Contribution" shall mean any work of authorship, including
      the original version of the Work and any modifications or additions
      to that Work or Derivative Works thereof, that is intentionally
      submitted to Licensor for inclusion in the Work by the copyright owner
      or by an individual or Legal Entity authorized to submit on behalf of
      the copyright owner. For the purposes of this definition, "submitted"
      means any form of electronic, verbal, or written communication sent
      to the Licensor or its representatives, including but not limited to
      communication on electronic mailing lists, source code control systems,
      and issue tracking systems that are managed by, or on behalf of, the
      Licensor for the purpose of discussing and improving the Work, but
      excluding communication that is conspicuously marked or otherwise
      designated in writing by the copyright owner as "Not a Contribution."

      "Contributor" shall mean Licensor and any individual or Legal Entity
      on behalf of whom a Contribution has been received by Licensor and
      subsequently incorporated within the Work.

   2. Grant of Copyright License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      copyright license to reproduce, prepare Derivative Works of,
      publicly display, publicly perform, sublicense, and distribute the
      Work and such Derivative Works in Source or Object form.

   3. Grant of Patent License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      (except as stated in this section) patent license to make, have made,
      use, offer to sell, sell, import, and otherwise transfer the Work,
      where such license applies only to those patent claims licensable
      by such Contributor that are necessarily infringed by their
      Contribution(s) alone or by combination of their Contribution(s)
      with the Work to which such Contribution(s) was submitted. If You
      institute patent litigation against any entity (including a
      cross-claim or counterclaim in a lawsuit) alleging that the Work
      or a Contribution incorporated within the Work constitutes direct
      or contributory patent infringement, then any patent licenses
      granted to You under this License for that Work shall terminate
      as of the date such litigation is filed.

   4. Redistribution. You may reproduce and distribute copies of the
      Work or Derivative Works thereof in any medium, with or without
      modifications, and in Source or Object form, provided that You
      meet the following conditions:

      (a) You must give any other recipients of the Work or
          Derivative Works a copy of this License; and

      (b) You must cause any modified files to carry prominent notices
          stating that You changed the files; and

      (c) You must retain, in the Source form of any Derivative Works
          that You distribute, all copyright, patent, trademark, and
          attribution notices from the Source form of the Work,
          excluding those notices that do not pertain to any part of
          the Derivative Works; and

      (d) If the Work includes a "NOTICE" text file as part of its
          distribution, then any Derivative Works that You distribute must
          include a readable copy of the attribution notices contained
          within such NOTICE file, excluding those notices that do not
          pertain to any part of the Derivative Works, in at least one
          of the following places: within a NOTICE text file distributed
          as part of the Derivative Works; within the Source form or
          documentation, if provided along with the Derivative Works; or,
          within a display generated by the Derivative Works, if and
          wherever such third-party notices normally appear. The contents
          of the NOTICE file are for informational purposes only and
          do not modify the License. You may add Your own attribution
          notices within Derivative Works that You distribute, alongside
          or as an addendum to the NOTICE text from the Work, provided
          that such additional attribution notices cannot be construed
          as modifying the License.

      You may add Your own copyright statement to Your modifications and
      may provide additional or different license terms and conditions
      for use, reproduction, or distribution of Your modifications, or
      for any such Derivative Works as a whole, provided Your use,
      reproduction, and distribution of the Work otherwise complies with
      the conditions stated in this License.

   5. Submission of Contributions. Unless You explicitly state otherwise,
      any Contribution intentionally submitted for inclusion in the Work
      by You to the Licensor shall be under the terms and conditions of
      this License, without any additional terms or conditions.
      Notwithstanding the above, nothing herein shall supersede or modify
      the terms of any separate license agreement you may have executed
      with Licensor regarding such Contributions.

   6. Trademarks. This License does not grant permission to use the trade
      names, trademarks, service marks, or product names of the Licensor,
      except as required for reasonable and customary use in describing the
      origin of the Work and reproducing the content of the NOTICE file.

   7. Disclaimer of Warranty. Unless required by applicable law or
      agreed to in writing, Licensor provides the Work (and each
      Contributor provides its Contributions) on an "AS IS" BASIS,
      WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
      implied, including, without limitation, any warranties or conditions
      of TITLE, NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A
      PARTICULAR PURPOSE. You are solely responsible for determining the
      appropriateness of using or redistributing the Work and assume any
      risks associated with Your exercise of permissions under this License.

   8. Limitation of Liability. In no event and under no legal theory,
      whether in tort (including negligence), contract, or otherwise,
      unless required by applicable law (such as deliberate and grossly
      negligent acts) or agreed to in writing, shall any Contributor be
      liable to You for damages, including any direct, indirect, special,
      incidental, or consequential damages of any character arising as a
      result of this License or out of the use or inability to use the
      Work (including but not limited to damages for loss of goodwill,
      work stoppage, computer failure or malfunction, or any and all
      other commercial damages or losses), even if such Contributor
      has been advised of the possibility of such damages.

   9. Accepting Warranty or Additional Liability. While redistributing
      the Work or Derivative Works thereof, You may choose to offer,
      and charge a fee for, acceptance of support, warranty, indemnity,
      or other liability obligations and/or rights consistent with this
      License. However, in accepting such obligations, You may act only
      on Your own behalf and on Your sole responsibility, not on behalf
      of any other Contributor, and only if You agree to indemnify,
      defend, and hold each Contributor harmless for any liability
      incurred by, or claims asserted against, such Contributor by reason
      of your accepting any such warranty or additional liability.

   END OF TERMS AND CONDITIONS

   APPENDIX: How to apply the Apache License to your work.

      To apply the Apache License to your work, attach the following
      boilerplate notice, with the fields enclosed by brackets "[]"
      replaced with your own identifying information. (Don't include
      the brackets!)  The text should be enclosed in the appropriate
      comment syntax for the file format. We also recommend that a
      file or class name and description of purpose be included on the
      same "printed page" as the copyright notice for easier
      identification within third-party archives.

   Copyright [yyyy] [name of copyright owner]

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/
