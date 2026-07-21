# apkctl - iOS 应用外壳控制
---
通过 `apkctl` 模块可以从 Go 侧调用 iOS 应用本体内的能力，适合动态创建原生界面、接收界面事件、监听脚本暂停/恢复/停止事件。

## Eval
<hr style="margin: 0;">

在 iOS 应用本体内执行指定的 JavaScript 脚本，并返回执行结果。

- `contextID` {string} 执行上下文 ID。相同的 `contextID` 会复用同一个 JS 作用域，因此可以在多次 `Eval` 之间保留变量、函数、控件引用、回调 target 和页面状态。
- `script` {string} 要执行的 JavaScript 代码字符串。

默认注入到 JS 作用域中的对象：

- `objc`：ObjC runtime 桥接对象，用来直接调用 UIKit / Foundation / Objective-C API。
- `app`：当前应用对象入口，可获取 window、rootViewController、topViewController、rootView。
- `scriptUi`：原生脚本页面控制器，用来打开/关闭一个专门给 JS 使用的空白页面。
- `go`：桥接对象，可调用 `go.send("消息")` 把字符串消息发回 Go。
- `print`：打印 JS 调试日志。

`objc` 常用方法：

- `objc.class("UILabel")` 获取 Objective-C 类。
- `objc.call(receiver, "selector:", arg)` 调用实例方法或类方法。
- `objc.sel("invoke:")` 创建 selector。
- `objc.rect(x, y, w, h)` 创建 `CGRect`。
- `objc.point(x, y)` 创建 `CGPoint`。
- `objc.size(w, h)` 创建 `CGSize`。
- `objc.insets(t, l, b, r)` 创建 `UIEdgeInsets`。
- `objc.range(loc, len)` 创建 `NSRange`。
- `objc.target(function(sender) { ... })` 创建 `UIControl` target/action 回调对象。
- `objc.retain(obj)` / `objc.release(obj)` 手动保留或释放需要跨 `Eval` 存活的对象。
- `objc.addr(obj)` 查看对象地址，便于调试。

`app` 常用方法：

- `app.window()`
- `app.rootViewController()`
- `app.topViewController()`
- `app.rootView()`
- `app.runOnMain(function() { ... })`

`scriptUi` 常用方法：

- `scriptUi.open()` 打开原生脚本页面。
- `scriptUi.openAndWait(timeoutMs)` 打开原生脚本页面。
- `scriptUi.awaitReady(timeoutMs)` / `scriptUi.isReady()`
- `scriptUi.getActivity()` / `scriptUi.getViewController()` / `scriptUi.getContext()`
- `scriptUi.getRoot()` 获取空白页面根 `UIView`。
- `scriptUi.runOnUiThread(function() { ... })` 在主线程创建/更新原生控件。
- `scriptUi.clear()` 清空页面上的所有原生控件。
- `scriptUi.close()` 关闭脚本页面。

创建原生 UI 的典型流程：

1. 先调用 `scriptUi.open()`。
2. 再调用 `scriptUi.getRoot()` 获取空白页面根视图。
3. 调用 `scriptUi.clear()` 清空上一次脚本留下的控件。
4. 使用 `objc.class` 和 `objc.call` 创建 UILabel / UIButton / UITextField / UISlider / UISwitch 等 UIKit 控件。
5. 控件事件里调用 `go.send(...)` 把消息回传给 Go。

下面示例演示一个普通原生页面：标题、关闭按钮、输入框、提交按钮、清空日志按钮、状态文字、日志框、按钮事件回调打印，以及 Go 再次调用同一个 `contextID` 更新界面。末尾使用 `select {}` 防止脚本退出。

```go
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Dasongzi1366/AutoGo/apkctl"
)

const contextID = "ios_ui_demo"

func main() {
	apkctl.SetCallback(func(contextID, message string) {
		fmt.Println("js -> go:", contextID, message)

		switch {
		case strings.HasPrefix(message, "submit:"):
			text := strings.TrimSpace(strings.TrimPrefix(message, "submit:"))
			if text == "" {
				text = "空内容"
			}
			fmt.Println("按钮点击, 输入内容:", text)
			apkctl.Eval(contextID,
				"setStatus("+strconv.Quote("Go 已收到按钮事件: "+text)+", '#34c759');"+
					"appendLog("+strconv.Quote("Go 回调处理: "+text)+");",
			)

		case message == "clear_log":
			fmt.Println("清空日志按钮被点击")
			apkctl.Eval(contextID, "setStatus('日志已清空', '#6b7280');")

		case message == "close_clicked":
			fmt.Println("关闭页面按钮被点击")

		case message == "ready":
			fmt.Println("原生 UI 已创建")
		}
	})

	apkctl.Eval(contextID, `
