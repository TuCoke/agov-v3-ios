package uiacc

type Rect = struct {
	Left    int
	Right   int
	Top     int
	Bottom  int
	CenterX int
	CenterY int
	Width   int
	Height  int
}

type Uiacc struct{}

type UiObject struct{}

// New 创建节点查询对象，返回 *Uiacc。
//
// 参数：
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。安卓虚拟屏节点需 Android 11 及以上。
func New(displayId ...int) (r0 *Uiacc) { return }

// Text 设置选择器的 text 属性。
//
// 参数：
//   - value：文本值。
func (a *Uiacc) Text(value string) (r0 *Uiacc) { return }

// TextContains 设置选择器的 textContains 属性。
//
// 参数：
//   - value：包含的文本值。
func (a *Uiacc) TextContains(value string) (r0 *Uiacc) { return }

// TextStartsWith 设置选择器的 textStartsWith 属性。
//
// 参数：
//   - value：以此文本开头。
func (a *Uiacc) TextStartsWith(value string) (r0 *Uiacc) { return }

// TextEndsWith 设置选择器的 textEndsWith 属性。
//
// 参数：
//   - value：以此文本结尾。
func (a *Uiacc) TextEndsWith(value string) (r0 *Uiacc) { return }

// TextMatches 设置选择器的 textMatches 属性，用于匹配符合指定正则表达式的控件。
//
// 参数：
//   - value：正则表达式。
func (a *Uiacc) TextMatches(value string) (r0 *Uiacc) { return }

// Desc 按控件描述筛选（iOS 为无障碍 value）。
//
// 参数：
//   - value：描述的文本值。
func (a *Uiacc) Desc(value string) (r0 *Uiacc) { return }

// DescContains 设置选择器的 descContains 属性，用于匹配描述包含指定文本的控件。
//
// 参数：
//   - value：包含的描述文本值。
func (a *Uiacc) DescContains(value string) (r0 *Uiacc) { return }

// DescStartsWith 设置选择器的 descStartsWith 属性，用于匹配描述以指定文本开头的控件。
//
// 参数：
//   - value：描述文本的开头。
func (a *Uiacc) DescStartsWith(value string) (r0 *Uiacc) { return }

// DescEndsWith 设置选择器的 descEndsWith 属性，用于匹配描述以指定文本结尾的控件。
//
// 参数：
//   - value：描述文本的结尾。
func (a *Uiacc) DescEndsWith(value string) (r0 *Uiacc) { return }

// DescMatches 设置选择器的 descMatches 属性，用于匹配描述符合指定正则表达式的控件。
//
// 参数：
//   - value：正则表达式。
func (a *Uiacc) DescMatches(value string) (r0 *Uiacc) { return }

// Id 设置选择器的 id 属性，用于匹配 ID 等于指定值的控件。
//
// 参数：
//   - value：ID 值。
func (a *Uiacc) Id(value string) (r0 *Uiacc) { return }

// IdContains 设置选择器的 idContains 属性，用于匹配 ID 包含指定值的控件。
//
// 参数：
//   - value：包含的 ID 值。
func (a *Uiacc) IdContains(value string) (r0 *Uiacc) { return }

// IdStartsWith 设置选择器的 idStartsWith 属性，用于匹配 ID 以指定值开头的控件。
//
// 参数：
//   - value：ID 的开头值。
func (a *Uiacc) IdStartsWith(value string) (r0 *Uiacc) { return }

// IdEndsWith 设置选择器的 idEndsWith 属性，用于匹配 ID 以指定值结尾的控件。
//
// 参数：
//   - value：ID 的结尾值。
func (a *Uiacc) IdEndsWith(value string) (r0 *Uiacc) { return }

// IdMatches 设置选择器的 idMatches 属性，用于匹配 ID 符合指定正则表达式的控件。
//
// 参数：
//   - value：正则表达式。
func (a *Uiacc) IdMatches(value string) (r0 *Uiacc) { return }

