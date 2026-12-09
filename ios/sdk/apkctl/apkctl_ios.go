//go:build ios

package apkctl

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"gomaton.dev/sdk/internal/businesspause"
)

const (
	controlTimeout  = 15 * time.Second
	maxControlFrame = 16 << 20
	controlAddress  = "127.0.0.1:8990"

	commandRunJS = 1

	statusOK             = 0
	statusInvalidCommand = 1
	statusInvalidRequest = 2
	statusInternalError  = 3
	statusJSError        = 4
	statusEvent          = 5
	statusEventWait      = 6

	lifecycleContextID = "__autogo_lifecycle__"
)

var (
	connMu  sync.Mutex
	conn    net.Conn
	writeMu sync.Mutex

	nextMessageID atomic.Uint32

	handlerMu         sync.RWMutex
	messageHandler    func(contextID, message string)
	lifecycleHandlers = make(map[LifecycleEvent]func())
)

// LifecycleEvent 表示脚本运行过程中的控制事件。
type LifecycleEvent string

const (
	// EventPause 表示脚本暂停事件。
	EventPause LifecycleEvent = "pause"

	// EventResume 表示脚本恢复事件。
	EventResume LifecycleEvent = "resume"

	// EventStop 表示脚本停止事件。
	EventStop LifecycleEvent = "stop"
)

type jsMessageEvent struct {
	ContextID string
	Message   string
}

// Eval 在应用本体内执行指定的 JavaScript 脚本并返回结果。
//
// 参数:
//   - contextID: 执行上下文 ID。相同的 contextID 会复用同一个 JS 作用域，
//     因此可以在多次 Eval 之间保留变量、控件引用、回调 target 和页面状态。
//   - script: 需要执行的 JavaScript 代码字符串。
//
// iOS 默认注入到 JS 作用域中的对象:
//   - objc: ObjC runtime 桥接对象，用来直接调用 UIKit / Foundation / Objective-C API。
//   - app: 当前应用对象入口，可获取 window、rootViewController、topViewController、rootView。
//   - scriptUi: 原生脚本页面控制器，用来打开/关闭一个专门给 JS 使用的空白页面。
//   - go: 一个桥接对象，可调用 `go.send("消息")` 把字符串消息发回 Go。
//   - print: 打印 JS 调试日志。
//
// objc 常用方法:
//   - objc.class("UILabel")                         获取 Objective-C 类
//   - objc.call(receiver, "selector:", arg)          调用实例方法或类方法
//   - objc.sel("invoke:")                            创建 selector
//   - objc.rect(x, y, w, h)                          创建 CGRect
//   - objc.point(x, y) / objc.size(w, h)
//   - objc.insets(t, l, b, r) / objc.range(loc, len)
//   - objc.target(function(sender) { ... })          创建 UIControl target/action 回调对象
//   - objc.retain(obj) / objc.release(obj)           手动保留或释放需要跨 Eval 存活的对象
//   - objc.addr(obj)                                 查看对象地址，便于调试
//
// app 常用方法:
//   - app.window()
//   - app.rootViewController()
//   - app.topViewController()
//   - app.rootView()
//   - app.runOnMain(function() { ... })
//
// scriptUi 常用方法:
//   - scriptUi.open()                                打开原生脚本页面
//   - scriptUi.openAndWait(timeoutMs)
//   - scriptUi.awaitReady(timeoutMs) / isReady()
//   - scriptUi.getActivity() / getViewController() / getContext()
//   - scriptUi.getRoot()                             获取空白页面根 UIView
//   - scriptUi.runOnUiThread(function() { ... })     在主线程创建/更新原生控件
//   - scriptUi.clear()                               清空页面上的所有原生控件
//   - scriptUi.close()                               关闭脚本页面
//
// 创建原生 UI 的典型流程:
//  1. 先调用 `scriptUi.open()`
//  2. 再获取 `scriptUi.getRoot()`
//  3. 调用 `scriptUi.clear()` 清空上一次脚本留下的控件
//  4. 使用 `objc.class` 和 `objc.call` 创建 UILabel / UIButton / UITextField 等 UIKit 控件
//  5. 控件事件里调用 `go.send(...)` 把消息回传给 Go
//
// JS 侧示例:
//
//	if (!scriptUi.open()) {
//	    throw new Error("scriptUi open failed");
//	}
//
//	var root = scriptUi.getRoot();
//	scriptUi.clear();
//
//	var UILabel = objc.class("UILabel");
//	var UIColor = objc.class("UIColor");
//	var UIButton = objc.class("UIButton");
//
//	var label = objc.call(objc.call(UILabel, "alloc"), "initWithFrame:", objc.rect(40, 120, 280, 40));
//	objc.call(label, "setText:", "Hello from AutoGo iOS");
//	objc.call(label, "setTextColor:", objc.call(UIColor, "redColor"));
//	objc.call(root, "addSubview:", label);
//
//	var button = objc.call(UIButton, "buttonWithType:", 1);
//	objc.call(button, "setFrame:", objc.rect(40, 180, 180, 44));
//	objc.call(button, "setTitle:forState:", "Send Event", 0);
//	var target = objc.target(function(sender) {
//	    go.send("button_clicked");
//	});
//	objc.call(button, "addTarget:action:forControlEvents:", target, "invoke:", 64);
//	objc.call(root, "addSubview:", button);
//
//	go.send("ui_created");
//
// 返回值:
//   - string: 脚本执行后的返回值。若 JS 最终没有显式返回内容，通常会得到空字符串。
func Eval(contextID, script string) string {
	if value, embedded := embeddedEval(contextID, script); embedded {
		return value
	}
	payload := encodeRunJSPayload(contextID, script)
	responsePayload := sendRequest(commandRunJS, payload)
	result, err := decodeStringPayload(responsePayload)
	if err != nil {
		fmt.Fprintln(os.Stderr, "[appctl][eval-decode]", err)
		return ""
	}
	return result
}

