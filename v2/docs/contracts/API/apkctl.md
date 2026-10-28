# apkctl - APK外壳控制
---
通过 `apkctl` 模块可以从 Go 侧直接调用 APK 内部能力。

## Eval
<hr style="margin: 0;">

执行指定的 JavaScript 脚本，并返回执行结果。

- `contextID` {string} 执行上下文 ID。相同的 `contextID` 会复用同一个 JS 作用域，因此可以在多次 `Eval` 之间保留变量、控件引用和页面状态。
- `script` {string} 要执行的 JavaScript 代码字符串。

默认注入到 JS 作用域中的对象：

- `context` / `service`：当前 APK 内的 `FloatingBallService` 实例。
- `appContext`：Application Context。
- `go`：桥接对象，可调用 `go.send("消息")` 把字符串消息发回 Go。
- `scriptUi`：原生脚本页面控制器，用来打开/关闭一个专门给 JS 使用的空 Activity。
- `uiActivity` / `uiContext` / `uiRoot`：当前脚本页面已经就绪时，可直接拿来创建原生控件。

当前 APK 已内置一些常用原生 View 库，JS 中可直接 `importClass(...)` 使用：

- `Packages.com.google.android.material.button.MaterialButton`
- `Packages.com.google.android.material.textfield.TextInputLayout`
- `Packages.com.google.android.material.textfield.TextInputEditText`
- `Packages.com.google.android.material.card.MaterialCardView`
- `Packages.androidx.recyclerview.widget.RecyclerView`
- `Packages.androidx.swiperefreshlayout.widget.SwipeRefreshLayout`
- `Packages.androidx.viewpager2.widget.ViewPager2`

`scriptUi` 常用方法：

- `scriptUi.open()` 打开原生脚本页面，并默认等待页面就绪。
- `scriptUi.getActivity()` / `scriptUi.getContext()`
- `scriptUi.getRoot()`
- `scriptUi.runOnUiThread(runnable)` 在主线程创建/更新原生控件。
- `scriptUi.clear()` 清空页面上的所有原生控件。
- `scriptUi.close()` 关闭脚本页面。

```go
result := apkctl.Eval("demo", `
importClass(android.widget.Button);
importClass(java.lang.Runnable);
importClass(Packages.com.google.android.material.button.MaterialButton);

if (!scriptUi.open()) {
    throw new Error("ScriptUiActivity not ready");
}

var activity = scriptUi.getActivity();
var root = scriptUi.getRoot();
scriptUi.runOnUiThread(new Runnable({
    run: function () {
        root.removeAllViews();
        var button = new MaterialButton(activity);
        button.setText("点我");
        root.addView(button);
    }
}));

"ok";
`)
fmt.Println(result)
```

## SetCallback
<hr style="margin: 0;">

设置一个接收 JS 主动消息的回调。

当 APK 内执行的 JavaScript 调用 `go.send("你的消息")` 时，Java 层会把这条消息主动推回 Go，然后这里注册的 callback 就会收到：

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
    apkctl.Toast("准备暂停")
})

apkctl.RegEvent(apkctl.EventStop, func() {
    apkctl.Toast("准备停止")
})
```

传 `nil` 可以取消对应事件的回调：

```go
apkctl.RegEvent(apkctl.EventPause, nil)
```

说明：`EventPause`、`EventStop` 会等待回调执行完成后再继续对应操作；`EventResume` 是恢复后的通知事件，不等待回调返回。
