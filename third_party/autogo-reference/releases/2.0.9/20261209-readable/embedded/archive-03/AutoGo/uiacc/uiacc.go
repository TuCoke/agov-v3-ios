// Package uiacc 提供双平台无障碍节点查询和操作。
package uiacc

import "github.com/Dasongzi1366/AutoGo/core"

type Rect = core.UiaccRect
type Uiacc struct{ backend *core.UiaccBackend }

// UiObject 包含节点快照；关系查询始终基于同一份树。
type UiObject struct{ *core.UiaccNode }

func wrapQuery(q *core.UiaccBackend) *Uiacc {
	if q == nil {
		return nil
	}
	return &Uiacc{backend: q}
}
func wrapNode(n *core.UiaccNode) *UiObject {
	if n == nil {
		return nil
	}
	return &UiObject{UiaccNode: n}
}
func wrapNodes(ns []*core.UiaccNode) []*UiObject {
	if len(ns) == 0 {
		return nil
	}
	out := make([]*UiObject, 0, len(ns))
	for _, n := range ns {
		if n != nil {
			out = append(out, wrapNode(n))
		}
	}
	return out
}
func New(displayId ...int) *Uiacc { return wrapQuery(core.NewUiaccBackend(displayId...)) }

func (a *Uiacc) Text(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Text(value))
}

func (a *Uiacc) TextContains(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.TextContains(value))
}

func (a *Uiacc) TextStartsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.TextStartsWith(value))
}

func (a *Uiacc) TextEndsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.TextEndsWith(value))
}

func (a *Uiacc) TextMatches(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.TextMatches(value))
}

func (a *Uiacc) Desc(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Desc(value))
}

func (a *Uiacc) DescContains(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.DescContains(value))
}

func (a *Uiacc) DescStartsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.DescStartsWith(value))
}

func (a *Uiacc) DescEndsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.DescEndsWith(value))
}

func (a *Uiacc) DescMatches(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.DescMatches(value))
}

func (a *Uiacc) Id(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Id(value))
}

func (a *Uiacc) IdContains(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.IdContains(value))
}

func (a *Uiacc) IdStartsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.IdStartsWith(value))
}

func (a *Uiacc) IdEndsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.IdEndsWith(value))
}

func (a *Uiacc) IdMatches(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.IdMatches(value))
}

func (a *Uiacc) ClassName(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.ClassName(value))
}

func (a *Uiacc) ClassNameContains(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.ClassNameContains(value))
}

func (a *Uiacc) ClassNameStartsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.ClassNameStartsWith(value))
}

func (a *Uiacc) ClassNameEndsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.ClassNameEndsWith(value))
}

func (a *Uiacc) ClassNameMatches(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.ClassNameMatches(value))
}

func (a *Uiacc) PackageName(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.PackageName(value))
}

func (a *Uiacc) PackageNameContains(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.PackageNameContains(value))
}

func (a *Uiacc) PackageNameStartsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.PackageNameStartsWith(value))
}

func (a *Uiacc) PackageNameEndsWith(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.PackageNameEndsWith(value))
}

func (a *Uiacc) PackageNameMatches(value string) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.PackageNameMatches(value))
}

func (a *Uiacc) Bounds(left, top, right, bottom int) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Bounds(left, top, right, bottom))
}

func (a *Uiacc) BoundsInside(left, top, right, bottom int) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.BoundsInside(left, top, right, bottom))
}

func (a *Uiacc) BoundsContains(left, top, right, bottom int) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.BoundsContains(left, top, right, bottom))
}

func (a *Uiacc) Clickable(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Clickable(value))
}

func (a *Uiacc) Checkable(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Checkable(value))
}

func (a *Uiacc) Selected(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Selected(value))
}

func (a *Uiacc) Enabled(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Enabled(value))
}

func (a *Uiacc) Scrollable(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Scrollable(value))
}

func (a *Uiacc) Editable(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Editable(value))
}

func (a *Uiacc) MultiLine(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.MultiLine(value))
}

func (a *Uiacc) Checked(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Checked(value))
}

func (a *Uiacc) Index(value int) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Index(value))
}

func (a *Uiacc) Visible(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Visible(value))
}

func (a *Uiacc) Password(value bool) *Uiacc {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapQuery(a.backend.Password(value))
}

func (a *Uiacc) Click(text string) bool {
	if a == nil || a.backend == nil {
		return false
	}
	return a.backend.Click(text)
}

func (a *Uiacc) WaitFor(timeout int) *UiObject {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapNode(a.backend.WaitFor(timeout))
}

