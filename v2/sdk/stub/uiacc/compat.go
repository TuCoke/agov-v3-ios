package uiacc

func (a *Uiacc) DescStartsWith(v string) *Uiacc        { var r0 *Uiacc; return r0 }
func (a *Uiacc) IdStartsWith(v string) *Uiacc          { var r0 *Uiacc; return r0 }
func (a *Uiacc) ClassNameContains(v string) *Uiacc     { var r0 *Uiacc; return r0 }
func (a *Uiacc) ClassNameStartsWith(v string) *Uiacc   { var r0 *Uiacc; return r0 }
func (a *Uiacc) PackageNameContains(v string) *Uiacc   { var r0 *Uiacc; return r0 }
func (a *Uiacc) PackageNameStartsWith(v string) *Uiacc { var r0 *Uiacc; return r0 }
func (a *Uiacc) PackageNameEndsWith(v string) *Uiacc   { var r0 *Uiacc; return r0 }
func (a *Uiacc) PackageNameMatches(v string) *Uiacc    { var r0 *Uiacc; return r0 }
func (a *Uiacc) Visible(v bool) *Uiacc                 { var r0 *Uiacc; return r0 }
func (a *Uiacc) MultiLine(v bool) *Uiacc               { var r0 *Uiacc; return r0 }
func (a *Uiacc) Dismissable(v bool) *Uiacc             { var r0 *Uiacc; return r0 }
func (a *Uiacc) ContextClickable(v bool) *Uiacc        { var r0 *Uiacc; return r0 }
func (a *Uiacc) AccessibilityFocused(v bool) *Uiacc    { var r0 *Uiacc; return r0 }
func (a *Uiacc) DrawingOrder(v int) *Uiacc             { var r0 *Uiacc; return r0 }
func (o *UiObject) GetVisible() bool                   { var r0 bool; return r0 }
func (o *UiObject) GetAccessibilityFocused() bool      { var r0 bool; return r0 }
func (o *UiObject) GetMultiLine() bool                 { var r0 bool; return r0 }
func (o *UiObject) GetDismissable() bool               { var r0 bool; return r0 }
func (o *UiObject) GetContextClickable() bool          { var r0 bool; return r0 }
func (o *UiObject) GetDrawingOrder() int               { var r0 int; return r0 }
func (o *UiObject) GetEnabled() bool                   { var r0 bool; return r0 }
func (o *UiObject) GetCheckable() bool                 { var r0 bool; return r0 }
func (o *UiObject) GetFocusable() bool                 { var r0 bool; return r0 }
func (o *UiObject) GetFocused() bool                   { var r0 bool; return r0 }
func (o *UiObject) GetPassword() bool                  { var r0 bool; return r0 }
func (o *UiObject) GetLongClickable() bool             { var r0 bool; return r0 }
func (o *UiObject) GetChild(index int) *UiObject       { var r0 *UiObject; return r0 }

func (o *UiObject) GetBoundsInParent() Rect { var r0 Rect; return r0 }

func (o *UiObject) ClickCenter() bool { var r0 bool; return r0 }

func (o *UiObject) ClickLongClick() bool { var r0 bool; return r0 }