// SetCallback 设置一个接收 JS 主动消息的回调。
//
// 当 iOS 应用本体内执行的 JavaScript 调用 `go.send("你的消息")` 时，
// 这里注册的 callback 会收到:
//   - contextID: 发送这条消息的 JS 执行上下文 ID
//   - message: JS 里传给 `go.send(...)` 的原始字符串
//
// JS 侧示例:
//
//	go.send("button_clicked")
//	go.send("input:" + text)
//
// Go 侧示例:
//
//	apkctl.SetCallback(func(contextID, message string) {
//	    fmt.Println("from js:", contextID, message)
//	})
//
// 说明:
//   - message 是普通字符串；如果要传复杂结构，建议 JS 自己先 JSON.stringify 后再发送。
func SetCallback(callback func(contextID, message string)) {
	handlerMu.Lock()
	messageHandler = callback
	handlerMu.Unlock()
	registerEmbeddedEvents()
}

// RegEvent 注册脚本控制事件回调。
//
// 参数:
//   - event: 要监听的事件，可使用 EventPause、EventResume、EventStop。
//   - callback: 事件触发时执行的 Go 回调；传 nil 表示取消该事件的回调注册。
//
// iOS 当前和安卓保持一致:
//   - 悬浮球暂停脚本时触发 EventPause，回调执行完成后才真正暂停脚本进程。
//   - 悬浮球停止脚本时触发 EventStop，回调执行完成后才真正停止脚本进程。
//   - 悬浮球恢复脚本后触发 EventResume，该事件不等待回调返回。
//   - HTTP /task 控制脚本启停不会触发这些事件。
//
// Go 侧示例:
//
//	apkctl.RegEvent(apkctl.EventPause, func() {
//	    fmt.Println("script will pause")
//	})
//	apkctl.RegEvent(apkctl.EventStop, func() {
//	    fmt.Println("script will stop")
//	})
func RegEvent(event LifecycleEvent, callback func()) {
	handlerMu.Lock()
	if callback == nil {
		delete(lifecycleHandlers, event)
	} else {
		lifecycleHandlers[event] = callback
	}
	handlerMu.Unlock()
	registerEmbeddedEvents()
}

