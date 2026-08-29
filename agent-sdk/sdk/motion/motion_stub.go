//go:build !android

package motion

func Init()                                   {}
func Tap(x, y float64)                         {}
func Swipe(x1, y1, x2, y2 float64, durMs int)  {}
func Key(code int)                             {}
func Back()                                    {}
func Home()                                    {}
