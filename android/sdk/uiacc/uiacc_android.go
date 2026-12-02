//go:build android

// Package uiacc 控件树(UiAutomation,不需要开无障碍)。API 形态对标 AutoGo:
//
//	if o := uiacc.New(0).TextContains("蓝牙").WaitFor(5000); o != nil { o.Click() }
//	uiacc.New(0).ClassName("android.widget.EditText").FindOnce().SetText("你好")
//	for _, o := range uiacc.New(0).Clickable(true).Find() { … }
//
// 实现是【胶水】:控件树、注入、performAction 的真身在 utils.dex(二进制);
// Go 发桥命令(单条件直接 performAction)或取树后本地匹配再点中心。
package uiacc

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"regexp"
	"strings"
	"time"

	"gomaton.dev/sdk/internal/bridge"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// Dump 取当前整棵控件树(原始扁平数组)。失败返回 nil。
func Dump() []Node {
	return dump(bridge.Exec("ui.dump"))
}

func dump(reply string, ok bool) []Node {
	if !ok {
		return nil
	}
	i := strings.IndexByte(reply, ' ') // "ok <json>"
	if i < 0 {
		return nil
	}
	var nodes []Node
	if json.Unmarshal([]byte(reply[i+1:]), &nodes) != nil {
		return nil
	}
	for k := range nodes {
		nodes[k].Self = k
	}
	return nodes
}

func matchStr(v, eq, contains, starts, ends, matches string) bool {
	if eq != "" && v != eq {
		return false
	}
	if contains != "" && !strings.Contains(v, contains) {
		return false
	}
	if starts != "" && !strings.HasPrefix(v, starts) {
		return false
	}
	if ends != "" && !strings.HasSuffix(v, ends) {
		return false
	}
	if matches != "" {
		if ok, _ := regexp.MatchString(matches, v); !ok {
			return false
		}
	}
	return true
}

func matchBool(want *bool, got bool) bool { return want == nil || *want == got }

func (a *Uiacc) match(n Node) bool {
	if !matchStr(n.Text, a.text, a.textContains, a.textStartsWith, a.textEndsWith, a.textMatches) {
		return false
	}
	if !matchStr(n.Desc, a.desc, a.descContains, a.descStartsWith, a.descEndsWith, a.descMatches) {
		return false
	}
	if !matchStr(n.ID, a.id, a.idContains, a.idStartsWith, a.idEndsWith, a.idMatches) {
		return false
	}
	if !matchStr(n.Class, a.class, a.classContains, a.classStartsWith, a.classEndsWith, a.classMatches) {
		return false
	}
	if !matchStr(n.Pkg, a.pkg, a.pkgContains, a.pkgStartsWith, a.pkgEndsWith, a.pkgMatches) {
		return false
	}
	if !matchBool(a.clickable, n.Clickable) || !matchBool(a.longClickable, n.LongClickable) ||
		!matchBool(a.checkable, n.Checkable) || !matchBool(a.checked, n.Checked) ||
		!matchBool(a.scrollable, n.Scrollable) || !matchBool(a.editable, n.Editable) ||
		!matchBool(a.enabled, n.Enabled) || !matchBool(a.selected, n.Selected) ||
		!matchBool(a.focusable, n.Focusable) || !matchBool(a.focused, n.Focused) ||
		!matchBool(a.password, n.Password) ||
		!matchBool(a.visible, n.Visible) || !matchBool(a.multiLine, n.MultiLine) ||
		!matchBool(a.dismissable, n.Dismissable) || !matchBool(a.contextClickable, n.ContextClickable) ||
		!matchBool(a.accessibilityFocused, n.AccessibilityFocused) ||
		(a.drawingOrder != nil && *a.drawingOrder != n.DrawingOrder) {
		return false
	}
	if a.index != nil && n.Index != *a.index {
		return false
	}
	if len(a.bounds) == 4 && (n.X1 != a.bounds[0] || n.Y1 != a.bounds[1] || n.X2 != a.bounds[2] || n.Y2 != a.bounds[3]) {
		return false
	}
	if len(a.boundsInside) == 4 {
		b := a.boundsInside
		if n.X1 < b[0] || n.Y1 < b[1] || n.X2 > b[2] || n.Y2 > b[3] {
			return false
		}
	}
	if len(a.boundsContains) == 4 {
		b := a.boundsContains
		if n.X1 > b[0] || n.Y1 > b[1] || n.X2 < b[2] || n.Y2 < b[3] {
			return false
		}
	}
	return true
}

// FindOnce 取树后返回第一个命中控件句柄;无则 nil(对标 AutoGo FindOnce)。
func (a *Uiacc) FindOnce() *UiObject {
	nodes, display := a.snapshot()
	for _, n := range nodes {
		if a.match(n) {
			return a.object(n, nodes, display)
		}
	}
	return nil
}