func ensureConn() (net.Conn, error) {
	connMu.Lock()
	if conn != nil {
		current := conn
		connMu.Unlock()
		return current, nil
	}

	c, err := net.DialTimeout("tcp", controlAddress, controlTimeout)
	if err != nil {
		connMu.Unlock()
		return nil, err
	}
	conn = c
	startReader(c)
	connMu.Unlock()
	return c, nil
}

func startReader(c net.Conn) {
	go func() {
		for {
			header := make([]byte, 8)
			if _, err := io.ReadFull(c, header); err != nil {
				closeConn(c, err)
				return
			}

			msgID := binary.BigEndian.Uint32(header[:4])
			bodyLen := binary.BigEndian.Uint32(header[4:8])
			if bodyLen < 4 || bodyLen > maxControlFrame {
				closeConn(c, fmt.Errorf("invalid response body length: %d", bodyLen))
				return
			}

			body := make([]byte, bodyLen)
			if _, err := io.ReadFull(c, body); err != nil {
				closeConn(c, err)
				return
			}

			status := int32(binary.BigEndian.Uint32(body[:4]))
			payload := append([]byte(nil), body[4:]...)
			if status == statusEvent || status == statusEventWait {
				event, err := decodeEventPayload(payload)
				if err != nil {
					closeConn(c, err)
					return
				}
				handleIncomingEvent(c, msgID, status, event)
				continue
			}
			if msgID == 0 {
				closeConn(c, fmt.Errorf("invalid unsolicited frame status: %d", status))
				return
			}

			deliverResponse(requestKey{c, msgID}, response{
				status:  status,
				payload: payload,
			})
		}
	}()
}

func handleIncomingEvent(c net.Conn, msgID uint32, status int32, event jsMessageEvent) {
	if status == statusEventWait {
		go func() {
			err := runEventCallback(event)
			if err != nil {
				_ = writeFrame(c, msgID, statusInternalError, encodeSingleStringPayload(err.Error()))
				return
			}
			_ = writeFrame(c, msgID, statusOK, nil)
		}()
		return
	}

	go func() {
		_ = runEventCallback(event)
	}()
}

func runEventCallback(event jsMessageEvent) (err error) {
	callback := resolveEventCallback(event)
	if callback == nil {
		return nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("event callback panic: %v", recovered)
		}
	}()
	callback()
	return nil
}

func resolveEventCallback(event jsMessageEvent) func() {
	handlerMu.RLock()
	defer handlerMu.RUnlock()

	if event.ContextID == lifecycleContextID {
		lifecycle := LifecycleEvent(event.Message)
		userHandler := lifecycleHandlers[lifecycle]
		switch lifecycle {
		case EventPause:
			return func() {
				businesspause.SetPaused(true)
				if userHandler != nil {
					userHandler()
				}
			}
		case EventResume, EventStop:
			return func() {
				businesspause.SetPaused(false)
				if userHandler != nil {
					userHandler()
				}
			}
		}
		return userHandler
	}

	handler := messageHandler
	if handler == nil {
		return nil
	}
	return func() {
		handler(event.ContextID, event.Message)
	}
}

