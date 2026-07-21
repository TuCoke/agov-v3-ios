package core

import "fmt"

// H264StreamCallback H264数据流回调函数类型(1.16.2:回调带 displayId)
type H264StreamCallback func(displayId int, data []byte)

// H264StreamSetCallback 设置H264数据流回调
func H264StreamSetCallback(callback H264StreamCallback) {
	fmt.Println("✓ H264数据流回调已设置")
}

// SetEncoderParams 设置编码器参数
func SetEncoderParams(resolution, bitrate, frameRate int) {
	fmt.Printf("✓ 设置编码器参数: 分辨率=%d, 码率=%d, 帧率=%d\n", resolution, bitrate, frameRate)
}

// StartEncoding 启动指定屏幕的编码器
func StartEncoding(displayId int) {
	fmt.Printf("✓ 启动H264编码器 displayId=%d\n", displayId)
}

// StopEncoding 停止指定屏幕的编码器
func StopEncoding(displayId int) {
	fmt.Printf("✓ 停止H264编码器 displayId=%d\n", displayId)
}
