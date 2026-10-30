// Package https 设备端 HTTP 客户端(对标 AutoGo https 包)。纯 Go net/http,无 cgo。
// 用途:脚本/自动化在设备侧直接拉取或上报(与服务端 HTTP 无关)。
package https

// Get 发 GET,返回 (状态码, 响应体, 错误)。
func Get(url string, timeoutSec int) (int, []byte, error) {
	var r0 int
	var r1 []byte
	var r2 error
	return r0, r1, r2
}

// Download GET 并【流式】写入文件,返回 (状态码, 写入字节数, 错误)。
//
// 为什么单独一个函数而不是 Get + 落盘:
//   - 二进制不能走 Get —— 调用方会把 []byte 转成 string 经 JSON 回传,UTF-8 编码会把数据毁掉;
//   - 流式写盘不把整个响应读进内存,图片/视频动辄几十 MB,全读进来顶高 RSS,
//     非 root 的 agent 本来就容易被系统低内存杀手盯上。
func Download(url, path string, timeoutSec int) (int, int64, error) {
	var r0 int
	var r1 int64
	var r2 error
	return r0, r1, r2
}

// Post 发 POST(自定义 body + 头),返回 (状态码, 响应体, 错误)。headers 可空。
func Post(url string, data []byte, headers map[string]string, timeoutSec int) (int, []byte, error) {
	var r0 int
	var r1 []byte
	var r2 error
	return r0, r1, r2
}

// PostMultipart 以 multipart/form-data 上传单个文件(字段名 "file"),返回 (状态码, 响应体, 错误)。
func PostMultipart(url, fileName string, fileData []byte, timeoutSec int) (int, []byte, error) {
	var r0 int
	var r1 []byte
	var r2 error
	return r0, r1, r2
}