// ClassName 设置选择器的 className 属性，用于匹配类名等于指定值的控件。
//
// 参数：
//   - value：类名的值。
func (a *Uiacc) ClassName(value string) (r0 *Uiacc) { return }

// ClassNameContains 设置选择器的 classNameContains 属性，用于匹配类名包含指定值的控件。
//
// 参数：
//   - value：包含的类名值。
func (a *Uiacc) ClassNameContains(value string) (r0 *Uiacc) { return }

// ClassNameStartsWith 设置选择器的 classNameStartsWith 属性，用于匹配类名以指定值开头的控件。
//
// 参数：
//   - value：类名的开头值。
func (a *Uiacc) ClassNameStartsWith(value string) (r0 *Uiacc) { return }

// ClassNameEndsWith 设置选择器的 classNameEndsWith 属性，用于匹配类名以指定值结尾的控件。
//
// 参数：
//   - value：类名的结尾值。
func (a *Uiacc) ClassNameEndsWith(value string) (r0 *Uiacc) { return }

// ClassNameMatches 设置选择器的 classNameMatches 属性，用于匹配类名符合指定正则表达式的控件。
//
// 参数：
//   - value：正则表达式。
func (a *Uiacc) ClassNameMatches(value string) (r0 *Uiacc) { return }

// PackageName 按应用标识筛选（安卓包名／iOS Bundle ID）。
//
// 参数：
//   - value：包名的值。
func (a *Uiacc) PackageName(value string) (r0 *Uiacc) { return }

// PackageNameContains 设置选择器的 packageNameContains 属性，用于匹配包名包含指定值的控件。
//
// 参数：
//   - value：包含的包名值。
func (a *Uiacc) PackageNameContains(value string) (r0 *Uiacc) { return }

// PackageNameStartsWith 设置选择器的 packageNameStartsWith 属性，用于匹配包名以指定值开头的控件。
//
// 参数：
//   - value：包名的开头值。
func (a *Uiacc) PackageNameStartsWith(value string) (r0 *Uiacc) { return }

// PackageNameEndsWith 设置选择器的 packageNameEndsWith 属性，用于匹配包名以指定值结尾的控件。
//
// 参数：
//   - value：包名的结尾值。
func (a *Uiacc) PackageNameEndsWith(value string) (r0 *Uiacc) { return }

// PackageNameMatches 设置选择器的 packageNameMatches 属性，用于匹配包名符合指定正则表达式的控件。
//
// 参数：
//   - value：正则表达式。
func (a *Uiacc) PackageNameMatches(value string) (r0 *Uiacc) { return }

// Bounds 设置选择器的 bounds 属性，用于匹配控件在屏幕上的范围。
//
// 参数：
//   - left：控件的屏幕边界。
//   - top：控件的屏幕边界。
//   - right：控件的屏幕边界。
//   - bottom：控件的屏幕边界。
func (a *Uiacc) Bounds(left, top, right, bottom int) (r0 *Uiacc) { return }

// BoundsInside 匹配边界完全位于指定区域内的控件。
//
// 参数：
//   - left：屏幕内的范围。
//   - top：屏幕内的范围。
//   - right：屏幕内的范围。
//   - bottom：屏幕内的范围。
func (a *Uiacc) BoundsInside(left, top, right, bottom int) (r0 *Uiacc) { return }

// BoundsContains 匹配边界包含指定区域的控件。
//
// 参数：
//   - left：包含的范围。
//   - top：包含的范围。
//   - right：包含的范围。
//   - bottom：包含的范围。
func (a *Uiacc) BoundsContains(left, top, right, bottom int) (r0 *Uiacc) { return }

// Clickable 设置选择器的 clickable 属性，用于匹配控件是否可点击。
//
// 参数：
//   - value：是否可点击。
func (a *Uiacc) Clickable(value bool) (r0 *Uiacc) { return }

