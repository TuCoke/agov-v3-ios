# ime - 输入法与剪贴板
---
ime 模块提供剪贴板读写以及向当前焦点控件输入文本等能力。

## InputText
<hr style="margin: 0;">

向当前焦点控件输入文本。

- `text` {string} 要输入的文本。

```go
ime.InputText("Hello, World!")
```

## GetClipText
<hr style="margin: 0;">

获取剪贴板文本内容。

```go
text := ime.GetClipText()
fmt.Println("剪贴板:", text)
```

## SetClipText
<hr style="margin: 0;">

设置剪贴板文本内容。

- `text` {string} 要写入的文本。

**返回** {bool} 是否设置成功。

```go
ime.SetClipText("要复制的内容")
```
