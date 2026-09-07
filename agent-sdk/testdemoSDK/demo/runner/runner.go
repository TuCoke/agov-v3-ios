// Package runner 一键跑 demo 里的能力示例(把分发器搬成可调用的包,方便直接 import 调用)。
//
// 用法(在你的 main.go 里):
//
//	import "testdemoSDK/demo/runner"   // init -demo 后模块名会自动改成你的项目名
//
//	func main() {
//		runner.RunAll()                    // 按推荐顺序跑全部示例
//		// 或 runner.Run("app", "device") // 只跑指定几个
//	}
//
// 注意:RunAll 会把 14 个能力的示例都跑一遍(含点击/滑动等动作,需连着设备)。
// 每个示例 panic 不中断其余(runOne 里 recover)。默认项目的 main.go 不 import 本包,
// 所以不主动调它就不会被编进二进制、也不会跑。
package runner

import (
	"gomaton.dev/sdk/utils"

	"testdemoSDK/demo/testapp"
	"testdemoSDK/demo/testdevice"
	"testdemoSDK/demo/testfiles"
	"testdemoSDK/demo/testhttps"
	"testdemoSDK/demo/testimages"
	"testdemoSDK/demo/testime"
	"testdemoSDK/demo/testmedia"
	"testdemoSDK/demo/testmotion"
	"testdemoSDK/demo/testocr"
	"testdemoSDK/demo/teststorages"
	"testdemoSDK/demo/testsystem"
	"testdemoSDK/demo/testuiacc"
	"testdemoSDK/demo/testutils"
	"testdemoSDK/demo/testyolo"
)

// tests 名字 → 示例入口。
var tests = map[string]func(){
	"utils":    testutils.Run,
	"system":   testsystem.Run,
	"files":    testfiles.Run,
	"storages": teststorages.Run,
	"device":   testdevice.Run,
	"app":      testapp.Run,
	"images":   testimages.Run,
	"uiacc":    testuiacc.Run,
	"ocr":      testocr.Run,
	"ime":      testime.Run,
	"motion":   testmotion.Run,
	"media":    testmedia.Run,
	"https":    testhttps.Run,
	"yolo":     testyolo.Run,
}

// order 全量顺序:先纯 Go / 只读,再动作类,减少相互干扰。
var order = []string{
	"utils", "system", "files", "storages",
	"device", "app", "images", "uiacc",
	"ocr", "ime", "media", "https",
	"motion", "yolo",
}

// Names 返回全部可用示例名(按推荐顺序的副本)。
func Names() []string { return append([]string(nil), order...) }

// RunAll 按推荐顺序跑全部示例。
func RunAll() { Run(order...) }

// Run 跑指定名字的示例;不传参数等于 RunAll;未知名字会提示并跳过。
func Run(names ...string) {
	if len(names) == 0 {
		names = order
	}
	for _, k := range names {
		fn, ok := tests[k]
		if !ok {
			utils.Log("!!! 未知示例 %q(可选:%v)", k, order)
			continue
		}
		runOne(k, fn)
	}
}

// runOne 跑一个示例,recover 掉 panic,保证一个崩不影响其余。
func runOne(name string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			utils.Log("!!! [%s] PANIC: %v", name, r)
		}
	}()
	fn()
}