func (a *Uiacc) FindOnce() *UiObject {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapNode(a.backend.FindOnce())
}

func (a *Uiacc) Find() []*UiObject {
	if a == nil || a.backend == nil {
		return nil
	}
	return wrapNodes(a.backend.Find())
}

func (u *UiObject) IsValid() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.IsValid()
}

func (u *UiObject) Click() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.Click()
}

func (u *UiObject) ClickCenter() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.ClickCenter()
}

func (u *UiObject) ClickLongClick() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.ClickLongClick()
}

func (u *UiObject) Copy() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.Copy()
}

func (u *UiObject) Cut() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.Cut()
}

func (u *UiObject) Paste() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.Paste()
}

func (u *UiObject) ScrollForward() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.ScrollForward()
}

func (u *UiObject) ScrollBackward() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.ScrollBackward()
}

func (u *UiObject) Show() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.Show()
}

func (u *UiObject) SetSelection(start, end int) bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.SetSelection(start, end)
}

func (u *UiObject) SetText(str string) bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.SetText(str)
}

func (u *UiObject) GetClickable() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetClickable()
}

func (u *UiObject) GetCheckable() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetCheckable()
}

func (u *UiObject) GetSelected() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetSelected()
}

func (u *UiObject) GetEnabled() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetEnabled()
}

func (u *UiObject) GetScrollable() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetScrollable()
}

func (u *UiObject) GetEditable() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetEditable()
}

func (u *UiObject) GetMultiLine() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetMultiLine()
}

func (u *UiObject) GetChecked() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetChecked()
}

func (u *UiObject) GetVisible() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetVisible()
}

func (u *UiObject) GetPassword() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetPassword()
}

func (u *UiObject) GetAccessibilityFocused() bool {
	if u == nil || u.UiaccNode == nil {
		return false
	}
	return u.UiaccNode.GetAccessibilityFocused()
}

func (u *UiObject) GetChildCount() int {
	if u == nil || u.UiaccNode == nil {
		return 0
	}
	return u.UiaccNode.GetChildCount()
}

func (u *UiObject) GetIndex() int {
	if u == nil || u.UiaccNode == nil {
		return -1
	}
	return u.UiaccNode.GetIndex()
}

func (u *UiObject) GetBounds() Rect {
	if u == nil || u.UiaccNode == nil {
		return Rect{}
	}
	return u.UiaccNode.GetBounds()
}

func (u *UiObject) GetBoundsInParent() Rect {
	if u == nil || u.UiaccNode == nil {
		return Rect{}
	}
	return u.UiaccNode.GetBoundsInParent()
}

func (u *UiObject) GetId() string {
	if u == nil || u.UiaccNode == nil {
		return ""
	}
	return u.UiaccNode.GetId()
}

func (u *UiObject) GetText() string {
	if u == nil || u.UiaccNode == nil {
		return ""
	}
	return u.UiaccNode.GetText()
}

func (u *UiObject) GetDesc() string {
	if u == nil || u.UiaccNode == nil {
		return ""
	}
	return u.UiaccNode.GetDesc()
}

func (u *UiObject) GetPackageName() string {
	if u == nil || u.UiaccNode == nil {
		return ""
	}
	return u.UiaccNode.GetPackageName()
}

func (u *UiObject) GetClassName() string {
	if u == nil || u.UiaccNode == nil {
		return ""
	}
	return u.UiaccNode.GetClassName()
}

func (u *UiObject) GetParent() *UiObject {
	if u == nil || u.UiaccNode == nil {
		return nil
	}
	return wrapNode(u.UiaccNode.GetParent())
}

func (u *UiObject) GetChild(index int) *UiObject {
	if u == nil || u.UiaccNode == nil {
		return nil
	}
	return wrapNode(u.UiaccNode.GetChild(index))
}

func (u *UiObject) GetChildren() []*UiObject {
	if u == nil || u.UiaccNode == nil {
		return nil
	}
	return wrapNodes(u.UiaccNode.GetChildren())
}

func (u *UiObject) ToString() string {
	if u == nil || u.UiaccNode == nil {
		return ""
	}
	return u.UiaccNode.ToString()
}

func (a *Uiacc) Release() {
	if a != nil && a.backend != nil {
		a.backend.Release()
	}
}

func (u *UiObject) GetSiblings() []*UiObject {
	if u == nil || u.UiaccNode == nil {
		return nil
	}
	return wrapNodes(u.UiaccNode.GetSiblings())
}
