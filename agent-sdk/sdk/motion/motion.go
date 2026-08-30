// Package motion —— 操作手机:触控与按键。坐标归一化 0..1。
// 纯 Go 壳子:只声明能调什么;真身在 libagov.so,由 agov build 时链接。
// 桌面 go build/vet 走这里(空操作),真机由 agov build 换绑定后调 .so。
package motion

const (
	KeyBack  = 4
	KeyHome  = 3
	KeyMenu  = 82
	KeyEnter = 66
)

func Init()                                  {}
func Tap(x, y float64)                        {}
func Swipe(x1, y1, x2, y2 float64, durMs int) {}
func Key(code int)                            {}
func Back()                                   { Key(KeyBack) }
func Home()                                   { Key(KeyHome) }
