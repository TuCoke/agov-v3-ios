# uiacc - 节点操作（iOS）
---

提供基于 iOS 辅助功能（Accessibility）的控件定位与基础交互能力。

## Rect
<hr style="margin: 0;">

`uiacc.Rect` 与 Android 版字段对齐，**单位为物理像素**（px）。

| **字段名**  | **类型** | **说明** |
|-------------|----------|----------|
| `Left`      | `int`    | 左边界 |
| `Right`     | `int`    | 右边界 |
| `Top`       | `int`    | 上边界 |
| `Bottom`    | `int`    | 下边界 |
| `CenterX`   | `int`    | 中心 X |
| `CenterY`   | `int`    | 中心 Y |
| `Width`     | `int`    | 宽度 |
| `Height`    | `int`    | 高度 |

## New
<hr style="margin: 0;">

创建一个 `*Uiacc` 实例。

```go
acc := uiacc.New()
defer acc.Release()
```

## *Uiacc.Release
<hr style="margin: 0;">

释放当前 `Uiacc` 对象持有的引用。

```go
acc := uiacc.New()
acc.Release()
```

## 选择器（Selector）
<hr style="margin: 0;">

选择器方法会返回 `*Uiacc`，支持链式调用，最终通常配合 `WaitFor` / `FindOnce` / `Find` 使用。

### 文本类

## *Uiacc.Text
<hr style="margin: 0;">

设置选择器的 `text` 属性。

- `v` {string} 文本值

```go
obj := acc.Text("登录").FindOnce()
```

## *Uiacc.TextContains
<hr style="margin: 0;">

设置选择器的 `textContains` 属性。

- `v` {string} 包含的文本片段

```go
obj := acc.TextContains("登录").FindOnce()
```

## *Uiacc.TextStartsWith
<hr style="margin: 0;">

设置选择器的 `textStartsWith` 属性。

- `v` {string} 前缀

```go
obj := acc.TextStartsWith("登").FindOnce()
```

## *Uiacc.TextEndsWith
<hr style="margin: 0;">

设置选择器的 `textEndsWith` 属性。

- `v` {string} 后缀

```go
obj := acc.TextEndsWith("录").FindOnce()
```

## *Uiacc.TextMatches
<hr style="margin: 0;">

设置选择器的 `textMatches` 属性（正则匹配）。

- `pattern` {string} 正则表达式

```go
obj := acc.TextMatches("^登.*录$").FindOnce()
```

## *Uiacc.Desc
<hr style="margin: 0;">

设置选择器的 `desc` 属性。

- `v` {string} 描述文本

```go
obj := acc.Desc("确认").FindOnce()
```

## *Uiacc.DescContains
<hr style="margin: 0;">

设置选择器的 `descContains` 属性。

- `v` {string} 描述包含片段

```go
obj := acc.DescContains("确认").FindOnce()
```

## *Uiacc.DescStartsWith
<hr style="margin: 0;">

设置选择器的 `descStartsWith` 属性。

- `v` {string} 描述前缀

```go
obj := acc.DescStartsWith("确").FindOnce()
```

## *Uiacc.DescEndsWith
<hr style="margin: 0;">

设置选择器的 `descEndsWith` 属性。

- `v` {string} 描述后缀

```go
obj := acc.DescEndsWith("认").FindOnce()
```

## *Uiacc.DescMatches
<hr style="margin: 0;">

设置选择器的 `descMatches` 属性（正则匹配）。

- `pattern` {string} 正则表达式

```go
obj := acc.DescMatches("^确.*认$").FindOnce()
```

## *Uiacc.Id
<hr style="margin: 0;">

设置选择器的 `id` 属性。

- `v` {string} id 值

```go
obj := acc.Id("login_button").FindOnce()
```

## *Uiacc.IdContains
<hr style="margin: 0;">

设置选择器的 `idContains` 属性。

- `v` {string} id 包含片段

```go
obj := acc.IdContains("login").FindOnce()
```

## *Uiacc.IdStartsWith
<hr style="margin: 0;">

设置选择器的 `idStartsWith` 属性。

- `v` {string} id 前缀

```go
obj := acc.IdStartsWith("login_").FindOnce()
```

## *Uiacc.IdEndsWith
<hr style="margin: 0;">

设置选择器的 `idEndsWith` 属性。

- `v` {string} id 后缀

```go
obj := acc.IdEndsWith("_button").FindOnce()
```

## *Uiacc.IdMatches
<hr style="margin: 0;">

设置选择器的 `idMatches` 属性（正则匹配）。

- `pattern` {string} 正则表达式

```go
obj := acc.IdMatches("^login_.*$").FindOnce()
```

## *Uiacc.ClassName
<hr style="margin: 0;">

设置选择器的 `className` 属性。