// Checkable 设置选择器的 checkable 属性，用于匹配控件是否可选中。
//
// 参数：
//   - value：是否可选中。
func (a *Uiacc) Checkable(value bool) (r0 *Uiacc) { return }

// Selected 设置选择器的 selected 属性，用于匹配控件是否被选中。
//
// 参数：
//   - value：是否被选中。
func (a *Uiacc) Selected(value bool) (r0 *Uiacc) { return }

// Enabled 设置选择器的 enabled 属性，用于匹配控件是否启用。
//
// 参数：
//   - value：是否启用。
func (a *Uiacc) Enabled(value bool) (r0 *Uiacc) { return }

// Scrollable 设置选择器的 scrollable 属性，用于匹配控件是否可滚动。
//
// 参数：
//   - value：是否可滚动。
func (a *Uiacc) Scrollable(value bool) (r0 *Uiacc) { return }

// Editable 设置选择器的 editable 属性，用于匹配控件是否可编辑。
//
// 参数：
//   - value：是否可编辑。
func (a *Uiacc) Editable(value bool) (r0 *Uiacc) { return }

// MultiLine 按控件是否多行筛选；iOS 按控件类型判断。
//
// 参数：
//   - value：是否多行。
func (a *Uiacc) MultiLine(value bool) (r0 *Uiacc) { return }

// Checked 设置选择器的 checked 属性，用于匹配控件是否被勾选。
//
// 参数：
//   - value：是否勾选。
func (a *Uiacc) Checked(value bool) (r0 *Uiacc) { return }

// Index 设置选择器的 index 属性，用于匹配控件在父控件中的索引。
//
// 参数：
//   - value：索引值。
func (a *Uiacc) Index(value int) (r0 *Uiacc) { return }

// Visible 按控件是否可见筛选；iOS 按屏幕范围判断。
//
// 参数：
//   - value：是否可见。
func (a *Uiacc) Visible(value bool) (r0 *Uiacc) { return }

// Password 设置选择器的 password 属性，用于匹配控件是否为密码字段。
//
// 参数：
//   - value：是否为密码字段。
func (a *Uiacc) Password(value bool) (r0 *Uiacc) { return }

// Click 点击屏幕上的文本。
//
// 参数：
//   - text：目标文本。
func (a *Uiacc) Click(text string) (r0 bool) { return }

// WaitFor 等待控件出现，返回 *UiObject；超时返回 nil。
//
// 参数：
//   - timeout：超时时间（毫秒）。0 表示无限等待。
func (a *Uiacc) WaitFor(timeout int) (r0 *UiObject) { return }

// FindOnce 查找首个符合条件的控件，返回 *UiObject；未找到返回 nil。
func (a *Uiacc) FindOnce() (r0 *UiObject) { return }

// Find 查找符合条件的控件，返回 []*UiObject。
func (a *Uiacc) Find() (r0 []*UiObject) { return }

// IsValid 判断节点是否仍可用，失效返回 false；有效不保证操作成功。
func (u *UiObject) IsValid() (r0 bool) { return }

// Click 调用节点的原生点击操作，返回是否成功。
func (u *UiObject) Click() (r0 bool) { return }

// ClickCenter 使用控件坐标点击该控件的中点。
func (u *UiObject) ClickCenter() (r0 bool) { return }

// ClickLongClick 调用节点的原生长按操作，返回是否成功。
func (u *UiObject) ClickLongClick() (r0 bool) { return }

// Copy 复制输入框中已选中的文字，返回是否成功。
func (u *UiObject) Copy() (r0 bool) { return }

// Cut 剪切输入框中已选中的文字，返回是否成功；iOS 需先聚焦。
func (u *UiObject) Cut() (r0 bool) { return }

// Paste 向输入框粘贴剪贴板文本，返回是否成功；iOS 需先聚焦。
func (u *UiObject) Paste() (r0 bool) { return }

// ScrollForward 调用节点的向前滚动操作，返回是否成功。
func (u *UiObject) ScrollForward() (r0 bool) { return }