if (!scriptUi.open()) {
    throw new Error("scriptUi open failed");
}

var root = scriptUi.getRoot();
scriptUi.clear();

var UIView = objc.class("UIView");
var UILabel = objc.class("UILabel");
var UIButton = objc.class("UIButton");
var UITextField = objc.class("UITextField");
var UITextView = objc.class("UITextView");
var UIColor = objc.class("UIColor");
var UIFont = objc.class("UIFont");

var UIControlStateNormal = 0;
var UIButtonTypeSystem = 1;
var UIControlEventTouchUpInside = 64;
var NSTextAlignmentLeft = 0;
var UITextBorderStyleRoundedRect = 3;

this.__demoTargets = [];

function call(receiver, selector) {
    var args = Array.prototype.slice.call(arguments, 2);
    return objc.call.apply(objc, [receiver, selector].concat(args));
}

function color(hex, alpha) {
    if (alpha === undefined) alpha = 1;
    hex = String(hex || "#000000").replace("#", "");
    var r = parseInt(hex.slice(0, 2), 16) / 255;
    var g = parseInt(hex.slice(2, 4), 16) / 255;
    var b = parseInt(hex.slice(4, 6), 16) / 255;
    return call(UIColor, "colorWithRed:green:blue:alpha:", r, g, b, alpha);
}

function font(size) {
    return call(UIFont, "systemFontOfSize:", size);
}

function boldFont(size) {
    return call(UIFont, "boldSystemFontOfSize:", size);
}

function setLayer(view, radius, borderWidth, borderColor) {
    var layer = call(view, "layer");
    call(layer, "setCornerRadius:", radius);
    call(layer, "setMasksToBounds:", true);
    if (borderWidth > 0) {
        call(layer, "setBorderWidth:", borderWidth);
        call(layer, "setBorderColor:", call(color(borderColor), "CGColor"));
    }
}

function makeLabel(text, x, y, w, h, size, textColor, bold) {
    var label = call(call(UILabel, "alloc"), "initWithFrame:", objc.rect(x, y, w, h));
    call(label, "setText:", text);
    call(label, "setTextColor:", color(textColor || "#111111"));
    call(label, "setFont:", bold ? boldFont(size) : font(size));
    call(label, "setTextAlignment:", NSTextAlignmentLeft);
    call(label, "setNumberOfLines:", 0);
    return label;
}

function makeButton(title, x, y, w, h, bgColor, textColor, onTap) {
    var button = call(UIButton, "buttonWithType:", UIButtonTypeSystem);
    call(button, "setFrame:", objc.rect(x, y, w, h));
    call(button, "setTitle:forState:", title, UIControlStateNormal);
    call(button, "setTitleColor:forState:", color(textColor || "#ffffff"), UIControlStateNormal);
    call(button, "setBackgroundColor:", color(bgColor || "#007aff"));
    setLayer(button, 10, 0, "#000000");

    var target = objc.target(function(sender) {
        onTap(sender);
    });
    __demoTargets.push(target);
    call(button, "addTarget:action:forControlEvents:", target, "invoke:", UIControlEventTouchUpInside);
    return button;
}

function appendLog(text) {
    var oldText = call(logView, "text") || "";
    var line = "[" + new Date().toLocaleTimeString() + "] " + text;
    var next = oldText.length > 0 ? oldText + "\n" + line : line;
    call(logView, "setText:", next);
    call(logView, "scrollRangeToVisible:", objc.range(next.length, 0));
}

function setStatus(text, hexColor) {
    call(statusLabel, "setText:", text || "");
    call(statusLabel, "setTextColor:", color(hexColor || "#6b7280"));
}

call(root, "setBackgroundColor:", color("#f4f6f8"));

var title = makeLabel("AutoGo iOS 原生界面", 24, 70, 250, 34, 24, "#111827", true);
call(root, "addSubview:", title);

var closeButton = makeButton("关闭", 304, 70, 56, 32, "#ef4444", "#ffffff", function() {
    go.send("close_clicked");
    scriptUi.close();
});
setLayer(closeButton, 16, 0, "#000000");
call(root, "addSubview:", closeButton);

