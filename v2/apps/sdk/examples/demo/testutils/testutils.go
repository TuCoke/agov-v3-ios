// Package testutils 测试 utils 包(纯 Go 小工具,不依赖设备)。
package testutils

import (
	"gomaton.dev/sdk/utils"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("utils —— 纯 Go 小工具")

	tk.V("Random(1,100)", utils.Random(1, 100))
	tk.V("I2s(42)", utils.I2s(42))
	tk.V("F2s(3.14)", utils.F2s(3.14))
	tk.V("B2s(true)", utils.B2s(true))
	tk.V("S2i(\"123\")", utils.S2i("123"))
	tk.V("S2f(\"2.5\")", utils.S2f("2.5"))
	tk.V("S2b(\"true\")", utils.S2b("true"))
	tk.V("Sprintf", utils.Sprintf("x=%d y=%s", 1, "a"))

	utils.LogI("testutils", "LogI 一条带标签信息")
	utils.LogE("testutils", "LogE 一条带标签错误(演示用,非真错)")

	t0 := utils.Random(20, 40)
	utils.SleepRange(t0, t0+10)
	tk.N("Sleep / SleepRange 已执行(无返回值)")
}
