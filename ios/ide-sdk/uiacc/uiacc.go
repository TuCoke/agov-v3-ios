package uiacc

type Uiacc struct {
}

type UiObject struct {
}

// Rect 与 Android 版字段完全对齐。单位：物理像素。
type Rect struct {
	Left    int
	Right   int
	Top     int
	Bottom  int
	CenterX int
	CenterY int
	Width   int
	Height  int
}

func New(displayId ...int) *Uiacc {
	return nil
}

// Release 释放当前 Uiacc 对象持有的引用。
func (u *Uiacc) Release() {

}

// ----- 选择器：字符串类 -----

// Text 设置选择器的 text 属性
func (u *Uiacc) Text(v string) *Uiacc {
	return nil
}

// TextContains 设置选择器的 textContains 属性
func (u *Uiacc) TextContains(v string) *Uiacc {
	return nil
}

// TextStartsWith 设置选择器的 textStartsWith 属性
func (u *Uiacc) TextStartsWith(v string) *Uiacc {
	return nil
}

// TextEndsWith 设置选择器的 textEndsWith 属性
func (u *Uiacc) TextEndsWith(v string) *Uiacc {
	return nil
}

// TextMatches 设置选择器的 textMatches 属性
func (u *Uiacc) TextMatches(pattern string) *Uiacc {
	return nil
}

// Desc 设置选择器的 desc 属性
func (u *Uiacc) Desc(v string) *Uiacc {
	return nil
}

// DescContains 设置选择器的 descContains 属性
func (u *Uiacc) DescContains(v string) *Uiacc {
	return nil
}

// DescStartsWith 设置选择器的 descStartsWith 属性
func (u *Uiacc) DescStartsWith(v string) *Uiacc {
	return nil
}

// DescEndsWith 设置选择器的 descEndsWith 属性
func (u *Uiacc) DescEndsWith(v string) *Uiacc {
	return nil
}

// DescMatches 设置选择器的 descMatches 属性
func (u *Uiacc) DescMatches(pattern string) *Uiacc {
	return nil
}

// Id 设置选择器的 id 属性
func (u *Uiacc) Id(v string) *Uiacc {
	return nil
}

// IdContains 设置选择器的 idContains 属性
func (u *Uiacc) IdContains(v string) *Uiacc {
	return nil
}

// IdStartsWith 设置选择器的 idStartsWith 属性
func (u *Uiacc) IdStartsWith(v string) *Uiacc {
	return nil
}

// IdEndsWith 设置选择器的 idEndsWith 属性
func (u *Uiacc) IdEndsWith(v string) *Uiacc {
	return nil
}

// IdMatches 设置选择器的 idMatches 属性
func (u *Uiacc) IdMatches(pattern string) *Uiacc {
	return nil
}

// ClassName 设置选择器的 className 属性
func (u *Uiacc) ClassName(v string) *Uiacc {
	return nil
}

// ClassNameContains 设置选择器的 classNameContains 属性
func (u *Uiacc) ClassNameContains(v string) *Uiacc {
	return nil
}

// ClassNameStartsWith 设置选择器的 classNameStartsWith 属性
func (u *Uiacc) ClassNameStartsWith(v string) *Uiacc {
	return nil
}

// ClassNameEndsWith 设置选择器的 classNameEndsWith 属性
func (u *Uiacc) ClassNameEndsWith(v string) *Uiacc {
	return nil
}

// ClassNameMatches 设置选择器的 classNameMatches 属性
func (u *Uiacc) ClassNameMatches(pattern string) *Uiacc {
	return nil
}

// PackageName 设置选择器的 packageName 属性
func (u *Uiacc) PackageName(v string) *Uiacc {
	return nil
}

// PackageNameContains 设置选择器的 packageNameContains 属性
func (u *Uiacc) PackageNameContains(v string) *Uiacc {
	return nil
}

// PackageNameStartsWith 设置选择器的 packageNameStartsWith 属性
func (u *Uiacc) PackageNameStartsWith(v string) *Uiacc {
	return nil
}

// PackageNameEndsWith 设置选择器的 packageNameEndsWith 属性
func (u *Uiacc) PackageNameEndsWith(v string) *Uiacc {
	return nil
}

// PackageNameMatches 设置选择器的 packageNameMatches 属性
func (u *Uiacc) PackageNameMatches(pattern string) *Uiacc {
	return nil
}

// ----- 选择器：bounds（物理像素） -----

// Bounds 设置选择器的 bounds 属性
func (u *Uiacc) Bounds(left, top, right, bottom int) *Uiacc {
	return nil
}

// BoundsInside 设置选择器的 boundsInside 属性
func (u *Uiacc) BoundsInside(left, top, right, bottom int) *Uiacc {
	return nil
}

// BoundsContains 设置选择器的 boundsContains 属性
func (u *Uiacc) BoundsContains(left, top, right, bottom int) *Uiacc {
	return nil
}

// Clickable 设置选择器的 clickable 属性
func (u *Uiacc) Clickable(v bool) *Uiacc {
	return nil
}

// Selected 设置选择器的 selected 属性
func (u *Uiacc) Selected(v bool) *Uiacc {
	return nil
}

