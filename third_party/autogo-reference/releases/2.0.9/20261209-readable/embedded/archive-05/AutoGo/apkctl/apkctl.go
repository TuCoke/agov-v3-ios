package apkctl

type LifecycleEvent string

const (
	EventPause LifecycleEvent = "pause"

	EventResume LifecycleEvent = "resume"

	EventStop LifecycleEvent = "stop"
)

type response struct {
}

type jsMessageEvent struct {
	ContextID string
	Message   string
}

// Eval 在应用外壳内执行指定的 JavaScript 脚本，并返回执行结果。
//
// 参数：
//   - contextID：执行上下文 ID。相同的 contextID 会复用同一个 JS 作用域，因此可以在多次 Eval 之间保留变量、控件引用和页面状态。
//   - script：要执行的 JavaScript 代码字符串。
//
// 通过 apkctl 模块调用安卓 APK 或 iOS 应用外壳内的能力，需要对应外壳运行并提供控制服务。
//
// 两平台的 Eval、SetCallback、RegEvent 调用方式一致，但涉及原生接口的 JavaScript 不通用，按平台选择下面的写法。
func Eval(contextID, script string) (r0 string) { return }

// SetCallback 设置一个接收 JS 主动消息的回调。
//
// 参数：
//   - callback：接收 JS 主动消息的回调。contextID：发送这条消息的 JS 执行上下文 ID。message：JS 里传给 go.send(...) 的原始字符串。
//
// 通过 apkctl 模块调用安卓 APK 或 iOS 应用外壳内的能力，需要对应外壳运行并提供控制服务。
//
// 示例：
//
//	apkctl.SetCallback(func(contextID, message string) {
//	    fmt.Println("from js:", contextID, message)
//	})
//
//	apkctl.Eval("page", `
//	go.send("button_clicked")
//	`)
//
// 如果没有设置 callback，JS 发来的消息会被接收但不会进一步处理。复杂数据建议 JS 先 JSON.stringify 后再发送。
func SetCallback(callback func(contextID, message string)) {}

// RegEvent 注册脚本控制事件回调。
//
// 参数：
//   - event：事件类型：EventPause（暂停）、EventResume（恢复）、EventStop（停止）。
//   - callback：事件回调；传 nil 可以取消对应事件的回调。
//
// 通过 apkctl 模块调用安卓 APK 或 iOS 应用外壳内的能力，需要对应外壳运行并提供控制服务。
//
// 示例：
//
//	apkctl.RegEvent(apkctl.EventPause, func() {
//	    fmt.Println("准备暂停")
//	})
//
//	apkctl.RegEvent(apkctl.EventResume, func() {
//	    fmt.Println("已恢复")
//	})
//
//	apkctl.RegEvent(apkctl.EventStop, func() {
//	    fmt.Println("准备停止")
//	})
//
// 传 nil 可以取消对应事件的回调：
//
// 示例：
//
//	apkctl.RegEvent(apkctl.EventPause, nil)
//
// 说明：EventPause、EventStop 会等待回调执行完成后再继续对应操作；EventResume 是恢复后的通知事件，不等待回调返回。
//
// iOS 的 HTTP /task 控制脚本启停、暂停、恢复不会触发这些事件。
func RegEvent(event LifecycleEvent, callback func()) {}
