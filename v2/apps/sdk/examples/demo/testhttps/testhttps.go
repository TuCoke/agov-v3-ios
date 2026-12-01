// Package testhttps 测试 https 包(网络请求,纯 Go 标准库)。
// 依赖模拟器能联网;取不到网时如实记为该环境不可用,不算代码失败。
package testhttps

import (
	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/https"
	"gomaton.dev/sdk/utils"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("https —— 网络请求")

	const url = "http://www.gstatic.com/generate_204"
	code, body, err := https.GetWithError(url, 8)
	if err != nil {
		tk.N("Get 失败(可能无网/被代理拦): %v", err)
	} else {
		tk.V("Get 状态码", utils.Sprintf("%d (body %d 字节)", code, len(body)))
	}

	// 下载到设备文件
	dst := "/data/local/tmp/agov-dl.bin"
	dc, n, derr := https.Download("http://www.gstatic.com/generate_204", dst, 8)
	if derr != nil {
		tk.N("Download 失败: %v", derr)
	} else {
		tk.V("Download", utils.Sprintf("status=%d size=%d", dc, n))
		_ = files.RemoveWithError(dst)
	}

	tk.N("Post/PostMultipart 需要接收端,跳过(签名已在文档)")
}
