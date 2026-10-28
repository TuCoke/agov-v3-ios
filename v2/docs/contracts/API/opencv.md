# opencv - 图像处理
---
提供基于 OpenCV 的图像处理功能。由于 OpenCV 方法数量太多，剩余的方法全部参照 [官方文档](https://docs.opencv.org/4.10.0/)

## FindImage
<hr style="margin: 0;">

在指定区域内查找匹配的图片模板。返回找到的图片左上角坐标，如果未找到则返回 (-1, -1)。

- `x1`, `y1` {int}: 区域左上角的坐标。
- `x2`, `y2` {int}: 区域右下角的坐标。当 `x2` 或 `y2` 为 0 时，表示使用图像的最大宽度或高度。
- `template` {*[]byte}: 模板图片的字节数组指针，表示要在区域内查找的图片。
- `isGray` {bool}: 是否将图像转换为灰度图进行匹配。
- `isTransparent` {bool}: 是否按透明图处理。为 `true` 时，模板左上角第一个像素的 RGB 颜色会被当作透明色，匹配时忽略模板中所有同色像素。
- `sim` {float32}: 相似度阈值，取值范围为 0.1 到 1.0，值越高表示匹配要求越精确。
- `displayId` {int}: 屏幕ID。

说明：

- `isTransparent` 为 `false` 时，按普通图片匹配，不生成遮罩。
- `isTransparent` 为 `true` 时，按透明图片匹配，透明色由模板左上角像素决定。

```go
x, y := opencv.FindImage(0, 0, 1920, 1080, &templateBytes, false, false, 0.8, 0)
if x != -1 && y != -1 {
    fmt.Printf("模板匹配成功，坐标为: (%d, %d)\n", x, y)
} else {
    fmt.Println("未找到匹配的模板。")
}
```

## FindImageFromImage
<hr style="margin: 0;">

在给定图像中查找匹配的图片模板。参数含义与 `FindImage` 相同，但 `img` 直接作为待匹配图像，不会进行屏幕截图。

- `img` {*image.NRGBA}: 待匹配图像。
- `template` {*[]byte}: 模板图片的字节数组指针。
- `isGray` {bool}: 是否将图像转换为灰度图进行匹配。
- `isTransparent` {bool}: 是否按透明图处理。为 `true` 时，模板左上角第一个像素的 RGB 颜色会被当作透明色。
- `sim` {float32}: 相似度阈值，取值范围为 0.1 到 1.0。

```go
x, y := opencv.FindImageFromImage(img, &templateBytes, false, false, 0.8)
```

## FindImageAll
<hr style="margin: 0;">

在指定区域内查找匹配的图片模板，返回所有符合条件的坐标。

- `x1`, `y1` {int}: 区域左上角的坐标。
- `x2`, `y2` {int}: 区域右下角的坐标。当 `x2` 或 `y2` 为 0 时，表示使用图像的最大宽度或高度。
- `template` {*[]byte}: 模板图片的字节数组指针，表示要在区域内查找的图片。
- `isGray` {bool}: 是否将图像转换为灰度图进行匹配。
- `isTransparent` {bool}: 是否按透明图处理。为 `true` 时，模板左上角第一个像素的 RGB 颜色会被当作透明色。
- `sim` {float32}: 相似度阈值，取值范围为 0.1 到 1.0，值越高表示匹配要求越精确。
- `displayId` {int}: 屏幕ID。

```go
points := opencv.FindImageAll(0, 0, 1920, 1080, &templateBytes, false, false, 0.8, 0)
```