// Find 取树后返回全部命中控件句柄(对标 AutoGo Find)。
func (a *Uiacc) Find() []*UiObject {
	nodes, display := a.snapshot()
	var out []*UiObject
	for _, n := range nodes {
		if a.match(n) {
			out = append(out, a.object(n, nodes, display))
		}
	}
	return out
}

// WaitFor 反复取树直到命中或超时(timeoutMs),返回句柄;超时 nil(对标 AutoGo WaitFor)。
func (a *Uiacc) WaitFor(timeoutMs int) *UiObject {
	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	for a != nil && !a.isReleased() {
		if o := a.FindOnce(); o != nil {
			return o
		}
		delay := 100 * time.Millisecond
		if timeoutMs > 0 {
			delay = min(delay, time.Until(deadline))
			if delay <= 0 {
				break
			}
		}
		time.Sleep(delay)
	}
	return nil
}

// Exists 当前界面是否存在命中控件。
func (a *Uiacc) Exists() bool { return a.FindOnce() != nil }

// Click 找到并点击第一个命中控件(便捷;等价 FindOnce().Click())。
func (a *Uiacc) Click(text string) bool {
	if a == nil || a.isReleased() || text == "" {
		return false
	}
	query := *a
	query.Text(text)
	if by, val, ok := query.simpleBridgeSelector(); ok {
		if reply, ok := bridge.Exec("ui.click " + by + " " + b64(val)); ok || reply == bridge.UnknownReply {
			return ok
		}
	}
	o := query.FindOnce()
	return o != nil && o.Click()
}

func (a *Uiacc) simpleBridgeSelector() (string, string, bool) {
	if a.displayID != 0 {
		return "", "", false
	}
	rest := *a
	rest.released = nil
	candidates := []struct {
		key   string
		value *string
	}{
		{"text", &rest.text}, {"textContains", &rest.textContains}, {"textStartsWith", &rest.textStartsWith},
		{"textMatches", &rest.textMatches}, {"desc", &rest.desc}, {"descContains", &rest.descContains},
		{"id", &rest.id}, {"idContains", &rest.idContains}, {"class", &rest.class},
	}
	for _, item := range candidates {
		if *item.value == "" {
			continue
		}
		value := *item.value
		*item.value = ""
		return item.key, value, reflect.ValueOf(rest).IsZero()
	}
	return "", "", false
}
func (a *Uiacc) object(n Node, nodes []Node, display *bridge.Display) *UiObject {
	object := &UiObject{selector: a, owner: display, n: n, all: nodes, displayID: a.displayID}
	if display != nil {
		id := a.displayID
		object.displayTap = func(x, y int) bool {
			if bridge.LookupDisplay(id) != display {
				return false
			}
			_, ok := display.Command("tap", fmt.Sprintf(" %d %d", x, y))
			return ok
		}
	}
	return object
}

func (a *Uiacc) snapshot() ([]Node, *bridge.Display) {
	if a == nil || a.isReleased() {
		return nil, nil
	}
	if a.displayID == 0 {
		return Dump(), nil
	}
	display := bridge.LookupDisplay(a.displayID)
	return dump(display.Command("nodes", "")), display
}

// ---- UiObject 动作(优先 dex performAction,退到坐标注入)----

func nodeBy(n Node) (by, val string, ok bool) {
	switch {
	case n.ID != "":
		return "id", n.ID, true
	case n.Text != "":
		return "text", n.Text, true
	case n.Desc != "":
		return "desc", n.Desc, true
	}
	return "", "", false
}

func dirOf(forward bool) int {
	if forward {
		return 0
	}
	return 1
}

func (o *UiObject) virtualAction(action, value string) bool {
	if !o.active() {
		return false
	}
	n := o.n
	key, _ := json.Marshal([]any{n.Pkg, n.Class, n.ID, n.Text, n.Desc, n.CenterX(), n.CenterY(), action, value})
	var reply string
	var ok bool
	if o.displayID == 0 {
		reply, ok = bridge.Exec("ui.nodeaction " + b64(string(key)))
	} else {
		d := bridge.LookupDisplay(o.displayID)
		if d == nil || d != o.owner {
			return false
		}
		reply, ok = d.Command("nodeaction", " "+b64(string(key)))
	}
	if !ok {
		log.Printf("display %d node %s: %s", o.displayID, action, reply)
	}
	return ok
}