// Enabled 设置选择器的 enabled 属性
func (u *Uiacc) Enabled(v bool) *Uiacc {
	return nil
}

// Scrollable 设置选择器的 scrollable 属性
func (u *Uiacc) Scrollable(v bool) *Uiacc {
	return nil
}

// Editable 设置选择器的 editable 属性
func (u *Uiacc) Editable(v bool) *Uiacc {
	return nil
}

// Checked 设置选择器的 checked 属性
func (u *Uiacc) Checked(v bool) *Uiacc {
	return nil
}

// Password 设置选择器的 password 属性
func (u *Uiacc) Password(v bool) *Uiacc {
	return nil
}

// Index 设置选择器的 index 属性
func (u *Uiacc) Index(v int) *Uiacc {
	return nil
}

// Click 点击屏幕上的文本（先按 text 匹配，未命中再按 desc 匹配）
func (u *Uiacc) Click(text string) bool {
	return false
}

// WaitFor 等待控件出现并返回节点对象
// timeout 单位为毫秒，0 代表无限等待，超时返回 nil。
func (u *Uiacc) WaitFor(timeout int) *UiObject {
	return nil
}

// FindOnce 查找第一个符合条件的节点，返回它在查询瞬间的属性快照；
func (u *Uiacc) FindOnce() *UiObject {
	return nil
}

// Find 查找所有符合条件的节点，返回它们在查询瞬间的属性快照数组。
func (u *Uiacc) Find() []*UiObject {
	return nil
}

// Click 点击该控件，并返回是否点击成功
func (n *UiObject) Click() bool {
	return false
}

// GetClickable 获取控件的 clickable 属性
func (n *UiObject) GetClickable() bool { return false }

// GetSelected 获取控件的 selected 属性
func (n *UiObject) GetSelected() bool { return false }

// GetEnabled 获取控件的 enabled 属性
func (n *UiObject) GetEnabled() bool { return false }

// GetScrollable 获取控件的 scrollable 属性
func (n *UiObject) GetScrollable() bool { return false }

// GetEditable 获取控件的 editable 属性
func (n *UiObject) GetEditable() bool { return false }

// GetChecked 获取控件的 checked 属性
func (n *UiObject) GetChecked() bool { return false }

// GetPassword 获取控件的 password 属性
func (n *UiObject) GetPassword() bool { return false }

// GetChildCount 获取控件的子控件数目
func (n *UiObject) GetChildCount() int { return 0 }

// GetIndex 获取控件在父控件中的索引
func (n *UiObject) GetIndex() int { return 0 }

// GetBounds 获取控件在屏幕上的范围（物理像素）
func (n *UiObject) GetBounds() Rect {
	return Rect{}
}

// GetBoundsInParent 获取控件在父控件中的范围（物理像素）
func (n *UiObject) GetBoundsInParent() Rect {
	return Rect{}
}

// GetId 获取控件的 accessibilityIdentifier
func (n *UiObject) GetId() string { return "" }

// GetText 获取控件的文本内容
func (n *UiObject) GetText() string { return "" }

// GetDesc 获取控件的描述内容（iOS 把 accessibilityValue 对齐到安卓的 contentDescription）
func (n *UiObject) GetDesc() string { return "" }

// GetPackageName 获取控件的包名
func (n *UiObject) GetPackageName() string { return "" }

// GetClassName 获取控件的类名（class2 为空时回退到 role）
func (n *UiObject) GetClassName() string { return "" }

func (n *UiObject) ToString() string { return "" }

func (a *Uiacc) Checkable(value bool) (r0 *Uiacc) { return }

func (a *Uiacc) MultiLine(value bool) (r0 *Uiacc) { return }

func (a *Uiacc) Visible(value bool) (r0 *Uiacc) { return }

func (u *UiObject) IsValid() (r0 bool) { return }

func (u *UiObject) ClickCenter() (r0 bool) { return }

func (u *UiObject) ClickLongClick() (r0 bool) { return }

func (u *UiObject) Copy() (r0 bool) { return }

func (u *UiObject) Cut() (r0 bool) { return }

func (u *UiObject) Paste() (r0 bool) { return }

func (u *UiObject) ScrollForward() (r0 bool) { return }

func (u *UiObject) ScrollBackward() (r0 bool) { return }

func (u *UiObject) Show() (r0 bool) { return }

func (u *UiObject) SetSelection(start, end int) (r0 bool) { return }

func (u *UiObject) SetText(str string) (r0 bool) { return }

func (u *UiObject) GetCheckable() (r0 bool) { return }

func (u *UiObject) GetMultiLine() (r0 bool) { return }

func (u *UiObject) GetVisible() (r0 bool) { return }

func (u *UiObject) GetAccessibilityFocused() (r0 bool) { return }

func (u *UiObject) GetParent() (r0 *UiObject) { return }

func (u *UiObject) GetChild(index int) (r0 *UiObject) { return }

func (u *UiObject) GetChildren() (r0 []*UiObject) { return }

func (u *UiObject) GetSiblings() (r0 []*UiObject) { return }