- `v` {string} 类名

```go
obj := acc.ClassName("UIButton").FindOnce()
```

## *Uiacc.ClassNameContains
<hr style="margin: 0;">

设置选择器的 `classNameContains` 属性。

- `v` {string} 类名包含片段

```go
obj := acc.ClassNameContains("Button").FindOnce()
```

## *Uiacc.ClassNameStartsWith
<hr style="margin: 0;">

设置选择器的 `classNameStartsWith` 属性。

- `v` {string} 类名前缀

```go
obj := acc.ClassNameStartsWith("UI").FindOnce()
```

## *Uiacc.ClassNameEndsWith
<hr style="margin: 0;">

设置选择器的 `classNameEndsWith` 属性。

- `v` {string} 类名后缀

```go
obj := acc.ClassNameEndsWith("Button").FindOnce()
```

## *Uiacc.ClassNameMatches
<hr style="margin: 0;">

设置选择器的 `classNameMatches` 属性（正则匹配）。

- `pattern` {string} 正则表达式

```go
obj := acc.ClassNameMatches("^UI.*Button$").FindOnce()
```

## *Uiacc.PackageName
<hr style="margin: 0;">

设置选择器的 `packageName` 属性。

- `v` {string} 包名

```go
obj := acc.PackageName("com.example.ios").FindOnce()
```

## *Uiacc.PackageNameContains
<hr style="margin: 0;">

设置选择器的 `packageNameContains` 属性。

- `v` {string} 包名包含片段

```go
obj := acc.PackageNameContains("example").FindOnce()
```

## *Uiacc.PackageNameStartsWith
<hr style="margin: 0;">

设置选择器的 `packageNameStartsWith` 属性。

- `v` {string} 包名前缀

```go
obj := acc.PackageNameStartsWith("com.example").FindOnce()
```

## *Uiacc.PackageNameEndsWith
<hr style="margin: 0;">

设置选择器的 `packageNameEndsWith` 属性。

- `v` {string} 包名后缀

```go
obj := acc.PackageNameEndsWith(".ios").FindOnce()
```

## *Uiacc.PackageNameMatches
<hr style="margin: 0;">

设置选择器的 `packageNameMatches` 属性（正则匹配）。

- `pattern` {string} 正则表达式

```go
obj := acc.PackageNameMatches("^com\\.example\\..*$").FindOnce()
```

### bounds（物理像素）

## *Uiacc.Bounds
<hr style="margin: 0;">

设置选择器的 `bounds` 属性。

- `left, top, right, bottom` {int} 边界（物理像素）

```go
obj := acc.Bounds(0, 0, 100, 100).FindOnce()
```

## *Uiacc.BoundsInside
<hr style="margin: 0;">

设置选择器的 `boundsInside` 属性。

- `left, top, right, bottom` {int} 内部范围（物理像素）

```go
obj := acc.BoundsInside(0, 0, 500, 500).FindOnce()
```

## *Uiacc.BoundsContains
<hr style="margin: 0;">

设置选择器的 `boundsContains` 属性。

- `left, top, right, bottom` {int} 包含范围（物理像素）

```go
obj := acc.BoundsContains(50, 50, 300, 300).FindOnce()
```

### 布尔/数值类

## *Uiacc.Clickable
<hr style="margin: 0;">

设置选择器的 `clickable` 属性。

- `v` {bool}

```go
obj := acc.Clickable(true).FindOnce()
```

## *Uiacc.Selected
<hr style="margin: 0;">

设置选择器的 `selected` 属性。

- `v` {bool}

```go
obj := acc.Selected(true).FindOnce()
```

## *Uiacc.Enabled
<hr style="margin: 0;">

设置选择器的 `enabled` 属性。

- `v` {bool}

```go
obj := acc.Enabled(true).FindOnce()
```

## *Uiacc.Scrollable
<hr style="margin: 0;">

设置选择器的 `scrollable` 属性。

- `v` {bool}

```go
obj := acc.Scrollable(true).FindOnce()
```

## *Uiacc.Editable
<hr style="margin: 0;">

设置选择器的 `editable` 属性。

- `v` {bool}

```go
obj := acc.Editable(true).FindOnce()
```

## *Uiacc.Checked
<hr style="margin: 0;">

设置选择器的 `checked` 属性。

- `v` {bool}

```go
obj := acc.Checked(true).FindOnce()
```

## *Uiacc.Password
<hr style="margin: 0;">

设置选择器的 `password` 属性。

- `v` {bool}

```go
obj := acc.Password(true).FindOnce()
```

## *Uiacc.Index
<hr style="margin: 0;">

设置选择器的 `index` 属性。

- `v` {int}

```go
obj := acc.Index(0).FindOnce()
```