// ScrollBackward 调用节点的向后滚动操作，返回是否成功。
func (u *UiObject) ScrollBackward() (r0 bool) { return }

// Show 将控件滚动到可见位置，返回是否成功。
func (u *UiObject) Show() (r0 bool) { return }

// SetSelection 设置输入框的文字选区，返回是否成功。索引按 UTF-16 计算。
//
// 参数：
//   - start：选中内容的起始位置。
//   - end：选中内容的结束位置。
func (u *UiObject) SetSelection(start, end int) (r0 bool) { return }

// SetText 设置输入框文本，返回是否成功。
//
// 参数：
//   - str：文本内容。
func (u *UiObject) SetText(str string) (r0 bool) { return }

// GetClickable 获取控件的 clickable 属性。
func (u *UiObject) GetClickable() (r0 bool) { return }

// GetCheckable 获取控件的 checkable 属性。
func (u *UiObject) GetCheckable() (r0 bool) { return }

// GetSelected 获取控件的 selected 属性。
func (u *UiObject) GetSelected() (r0 bool) { return }

// GetEnabled 获取控件的 enabled 属性。
func (u *UiObject) GetEnabled() (r0 bool) { return }

// GetScrollable 获取控件的 scrollable 属性。
func (u *UiObject) GetScrollable() (r0 bool) { return }

// GetEditable 获取控件的 editable 属性。
func (u *UiObject) GetEditable() (r0 bool) { return }

// GetMultiLine 获取控件的 multiLine 属性。
func (u *UiObject) GetMultiLine() (r0 bool) { return }

// GetChecked 获取控件的 checked 属性。
func (u *UiObject) GetChecked() (r0 bool) { return }

// GetVisible 获取控件的 visible 属性。
func (u *UiObject) GetVisible() (r0 bool) { return }

// GetPassword 获取控件的 password 属性。
func (u *UiObject) GetPassword() (r0 bool) { return }

// GetAccessibilityFocused 获取控件的 AccessibilityFocused 属性。
func (u *UiObject) GetAccessibilityFocused() (r0 bool) { return }

// GetChildCount 获取控件的子控件数目。
func (u *UiObject) GetChildCount() (r0 int) { return }

// GetIndex 获取控件在父控件中的索引。
func (u *UiObject) GetIndex() (r0 int) { return }

// GetBounds 获取控件在屏幕上的范围。
func (u *UiObject) GetBounds() (r0 Rect) { return }

// GetBoundsInParent 获取控件在父控件中的范围。
func (u *UiObject) GetBoundsInParent() (r0 Rect) { return }

// GetId 获取控件的 ID。
func (u *UiObject) GetId() (r0 string) { return }

// GetText 获取控件的文本内容。
func (u *UiObject) GetText() (r0 string) { return }

// GetDesc 获取控件描述（iOS 为无障碍 value）。
func (u *UiObject) GetDesc() (r0 string) { return }

// GetPackageName 获取应用标识（安卓包名／iOS Bundle ID）。
func (u *UiObject) GetPackageName() (r0 string) { return }

// GetClassName 获取控件的类名。
func (u *UiObject) GetClassName() (r0 string) { return }

// GetParent 获取控件的父控件。
func (u *UiObject) GetParent() (r0 *UiObject) { return }

// GetChild 获取控件的指定索引的子控件。
//
// 参数：
//   - index：子控件的索引。
func (u *UiObject) GetChild(index int) (r0 *UiObject) { return }

// GetChildren 获取控件的所有子控件，返回 []*UiObject。
func (u *UiObject) GetChildren() (r0 []*UiObject) { return }

// ToString 将节点对象转文本。
func (u *UiObject) ToString() (r0 string) { return }

// Release 释放节点查询对象，已取得的节点随之失效。
func (a *Uiacc) Release() {}

// GetSiblings 获取同一父控件下的其他兄弟控件，返回 []*UiObject，不包含自身。
func (u *UiObject) GetSiblings() (r0 []*UiObject) { return }
