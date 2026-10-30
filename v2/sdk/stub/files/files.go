// Package files 文件系统操作(对标 AutoGo files 包)。agent 以 shell/root 跑,有 fs 权限;纯 Go(os/io),无 cgo。
package files

// Exists 路径是否存在(文件或目录)。
func Exists(path string) bool { var r0 bool; return r0 }

// IsFile 是否存在且为普通文件。
func IsFile(path string) bool { var r0 bool; return r0 }

// IsDir 是否存在且为目录。
func IsDir(path string) bool { var r0 bool; return r0 }

// EnsureDir 确保目录存在(含多级父目录)。
func EnsureDir(path string) error { var r0 error; return r0 }

// Read 读文本。
func Read(path string) (string, error) { var r0 string; var r1 error; return r0, r1 }

// ReadBytes 读原始字节。
func ReadBytes(path string) ([]byte, error) { var r0 []byte; var r1 error; return r0, r1 }

// Write 覆盖写文本(自动建父目录)。
func Write(path, text string) error { var r0 error; return r0 }

// WriteBytes 覆盖写字节(自动建父目录)。
func WriteBytes(path string, data []byte) error { var r0 error; return r0 }

// Append 追加文本(文件不存在则建)。
func Append(path, text string) error { var r0 error; return r0 }

// Copy 复制文件(覆盖目标;自动建目标父目录)。
func Copy(from, to string) error { var r0 error; return r0 }

// Move 移动/重命名(跨设备时退化为 复制+删源)。
func Move(from, to string) error { var r0 error; return r0 }

// 跨挂载点 rename 失败:复制后删源

// Rename 同目录改名。
func Rename(path, newName string) error { var r0 error; return r0 }

// Remove 删文件/空目录;目录非空用 RemoveAll。
func Remove(path string) error { var r0 error; return r0 }

// ClearDir 清空目录里的【文件】,保留目录本身、不递归、不碰子目录,返回删除数量。
//
// 为什么不是 RemoveAll 再 MkdirAll:目录被删掉重建后,媒体库里那个相册
// (bucket)会跟着消失,相册下拉里就没有这一项了 —— 后面「切到 flowImage」
// 直接失败。保留目录、只清文件,相册项就还在。
//
// 为什么必须有这个能力:图片是按【位置】勾选的,目录里混着上次剩下的图,
// 位置就全错。真机上因此发出过一张陌生的截图。
func ClearDir(path string) (int, error) { var r0 int; var r1 error; return r0, r1 }

// 目录不存在就建一个:调用方的意图是"确保这里干净",
// 报错反而要让上层再判一次"是不是因为不存在"。

// GetName 文件名(含扩展名)。
func GetName(path string) string { var r0 string; return r0 }

// GetNameWithoutExtension 文件名(不含扩展名)。
func GetNameWithoutExtension(path string) string { var r0 string; return r0 }

// GetExtension 扩展名(不含点,小写)。
func GetExtension(path string) string { var r0 string; return r0 }

// GetMd5 文件内容 MD5(十六进制小写)。
func GetMd5(path string) (string, error) { var r0 string; var r1 error; return r0, r1 }

// Entry 目录项。
type Entry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
}

// ListDir 列目录(仅一级)。
func ListDir(path string) ([]Entry, error) { var r0 []Entry; var r1 error; return r0, r1 }