## 查找与等待
<hr style="margin: 0;">

## *Uiacc.Click
<hr style="margin: 0;">

点击屏幕上的文本。iOS 版逻辑为：**先按 `text` 匹配，未命中再按 `desc` 匹配**。

- `text` {string} 目标文本

```go
ok := acc.Click("确定")
```

## *Uiacc.WaitFor
<hr style="margin: 0;">

等待控件出现并返回节点对象。

- `timeout` {int} 超时时间（毫秒）。`0` 表示无限等待，超时返回 `nil`

```go
obj := acc.Text("登录").WaitFor(3000)
```

## *Uiacc.FindOnce
<hr style="margin: 0;">

查找第一个符合条件的节点，返回它在查询瞬间的属性快照（找不到返回 `nil`）。

```go
obj := acc.Text("登录").FindOnce()
```

## *Uiacc.Find
<hr style="margin: 0;">

查找所有符合条件的节点，返回它们在查询瞬间的属性快照数组。

```go
objs := acc.TextContains("登录").Find()
```

## 节点对象（UiObject）
<hr style="margin: 0;">

## *UiObject.Click
<hr style="margin: 0;">

点击该控件，并返回是否点击成功。

```go
obj := acc.Text("登录").WaitFor(3000)
if obj != nil {
  ok := obj.Click()
  fmt.Println("点击成功:", ok)
}
```

## *UiObject.GetBounds / GetBoundsInParent
<hr style="margin: 0;">

获取控件范围，单位为物理像素（px）。

```go
rect := obj.GetBounds()
rect2 := obj.GetBoundsInParent()
fmt.Printf("控件范围: %v\n", rect)
fmt.Printf("控件在父控件中的范围: %v\n", rect2)
```

## *UiObject.GetId
<hr style="margin: 0;">

获取控件的 `accessibilityIdentifier`。

```go
id := obj.GetId()
fmt.Println("控件 ID:", id)
```

## *UiObject.GetDesc
<hr style="margin: 0;">

获取控件的描述内容。iOS 版将 `accessibilityValue` 对齐到 Android 的 `contentDescription` 语义。

```go
desc := obj.GetDesc()
fmt.Println("控件描述内容:", desc)
```

## *UiObject.GetClassName
<hr style="margin: 0;">

获取控件的类名：当 `class2` 为空时回退到 `role`。

```go
cls := obj.GetClassName()
fmt.Println("控件类名:", cls)
```

## *UiObject.GetClickable
<hr style="margin: 0;">

获取控件的 `clickable` 属性。

```go
clickable := obj.GetClickable()
fmt.Println("控件是否可点击:", clickable)
```

## *UiObject.GetSelected
<hr style="margin: 0;">

获取控件的 `selected` 属性。

```go
selected := obj.GetSelected()
fmt.Println("控件是否被选中:", selected)
```

## *UiObject.GetEnabled
<hr style="margin: 0;">

获取控件的 `enabled` 属性。

```go
enabled := obj.GetEnabled()
fmt.Println("控件是否启用:", enabled)
```

## *UiObject.GetScrollable
<hr style="margin: 0;">

获取控件的 `scrollable` 属性。

```go
scrollable := obj.GetScrollable()
fmt.Println("控件是否可滚动:", scrollable)
```

## *UiObject.GetEditable
<hr style="margin: 0;">

获取控件的 `editable` 属性。

```go
editable := obj.GetEditable()
fmt.Println("控件是否可编辑:", editable)
```

## *UiObject.GetChecked
<hr style="margin: 0;">

获取控件的 `checked` 属性。

```go
checked := obj.GetChecked()
fmt.Println("控件是否被勾选:", checked)
```

## *UiObject.GetPassword
<hr style="margin: 0;">

获取控件的 `password` 属性。

```go
password := obj.GetPassword()
fmt.Println("控件是否为密码字段:", password)
```

## *UiObject.GetChildCount
<hr style="margin: 0;">

获取控件的子控件数目。

```go
childCount := obj.GetChildCount()
fmt.Println("子控件数量:", childCount)
```

## *UiObject.GetIndex
<hr style="margin: 0;">

获取控件在父控件中的索引。

```go
index := obj.GetIndex()
fmt.Println("控件在父控件中的索引:", index)
```

## *UiObject.GetText
<hr style="margin: 0;">

获取控件的文本内容。

```go
text := obj.GetText()
fmt.Println("控件文本内容:", text)
```

## *UiObject.GetPackageName
<hr style="margin: 0;">

获取控件的包名。

```go
packageName := obj.GetPackageName()
fmt.Println("控件包名:", packageName)
```

## *UiObject.ToString
<hr style="margin: 0;">

将节点对象转文本。

```go
str := obj.ToString()
fmt.Println("节点文本:", str)
```