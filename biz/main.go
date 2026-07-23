// biz —— 验证识别类 MCP 工具(整屏OCR / YOLO)是否经 MCP 可用。
package main

import "log"

func main() {
	设备 := Connect("phone")

	log.Println("== 整屏 OCR ==")
	设备.整屏识字() // ocr:返回屏上所有文字块

	log.Println("== YOLO 目标检测 ==")
	设备.目标检测() // yolo:返回 COCO 目标框

	log.Println("✔ 识别 MCP 工具验证完成")
}
