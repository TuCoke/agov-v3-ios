package https

// Get 发送GET请求并返回响应状态码和数据。
//
// 参数：
//   - url：请求的URL
//   - timeout：请求的超时时间（毫秒），如果为0则不设置超时
func Get(url string, timeout int) (r0 int, r1 []byte) { return }

// PostMultipart 发送带有文件的POST请求（multipart/form-data格式）并返回响应状态码和数据。
//
// 参数：
//   - url：请求的URL
//   - fileName：文件名
//   - fileData：文件数据（字节数组）
//   - timeout：请求的超时时间（毫秒），如果为0则不设置超时
func PostMultipart(url string, fileName string, fileData []byte, timeout int) (r0 int, r1 []byte) {
	return
}

// Post 发送POST请求并返回响应状态码和数据。支持自定义请求头和请求体，适用于发送JSON、XML等格式的数据。
//
// 参数：
//   - url：请求的URL
//   - data：请求体数据（如JSON序列化后的字节数组）
//   - headers：自定义请求头，如果为nil或未设置Content-Type，默认使用application/json
//   - timeout：请求的超时时间（毫秒），如果为0则不设置超时
func Post(url string, data []byte, headers map[string]string, timeout int) (r0 int, r1 []byte) {
	return
}
