# 可选识别验收夹具

不放夹具时，sdk_checks.go会明确SKIP，不把模型加载当作识别通过。

OCR：放 `ocr.png` 和 UTF-8 `ocr-expected.txt`，后者写图片中应识别到的文字。
脚本会分别调用PPOCR v2/v5真实推理并检查包含该文字。

YOLO：放好你们模型与检测图片，再添加 `yolo.json`：

```json
{
 "Version":"v8",
 "Param":"resources/sdk-tests/model.param",
 "Bin":"resources/sdk-tests/model.bin",
 "Labels":"resources/sdk-tests/labels.txt",
 "Image":"resources/sdk-tests/detect.png",
 "ExpectedLabel":"person"
}
```

需要实际输出期望标签才PASS。标签值、模型版本和文件须与你们模型一致。
