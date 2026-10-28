# utils - 工具函数
---
提供常用的工具函数，包括 Toast、系统对话框、随机数、休眠以及字符串与数值类型转换等。

## Toast
<hr style="margin: 0;">

显示 Toast 提示信息。

- `message` {string} 要显示的提示信息。
- `x` {int} 在界面上显示的 X 坐标（传递-1使用默认坐标）。
- `y` {int} 在界面上显示的 Y 坐标（传递-1使用默认坐标）。
- `duration` {int} 提示显示的持续时间，单位为毫秒（传递-1使用默认2000毫秒）。

```go
utils.Toast("Hello AutoGo", -1, -1, -1)
```

## Alert
<hr style="margin: 0;">

弹出系统级对话框，阻塞直到用户点击按钮。

- `title` {string} 弹窗标题。
- `content` {string} 弹窗内容。
- `btn1Text` {string} 第一个按钮文字；`btn2Text` 为空时通常只显示该按钮。
- `btn2Text` {string} 第二个按钮文字；传空字符串则只显示一个按钮。

**返回** {int} `0` 表示点击了第一个按钮，`1` 表示点击了第二个按钮。

```go
btnIndex := utils.Alert("确认操作", "是否继续？", "取消", "确定")
if btnIndex == 1 {
	fmt.Println("用户点击了确定")
}
```

## InputAlert
<hr style="margin: 0;">

弹出带输入框的系统级对话框，阻塞等待用户操作。

- `title` {string} 弹窗标题。
- `content` {string} 说明文字。
- `placeholder` {string} 输入框占位提示。
- `defaultText` {string} 输入框默认文本。
- `btn1Text` {string} 取消类按钮文字。
- `btn2Text` {string} 确认类按钮文字；为空则只显示一个按钮。

**返回** `(string, bool)`：点击确认返回 `(输入内容, true)`，点击取消返回 `("", false)`。

```go
text, ok := utils.InputAlert("输入", "请输入备注", "备注", "", "取消", "确定")
if ok {
	fmt.Println("输入:", text)
}
```

## ExecBinary
<hr style="margin: 0;">

执行指定路径的二进制可执行文件。

- `path` {string} 二进制文件的路径。
- `args` {...string} 传递给二进制文件的命令行参数。

**返回** {int} 返回进程的PID,失败的话返回-1。

```go
pid := utils.ExecBinary(files.Path("./app"))
```


## Sleep
<hr style="margin: 0;">

让当前协程暂停指定时间。

- `i` {int} 暂停时间（毫秒）。

```go
utils.Sleep(500)
```

## Random
<hr style="margin: 0;">

返回指定范围内的随机整数（含最小值与最大值）。

- `min` {int} 最小值。
- `max` {int} 最大值。

```go
n := utils.Random(1, 10)
```

## I2s
<hr style="margin: 0;">

将整数转换为字符串。

- `i` {int} 要转换的整数。

```go
str := utils.I2s(123)
```

## S2i
<hr style="margin: 0;">

将字符串转换为整数（解析失败时为 0）。

- `s` {string} 要转换的字符串。

```go
num := utils.S2i("123")
```

## F2s
<hr style="margin: 0;">

将浮点数转换为字符串。

- `f` {float64} 要转换的浮点数。

```go
str := utils.F2s(123.45)
```

## S2f
<hr style="margin: 0;">

将字符串转换为浮点数。转换失败返回 `0.0`。

- `s` {string} 要转换的字符串。

```go
num := utils.S2f("123.45")
```

## B2s
<hr style="margin: 0;">

将布尔值转换为字符串（`"true"` 或 `"false"`）。

- `b` {bool} 要转换的布尔值。

```go
str := utils.B2s(true)
```

## S2b
<hr style="margin: 0;">

将字符串转换为布尔值。无法解析时返回 `false`。

- `s` {string} 要转换的字符串。

```go
b := utils.S2b("true")
```