// Click 点击控件(优先 performAction,退到点中心)。
func (o *UiObject) Click() bool {
	if !o.active() {
		return false
	}
	if o.displayID != 0 {
		return o.virtualAction("click", "")
	}
	if by, val, ok := nodeBy(o.n); ok {
		if reply, ok := bridge.Exec("ui.click " + by + " " + b64(val)); ok || reply == bridge.UnknownReply {
			return ok
		}
	}
	if o.n.X2 <= o.n.X1 || o.n.Y2 <= o.n.Y1 {
		return false
	}
	_, ok := bridge.Exec(fmt.Sprintf("t %d %d", o.n.CenterX(), o.n.CenterY()))
	return ok
}

// LongClick 长按控件。
func (o *UiObject) LongClick() bool {
	if !o.active() {
		return false
	}
	if o.displayID != 0 {
		return o.virtualAction("longclick", "")
	}
	if by, val, ok := nodeBy(o.n); ok {
		_, ok := bridge.Exec("ui.longclick " + by + " " + b64(val))
		return ok
	}
	return false
}

// SetText 往输入框写文字。
func (o *UiObject) SetText(text string) bool {
	if !o.active() {
		return false
	}
	if o.displayID != 0 {
		return o.virtualAction("settext", text)
	}
	if by, val, ok := nodeBy(o.n); ok {
		_, ok := bridge.Exec("ui.settext " + by + " " + b64(val) + " " + b64(text))
		return ok
	}
	return false
}

// ScrollForward 对控件向前(向下/向右)滚一页。
func (o *UiObject) ScrollForward() bool { return o.scroll(true) }

// ScrollBackward 对控件向后(向上/向左)滚一页。
func (o *UiObject) ScrollBackward() bool { return o.scroll(false) }
func (o *UiObject) scroll(forward bool) bool {
	if !o.active() {
		return false
	}
	if o.displayID != 0 {
		if forward {
			return o.virtualAction("forward", "")
		}
		return o.virtualAction("backward", "")
	}
	if by, val, ok := nodeBy(o.n); ok {
		_, ok := bridge.Exec(fmt.Sprintf("ui.scroll %s %s %d", by, b64(val), dirOf(forward)))
		return ok
	}
	return false
}

// Collapse 折叠控件(如可展开的列表项)。
func (o *UiObject) Collapse() bool {
	if !o.active() {
		return false
	}
	if o.displayID != 0 {
		return o.virtualAction("collapse", "")
	}
	by, val, ok := nodeBy(o.n)
	if !ok {
		return false
	}
	_, r := bridge.Exec("ui.collapse " + by + " " + b64(val))
	return r
}

// Expand 展开控件(如可展开的列表项)。
func (o *UiObject) Expand() bool {
	if !o.active() {
		return false
	}
	if o.displayID != 0 {
		return o.virtualAction("expand", "")
	}
	by, val, ok := nodeBy(o.n)
	if !ok {
		return false
	}
	_, r := bridge.Exec("ui.expand " + by + " " + b64(val))
	return r
}

// Copy 对当前焦点输入框执行复制。
func Copy() bool { _, ok := bridge.Exec("ui.copy"); return ok }

// Cut 对当前焦点输入框执行剪切。
func Cut() bool { _, ok := bridge.Exec("ui.cut"); return ok }

// Paste 对当前焦点输入框执行粘贴。
func Paste() bool { _, ok := bridge.Exec("ui.paste"); return ok }

// SetSelection 设置当前焦点输入框选区 [start, end)。
func SetSelection(start, end int) bool {
	_, ok := bridge.Exec(fmt.Sprintf("ui.setsel -  %d %d", start, end))
	return ok
}

func (a *Uiacc) Release() {
	if a != nil && a.released != nil {
		a.released.Store(true)
	}
}
func (o *UiObject) active() bool {
	return o != nil && (o.selector == nil || !o.selector.isReleased())
}
func (o *UiObject) IsValid() bool { return o.virtualAction("valid", "") }
func (o *UiObject) SetSelection(start, end int) bool {
	if start < 0 || end < start {
		return false
	}
	return o.virtualAction("selection", fmt.Sprintf("%d,%d", start, end))
}
func (o *UiObject) SetVisibleToUser(visible bool) bool {
	return o.virtualAction("visible", fmt.Sprint(visible))
}
func (o *UiObject) Copy() bool        { return o.virtualAction("copy", "") }
func (o *UiObject) Cut() bool         { return o.virtualAction("cut", "") }
func (o *UiObject) Paste() bool       { return o.virtualAction("paste", "") }
func (o *UiObject) Show() bool        { return o.virtualAction("show", "") }
func (o *UiObject) Select() bool      { return o.virtualAction("select", "") }
func (o *UiObject) ClearSelect() bool { return o.virtualAction("clearselect", "") }

func (a *Uiacc) isReleased() bool { return a.released != nil && a.released.Load() }
