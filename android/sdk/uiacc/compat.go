//go:build android

package uiacc

import (
	"fmt"
	"gomaton.dev/sdk/internal/bridge"
)

func (a *Uiacc) DescStartsWith(v string) *Uiacc        { a.descStartsWith = v; return a }
func (a *Uiacc) IdStartsWith(v string) *Uiacc          { a.idStartsWith = v; return a }
func (a *Uiacc) ClassNameContains(v string) *Uiacc     { a.classContains = v; return a }
func (a *Uiacc) ClassNameStartsWith(v string) *Uiacc   { a.classStartsWith = v; return a }
func (a *Uiacc) PackageNameContains(v string) *Uiacc   { a.pkgContains = v; return a }
func (a *Uiacc) PackageNameStartsWith(v string) *Uiacc { a.pkgStartsWith = v; return a }
func (a *Uiacc) PackageNameEndsWith(v string) *Uiacc   { a.pkgEndsWith = v; return a }
func (a *Uiacc) PackageNameMatches(v string) *Uiacc    { a.pkgMatches = v; return a }
func (a *Uiacc) Visible(v bool) *Uiacc                 { a.visible = bp(v); return a }
func (a *Uiacc) MultiLine(v bool) *Uiacc               { a.multiLine = bp(v); return a }
func (a *Uiacc) Dismissable(v bool) *Uiacc             { a.dismissable = bp(v); return a }
func (a *Uiacc) ContextClickable(v bool) *Uiacc        { a.contextClickable = bp(v); return a }
func (a *Uiacc) AccessibilityFocused(v bool) *Uiacc    { a.accessibilityFocused = bp(v); return a }
func (a *Uiacc) DrawingOrder(v int) *Uiacc             { a.drawingOrder = &v; return a }
func (o *UiObject) GetVisible() bool                   { return o.n.Visible }
func (o *UiObject) GetAccessibilityFocused() bool      { return o.n.AccessibilityFocused }
func (o *UiObject) GetMultiLine() bool                 { return o.n.MultiLine }
func (o *UiObject) GetDismissable() bool               { return o.n.Dismissable }
func (o *UiObject) GetContextClickable() bool          { return o.n.ContextClickable }
func (o *UiObject) GetDrawingOrder() int               { return o.n.DrawingOrder }
func (o *UiObject) GetEnabled() bool                   { return o.n.Enabled }
func (o *UiObject) GetCheckable() bool                 { return o.n.Checkable }
func (o *UiObject) GetFocusable() bool                 { return o.n.Focusable }
func (o *UiObject) GetFocused() bool                   { return o.n.Focused }
func (o *UiObject) GetPassword() bool                  { return o.n.Password }
func (o *UiObject) GetLongClickable() bool             { return o.n.LongClickable }
func (o *UiObject) GetChild(index int) *UiObject {
	for _, child := range o.GetChildren() {
		if child.n.Index == index {
			return child
		}
	}
	return nil
}
func (o *UiObject) GetBoundsInParent() Rect {
	l, t, r, b := o.n.ParentX1, o.n.ParentY1, o.n.ParentX2, o.n.ParentY2
	return Rect{Left: l, Top: t, Right: r, Bottom: b, CenterX: (l + r) / 2, CenterY: (t + b) / 2, Width: r - l, Height: b - t}
}
func (o *UiObject) ClickCenter() bool {
	if !o.active() || o.n.Width() <= 0 || o.n.Height() <= 0 {
		return false
	}
	x, y := o.n.CenterX(), o.n.CenterY()
	if o.displayID != 0 {
		return o.displayTap != nil && o.displayTap(x, y)
	}
	_, ok := bridge.Exec(fmt.Sprintf("t %d %d", x, y))
	return ok
}
func (o *UiObject) ClickLongClick() bool { return o.LongClick() }