var subtitle = makeLabel("按钮事件会通过 go.send 回到 Go，并在 Go 回调里打印。", 24, 106, 320, 42, 14, "#6b7280", false);
call(root, "addSubview:", subtitle);

var panel = call(call(UIView, "alloc"), "initWithFrame:", objc.rect(18, 164, 354, 232));
call(panel, "setBackgroundColor:", color("#ffffff"));
setLayer(panel, 14, 1, "#e5e7eb");
call(root, "addSubview:", panel);

var inputTitle = makeLabel("输入内容", 18, 18, 318, 24, 16, "#111827", true);
call(panel, "addSubview:", inputTitle);

var input = call(call(UITextField, "alloc"), "initWithFrame:", objc.rect(18, 56, 318, 42));
call(input, "setBorderStyle:", UITextBorderStyleRoundedRect);
call(input, "setPlaceholder:", "请输入内容");
call(input, "setText:", "hello autogo");
call(input, "setFont:", font(15));
call(panel, "addSubview:", input);

var submitButton = makeButton("提交", 18, 116, 150, 44, "#007aff", "#ffffff", function() {
    var text = call(input, "text") || "";
    appendLog("JS 按钮点击: " + text);
    go.send("submit:" + text);
});
call(panel, "addSubview:", submitButton);

var clearButton = makeButton("清空日志", 186, 116, 150, 44, "#111827", "#ffffff", function() {
    call(logView, "setText:", "");
    go.send("clear_log");
});
call(panel, "addSubview:", clearButton);

var statusLabel = makeLabel("等待操作...", 18, 176, 318, 28, 14, "#6b7280", false);
call(panel, "addSubview:", statusLabel);

var logTitle = makeLabel("事件日志", 24, 422, 160, 28, 17, "#111827", true);
call(root, "addSubview:", logTitle);

var logView = call(call(UITextView, "alloc"), "initWithFrame:", objc.rect(18, 462, 354, 210));
call(logView, "setEditable:", false);
call(logView, "setScrollEnabled:", true);
call(logView, "setAlwaysBounceVertical:", true);
call(logView, "setFont:", font(13));
call(logView, "setTextColor:", color("#1f2937"));
call(logView, "setBackgroundColor:", color("#ffffff"));
call(logView, "setTextContainerInset:", objc.insets(12, 10, 12, 10));
setLayer(logView, 14, 1, "#e5e7eb");
call(root, "addSubview:", logView);

this.setStatus = setStatus;
this.appendLog = appendLog;

appendLog("页面创建完成");
go.send("ready");
"ok";
`)

	select {}
}
```

## SetCallback
<hr style="margin: 0;">

设置一个接收 JS 主动消息的回调。

当 iOS 应用本体内执行的 JavaScript 调用 `go.send("你的消息")` 时，这里注册的 callback 会收到：

- `contextID` {string} 发送这条消息的 JS 执行上下文 ID。
- `message` {string} JS 里传给 `go.send(...)` 的原始字符串。

```go
apkctl.SetCallback(func(contextID, message string) {
    fmt.Println("from js:", contextID, message)
})

apkctl.Eval("page", `
go.send("button_clicked")
`)
```

如果没有设置 callback，JS 发来的消息会被接收但不会进一步处理。复杂数据建议 JS 先 `JSON.stringify` 后再发送。

## RegEvent
<hr style="margin: 0;">

注册脚本控制事件回调。

- `EventPause`：脚本暂停事件。
- `EventResume`：脚本恢复事件。
- `EventStop`：脚本停止事件。

```go
apkctl.RegEvent(apkctl.EventPause, func() {
    fmt.Println("script will pause")
})

apkctl.RegEvent(apkctl.EventResume, func() {
    fmt.Println("script resumed")
})

apkctl.RegEvent(apkctl.EventStop, func() {
    fmt.Println("script will stop")
})
```

传 `nil` 可以取消对应事件的回调：

```go
apkctl.RegEvent(apkctl.EventPause, nil)
```

说明：

- 悬浮球暂停脚本时触发 `EventPause`，回调执行完成后才真正暂停脚本进程。
- 悬浮球停止脚本时触发 `EventStop`，回调执行完成后才真正停止脚本进程。
- 悬浮球恢复脚本后触发 `EventResume`，该事件不等待回调返回。
- HTTP `/task` 控制脚本启停、暂停、恢复不会触发这些事件。
