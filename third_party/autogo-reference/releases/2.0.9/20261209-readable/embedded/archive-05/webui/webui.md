# AutoGo WebUI：设计器与手写页面

WebUI 的运行入口是项目的 `webui/ui.html`，**不是** `webui/design.json`。AutoGo 在启动脚本时先展示这个页面；标准流程由已有运行时提供页面、本机回环事件连接及关闭流程，不自己启动第二套 Web 服务器，也不用在 `main()` 里再调用底层 WebUI 入口。iOS 由应用内 WebView 展示；Android 在应用壳内运行时用壳的 WebView，独立二进制使用浏览器。

## 先判断页面由谁维护

- **用户还要在设计器里拖拽或改布局**：以 `webui/design.json` 为布局源。在「UI 设计」配置唯一组件 ID，双击主事件或用「设置事件」进入 `webui/webui.go`，业务逻辑写进生成的回调或自有文件。完成后点「生成手机页面」，更新 `webui/ui.html` 和托管绑定。查控件方法时读项目的 `controls.go`、`control_properties.go`、`widget_api.go`，不要编辑这些初始化时会刷新的文件。
- **新页面由 AI 或开发者直接维护，且不要求设计器回编**：直接写 `webui/ui.html`、`webui/static/` 和 Go 事件。无需创建 `design.json`、安装设计器组件库或伪造托管区。有手写页面时不要再用设计器的「生成手机页面」覆盖它；手写 HTML 不会反向变成可拖拽设计。

## 手写页面如何接到 Go

1. 普通 AutoGo 项目用同版本 CLI 初始化，保留自带的 `webui/controls.go` 和 `webui/static/autogo-ui.js`。新写的脚本、样式、图像放在 `webui/static/`，由页面用 `static/...` 相对路径引用，依赖也本地随包发布。
2. 在 HTML 中加载 `static/autogo-ui.js`；给要传值、响应事件或被 Go 更新的元素加唯一的 `data-ag-id`。普通 HTML 的 `id` 可留给 CSS 或标签关联，但不替代这个标记。按钮绑定 `click`，输入按用途绑定 `input`／`change`；事件名以当前桥接脚本监听的 DOM 事件为准，不照搬设计器组件库的自定义事件。桥接脚本从 AutoGo 打开的页面取得会话信息；直接在浏览器打开磁盘上的 HTML 只能预览布局，不能验证 Go 回调。
3. 在项目自己的 `webui` 包实现一个 `Bind(page pageRuntime, on func(id, event string, handler func()))`，使用初始化文件已有的 `pageRuntime`。`Bind` 只保存当前页面并用 `on` 注册独立的具名回调，业务逻辑放在回调函数中，通过控件对象读取或更新状态，与设计器生成的结构一致。沿用这套接口可以接原生编译和快速调试，不直接依赖只在原生运行时出现的具体 `*Page`。已有 `Bind` 时修改现有绑定，不定义第二个。
4. Go 写回控件状态不会触发同一个用户事件；业务逻辑长时间运行时不要堵住处理 UI 的回调。标准桥不会采集 `password`、`file` 或 `hidden` 输入框的值，不要假定可像普通文本框那样读取它们。

### 最小可用示例

`webui/ui.html`：

```html
<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>AutoGo 设置</title>
  <script defer src="static/autogo-ui.js"></script>
</head>
<body>
  <label for="name">名称</label>
  <input id="name" data-ag-id="name" type="text">
  <button type="button" data-ag-id="apply">应用</button>
  <p data-ag-id="status" role="status"></p>
  <button type="button" data-ag-id="done">关闭页面并继续</button>
</body>
</html>
```

`webui/webui.go`：

```go
package webui

var (
	window = &Window{}
	name   = &TextBox{control{id: "name"}}
	apply  = &Button{control{id: "apply"}}
	status = &Label{control{id: "status"}}
	done   = &Button{control{id: "done"}}
)

func Bind(page pageRuntime, on func(id, event string, handler func())) {
	currentPage.Store(&webUICurrentPage{page: page})
	on(apply.id, "click", applyClick)
	on(done.id, "click", doneClick)
}

func applyClick() {
	status.SetText("已收到：" + name.Text())
}

func doneClick() {
	window.Close()
}
```