func sendRequest(command int32, payload []byte) []byte {
	c, err := ensureConn()
	if err != nil {
		fmt.Fprintln(os.Stderr, "[appctl][send]", err)
		return nil
	}

	msgID := nextMessageID.Add(1)
	key := requestKey{c, msgID}
	ch := registerWait(key)
	defer unregisterWait(key, ch)

	if err := writeFrame(c, msgID, command, payload); err != nil {
		fmt.Fprintln(os.Stderr, "[appctl][send]", err)
		return nil
	}

	var resp response
	var ok bool
	timer := time.NewTimer(controlTimeout)
	defer timer.Stop()
	select {
	case resp, ok = <-ch:
	case <-timer.C:
		err := errors.New("script control timed out; result unknown")
		closeConn(c, err)
		fmt.Fprintln(os.Stderr, "[appctl][send]", err)
		return nil
	}
	if !ok {
		fmt.Fprintln(os.Stderr, "[appctl][send]", "appctl connection closed")
		return nil
	}
	if resp.err != nil {
		fmt.Fprintln(os.Stderr, "[appctl][send]", resp.err)
		return nil
	}
	if resp.status != statusOK {
		message, decodeErr := decodeStringPayload(resp.payload)
		if decodeErr != nil {
			message = decodeErr.Error()
		}
		if message == "" {
			fmt.Fprintf(os.Stderr, "[appctl][send] status=%d\n", resp.status)
		} else {
			fmt.Fprintf(os.Stderr, "[appctl][send] status=%d: %s\n", resp.status, message)
		}
		return nil
	}
	return resp.payload
}

func writeFrame(c net.Conn, msgID uint32, command int32, payload []byte) error {
	writeMu.Lock()
	defer writeMu.Unlock()

	if len(payload) > maxControlFrame-4 {
		return errors.New("script control frame too large")
	}
	if err := c.SetWriteDeadline(time.Now().Add(controlTimeout)); err != nil {
		closeConn(c, err)
		return err
	}
	defer c.SetWriteDeadline(time.Time{})
	body := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(body[:4], uint32(command))
	copy(body[4:], payload)

	header := make([]byte, 8)
	binary.BigEndian.PutUint32(header[:4], msgID)
	binary.BigEndian.PutUint32(header[4:], uint32(len(body)))

	if _, err := c.Write(header); err != nil {
		closeConn(c, err)
		return err
	}
	if _, err := c.Write(body); err != nil {
		closeConn(c, err)
		return err
	}
	return nil
}

func closeConn(c net.Conn, err error) {
	connMu.Lock()
	if conn == c {
		conn = nil
	}
	connMu.Unlock()

	if c != nil {
		_ = c.Close()
	}

	if err == nil {
		err = errors.New("appctl connection closed")
	}

	failConnectionRequests(c, err)
}

func encodeRunJSPayload(contextID, script string) []byte {
	var buffer bytes.Buffer
	writeString(&buffer, contextID)
	writeString(&buffer, script)
	return buffer.Bytes()
}

func encodeSingleStringPayload(value string) []byte {
	var buffer bytes.Buffer
	writeString(&buffer, value)
	return buffer.Bytes()
}

func decodeStringPayload(payload []byte) (string, error) {
	if len(payload) == 0 {
		return "", nil
	}
	if len(payload) < 4 {
		return "", errors.New("invalid string payload")
	}
	length := binary.BigEndian.Uint32(payload[:4])
	if int(length) > len(payload)-4 {
		return "", errors.New("invalid string length")
	}
	return string(payload[4 : 4+length]), nil
}

func decodeEventPayload(payload []byte) (jsMessageEvent, error) {
	reader := bytes.NewReader(payload)
	contextID, err := readString(reader)
	if err != nil {
		return jsMessageEvent{}, err
	}
	message, err := readString(reader)
	if err != nil {
		return jsMessageEvent{}, err
	}
	return jsMessageEvent{
		ContextID: contextID,
		Message:   message,
	}, nil
}

func readString(reader *bytes.Reader) (string, error) {
	var length int32
	if err := binary.Read(reader, binary.BigEndian, &length); err != nil {
		return "", err
	}
	if length < 0 || int(length) > reader.Len() {
		return "", errors.New("invalid string length")
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(reader, data); err != nil {
		return "", err
	}
	return string(data), nil
}

func writeString(buffer *bytes.Buffer, value string) {
	data := []byte(value)
	_ = binary.Write(buffer, binary.BigEndian, int32(len(data)))
	_, _ = buffer.Write(data)
}
