//go:build ios

package core

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -Wno-deprecated-declarations -Wno-unused-function
#cgo LDFLAGS: -framework UIKit -framework Foundation -framework CoreFoundation -framework CoreGraphics

#include "uiacc_ax_ios.h"
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

// ======================================================================
// UiObject 与 Rect
// ======================================================================

// UiObject 是一个屏幕节点的全部属性快照。坐标单位：物理像素。
type UiaccNode struct {
	NativeID    uint64 `json:"handle"`
	ParentIndex int    `json:"parent"`
	Visible     bool   `json:"visible"`
	Checkable   bool   `json:"checkable"`
	MultiLine   bool   `json:"multiline"`
	tree        *uiaccTree
	row         int

	displayId int
	lease     *uiaccSessionLease
	target    VirtualNodeTarget
	// 几何（物理像素）
	X float32 `json:"x"`
	Y float32 `json:"y"`
	W float32 `json:"w"`
	H float32 `json:"h"`

	// boundsInParent。IndexInParent == -1 时这 4 个字段为 0。
	BPX float32 `json:"bpx"`
	BPY float32 `json:"bpy"`
	BPW float32 `json:"bpw"`
	BPH float32 `json:"bph"`

	// 文本属性
	Role   string `json:"role"`
	Class2 string `json:"class2"`
	Bundle string `json:"bundle"`
	ID     string `json:"id"`
	Label  string `json:"label"`
	Value  string `json:"value"`

	// iOS-原生派生（保留给内部衍生计算用；不对外暴露 getter）
	Traits     uint64 `json:"traits"`
	TraitsStr  string `json:"traitsStr"`
	Enabled    bool   `json:"enabled"`
	Button     bool   `json:"button"`
	Selected   bool   `json:"selected"`
	Disabled   bool   `json:"disabled"`
	Header     bool   `json:"header"`
	Adjustable bool   `json:"adjustable"`
	TextEntry  bool   `json:"textEntry"`
	StatusBar  bool   `json:"statusBar"`
	Toggle     bool   `json:"toggle"`

	// 对外暴露的派生
	Scrollable bool `json:"scrollable"`
	Checked    bool `json:"checked"`
	Password   bool `json:"password"`
	Editable   bool `json:"editable"`
	Clickable  bool `json:"clickable"`

	// 结构位置
	ChildCount    int `json:"childCount"`
	IndexInParent int `json:"indexInParent"`
}

// Rect 与 Android 版字段完全对齐。单位：物理像素。
type UiaccRect struct {
	Left    int
	Right   int
	Top     int
	Bottom  int
	CenterX int
	CenterY int
	Width   int
	Height  int
}

// ======================================================================
// 后台缓存 + 刷新循环
// ======================================================================

type uiaccDisplayState struct {
	cache atomic.Pointer[[]UiaccNode]
	refs  int
	stop  chan struct{}
	alive chan struct{}
	first chan struct{}
}

// 根选择器、派生选择器与节点共享一次租用，Release 可重复调用。
type uiaccSessionLease struct {
	released   atomic.Bool
	uiaccState *uiaccDisplayState
}

var (
	uiaccLoopMu  sync.Mutex
	uiaccLoops   = make(map[int]*uiaccDisplayState)
	uiaccSweepMu sync.Mutex // AX runtime queries are serialized; caches remain per display.
)

func uiaccLoopAcquire(displayId int) *uiaccSessionLease {
	uiaccLoopMu.Lock()
	defer uiaccLoopMu.Unlock()
	uiaccState := uiaccLoops[displayId]
	if uiaccState == nil {
		uiaccState = &uiaccDisplayState{stop: make(chan struct{}), alive: make(chan struct{}), first: make(chan struct{})}
		uiaccLoops[displayId] = uiaccState
		go uiaccState.refresh(displayId)
	}
	uiaccState.refs++
	return &uiaccSessionLease{uiaccState: uiaccState}
}

func (uiaccState *uiaccDisplayState) refresh(displayId int) {
	defer close(uiaccState.alive)
	sawFirst := false
	var lastErr string
	errStreak := 0
	for {
		select {
		case <-uiaccState.stop:
			return
		default:
		}
		nodes, err := uiaccSweepOnce(displayId)
		if err == nil {
			uiaccState.cache.Store(&nodes)
			if !sawFirst {
				sawFirst = true
				close(uiaccState.first)
			}
			errStreak = 0
		} else {
			// Never retain nodes from a destroyed screen or the previous application.
			uiaccState.cache.Store(nil)
			errStreak++
			msg := err.Error()
			if errStreak == 1 || errStreak%20 == 0 || msg != lastErr {
				fmt.Fprintf(os.Stderr, "uiacc: display=%d sweep failed (#%d): %s\n", displayId, errStreak, msg)
				lastErr = msg
			}
		}
		select {
		case <-uiaccState.stop:
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (u *UiaccBackend) snapshot() []UiaccNode {
	if u == nil || u.lease == nil || u.lease.released.Load() {
		return nil
	}
	p := u.lease.uiaccState.cache.Load()
	if p == nil {
		return nil
	}
	return *p
}

func uiaccSweepOnce(displayId int) ([]UiaccNode, error) {
	uiaccSweepMu.Lock()
	defer uiaccSweepMu.Unlock()
	var target VirtualNodeTarget
	if displayId > 0 {
		var ok bool
		target, ok = VdisplayNodeTarget(displayId)
		if !ok {
			return nil, fmt.Errorf("virtual display %d has no live application", displayId)
		}
	}
	var errBuf [256]C.char
	cstr := C.AGUIAccSweep(C.int(displayId), C.int(target.PID), C.int(target.Width), C.int(target.Height), C.double(target.Scale), &errBuf[0], C.size_t(len(errBuf)))
	if cstr == nil {
		msg := C.GoString(&errBuf[0])
		if msg == "" {
			msg = "AXSweepNodesJSON returned NULL"
		}
		return nil, errors.New(msg)
	}
	defer C.free(unsafe.Pointer(cstr))

	raw := C.GoString(cstr)
	var nodes []UiaccNode
	if err := json.Unmarshal([]byte(raw), &nodes); err != nil {
		return nil, err
	}
	if displayId > 0 {
		current, ok := VdisplayNodeTarget(displayId)
		if !ok || current != target {
			return nil, errors.New("virtual application changed during node capture")
		}
	}
	tree := &uiaccTree{nodes: nodes, byID: make(map[uint64]int, len(nodes)), children: make(map[int][]int)}
	for i := range nodes {
		nodes[i].tree, nodes[i].row = tree, i
		tree.byID[nodes[i].NativeID] = i
		if nodes[i].ParentIndex >= 0 && nodes[i].ParentIndex < len(nodes) {
			tree.children[nodes[i].ParentIndex] = append(tree.children[nodes[i].ParentIndex], i)
		}
		nodes[i].displayId, nodes[i].target = displayId, target
		if nodes[i].Password {
			nodes[i].Label, nodes[i].Value = "", ""
		}
	}
	return nodes, nil
}

// ======================================================================
// Uiacc：选择器链
// ======================================================================

type uiaccPredOp int

const (
	uiaccOpStrEq uiaccPredOp = iota
	uiaccOpStrContains
	uiaccOpStrStarts
	uiaccOpStrEnds
	uiaccOpStrMatches
	uiaccOpBool
	uiaccOpIntEq
	uiaccOpBoundsEq
	uiaccOpBoundsInside
	uiaccOpBoundsContains
)

type uiaccPredField int

const (
	uiaccFText uiaccPredField = iota
	uiaccFDesc
	uiaccFId
	uiaccFClass
	uiaccFPackage

	uiaccFClickable
	uiaccFEnabled
	uiaccFSelected
	uiaccFScrollable
	uiaccFEditable
	uiaccFChecked
	uiaccFPassword
	uiaccFIndex

	uiaccFBounds
	uiaccFCheckable
	uiaccFVisible
	uiaccFMultiLine
)

type uiaccPredicate struct {
	field uiaccPredField
	op    uiaccPredOp

	s  string
	re *regexp.Regexp
	b  bool
	i  int
	l  float32
	t  float32
	r  float32
	bt float32
}

// Uiacc 是选择器链。每次调用 Text/Id/... 返回带上新谓词的新链；
// 不可变，同一个 Uiacc 对象可并发复用。
type UiaccBackend struct {
	preds     []uiaccPredicate
	displayId int
	lease     *uiaccSessionLease
}

func (u *UiaccBackend) add(p uiaccPredicate) *UiaccBackend {
	np := make([]uiaccPredicate, len(u.preds), len(u.preds)+1)
	copy(np, u.preds)
	np = append(np, p)
	return &UiaccBackend{preds: np, displayId: u.displayId, lease: u.lease}
}

func (u *UiaccBackend) match(n *UiaccNode) bool {
	for i := range u.preds {
		if !uiaccEvalPred(&u.preds[i], n) {
			return false
		}
	}
	return true
}

func uiaccEvalPred(p *uiaccPredicate, n *UiaccNode) bool {
	switch p.field {
	case uiaccFCheckable:
		return n.Checkable == p.b
	case uiaccFVisible:
		return n.Visible == p.b
	case uiaccFMultiLine:
		return n.MultiLine == p.b
	case uiaccFText:
		return uiaccEvalStr(p, n.Label)
	case uiaccFDesc:
		return uiaccEvalStr(p, n.Value)
	case uiaccFId:
		return uiaccEvalStr(p, n.ID)
	case uiaccFClass:
		cls := n.Class2
		if cls == "" {
			cls = n.Role
		}
		return uiaccEvalStr(p, cls)
	case uiaccFPackage:
		return uiaccEvalStr(p, n.Bundle)

	case uiaccFClickable:
		return p.op == uiaccOpBool && n.Clickable == p.b
	case uiaccFEnabled:
		return p.op == uiaccOpBool && n.Enabled == p.b
	case uiaccFSelected:
		return p.op == uiaccOpBool && n.Selected == p.b
	case uiaccFScrollable:
		return p.op == uiaccOpBool && n.Scrollable == p.b
	case uiaccFEditable:
		return p.op == uiaccOpBool && n.Editable == p.b
	case uiaccFChecked:
		return p.op == uiaccOpBool && n.Checked == p.b
	case uiaccFPassword:
		return p.op == uiaccOpBool && n.Password == p.b
	case uiaccFIndex:
		return p.op == uiaccOpIntEq && n.IndexInParent == p.i

	case uiaccFBounds:
		nl, nt := n.X, n.Y
		nr, nb := n.X+n.W, n.Y+n.H
		switch p.op {
		case uiaccOpBoundsEq:
			return nl == p.l && nt == p.t && nr == p.r && nb == p.bt
		case uiaccOpBoundsInside:
			return nl >= p.l && nt >= p.t && nr <= p.r && nb <= p.bt
		case uiaccOpBoundsContains:
			return nl <= p.l && nt <= p.t && nr >= p.r && nb >= p.bt
		}
	}
	return false
}

func uiaccEvalStr(p *uiaccPredicate, got string) bool {
	switch p.op {
	case uiaccOpStrEq:
		return got == p.s
	case uiaccOpStrContains:
		return strings.Contains(got, p.s)
	case uiaccOpStrStarts:
		return strings.HasPrefix(got, p.s)
	case uiaccOpStrEnds:
		return strings.HasSuffix(got, p.s)
	case uiaccOpStrMatches:
		if p.re == nil {
			return false
		}
		return p.re.MatchString(got)
	}
	return false
}

// ----- 生命周期 -----

// New 创建一个新的 Accessibility 对象。
// displayId 省略或为 0 时查询主屏，正数查询对应虚拟屏；负数按 0 处理。
// 节点坐标为目标屏幕的物理像素，不受预览窗口大小与位置影响。
func NewUiaccBackend(displayId ...int) *UiaccBackend {
	id := ResolveDisplayID(displayId...)
	if id < 0 {
		id = 0
	}
	lease := uiaccLoopAcquire(id)
	select {
	case <-lease.uiaccState.first:
	case <-time.After(2 * time.Second):
	}
	return &UiaccBackend{displayId: id, lease: lease}
}

// Release 释放当前 Uiacc 对象持有的引用。
// 当所有 Uiacc 对象都调用 Release 后，才真正关闭后台扫描循环。
func (u *UiaccBackend) Release() {
	if u == nil || u.lease == nil || u.lease.released.Swap(true) {
		return
	}
	state := u.lease.uiaccState
	uiaccLoopMu.Lock()
	defer uiaccLoopMu.Unlock()
	state.refs--
	if state.refs == 0 {
		close(state.stop)
		<-state.alive
		state.cache.Store(nil)
		uiaccSweepMu.Lock()
		C.AGUIAccForget(C.int(u.displayId))
		uiaccSweepMu.Unlock()
		delete(uiaccLoops, u.displayId)
	}
}

// ----- 选择器：字符串类 -----

// Text 设置选择器的 text 属性
func (u *UiaccBackend) Text(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFText, op: uiaccOpStrEq, s: v})
}

// TextContains 设置选择器的 textContains 属性
func (u *UiaccBackend) TextContains(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFText, op: uiaccOpStrContains, s: v})
}

// TextStartsWith 设置选择器的 textStartsWith 属性
func (u *UiaccBackend) TextStartsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFText, op: uiaccOpStrStarts, s: v})
}

// TextEndsWith 设置选择器的 textEndsWith 属性
func (u *UiaccBackend) TextEndsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFText, op: uiaccOpStrEnds, s: v})
}

// TextMatches 设置选择器的 textMatches 属性
func (u *UiaccBackend) TextMatches(pattern string) *UiaccBackend {
	re, _ := regexp.Compile(pattern)
	return u.add(uiaccPredicate{field: uiaccFText, op: uiaccOpStrMatches, s: pattern, re: re})
}

// Desc 设置选择器的 desc 属性
func (u *UiaccBackend) Desc(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFDesc, op: uiaccOpStrEq, s: v})
}

// DescContains 设置选择器的 descContains 属性
func (u *UiaccBackend) DescContains(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFDesc, op: uiaccOpStrContains, s: v})
}

// DescStartsWith 设置选择器的 descStartsWith 属性
func (u *UiaccBackend) DescStartsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFDesc, op: uiaccOpStrStarts, s: v})
}

// DescEndsWith 设置选择器的 descEndsWith 属性
func (u *UiaccBackend) DescEndsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFDesc, op: uiaccOpStrEnds, s: v})
}

// DescMatches 设置选择器的 descMatches 属性
func (u *UiaccBackend) DescMatches(pattern string) *UiaccBackend {
	re, _ := regexp.Compile(pattern)
	return u.add(uiaccPredicate{field: uiaccFDesc, op: uiaccOpStrMatches, s: pattern, re: re})
}

// Id 设置选择器的 id 属性
func (u *UiaccBackend) Id(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFId, op: uiaccOpStrEq, s: v})
}

// IdContains 设置选择器的 idContains 属性
func (u *UiaccBackend) IdContains(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFId, op: uiaccOpStrContains, s: v})
}

// IdStartsWith 设置选择器的 idStartsWith 属性
func (u *UiaccBackend) IdStartsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFId, op: uiaccOpStrStarts, s: v})
}

// IdEndsWith 设置选择器的 idEndsWith 属性
func (u *UiaccBackend) IdEndsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFId, op: uiaccOpStrEnds, s: v})
}

// IdMatches 设置选择器的 idMatches 属性
func (u *UiaccBackend) IdMatches(pattern string) *UiaccBackend {
	re, _ := regexp.Compile(pattern)
	return u.add(uiaccPredicate{field: uiaccFId, op: uiaccOpStrMatches, s: pattern, re: re})
}

// ClassName 设置选择器的 className 属性
func (u *UiaccBackend) ClassName(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFClass, op: uiaccOpStrEq, s: v})
}

// ClassNameContains 设置选择器的 classNameContains 属性
func (u *UiaccBackend) ClassNameContains(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFClass, op: uiaccOpStrContains, s: v})
}

// ClassNameStartsWith 设置选择器的 classNameStartsWith 属性
func (u *UiaccBackend) ClassNameStartsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFClass, op: uiaccOpStrStarts, s: v})
}

// ClassNameEndsWith 设置选择器的 classNameEndsWith 属性
func (u *UiaccBackend) ClassNameEndsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFClass, op: uiaccOpStrEnds, s: v})
}

// ClassNameMatches 设置选择器的 classNameMatches 属性
func (u *UiaccBackend) ClassNameMatches(pattern string) *UiaccBackend {
	re, _ := regexp.Compile(pattern)
	return u.add(uiaccPredicate{field: uiaccFClass, op: uiaccOpStrMatches, s: pattern, re: re})
}

// PackageName 设置选择器的 packageName 属性
func (u *UiaccBackend) PackageName(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFPackage, op: uiaccOpStrEq, s: v})
}

// PackageNameContains 设置选择器的 packageNameContains 属性
func (u *UiaccBackend) PackageNameContains(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFPackage, op: uiaccOpStrContains, s: v})
}

// PackageNameStartsWith 设置选择器的 packageNameStartsWith 属性
func (u *UiaccBackend) PackageNameStartsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFPackage, op: uiaccOpStrStarts, s: v})
}

// PackageNameEndsWith 设置选择器的 packageNameEndsWith 属性
func (u *UiaccBackend) PackageNameEndsWith(v string) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFPackage, op: uiaccOpStrEnds, s: v})
}

// PackageNameMatches 设置选择器的 packageNameMatches 属性
func (u *UiaccBackend) PackageNameMatches(pattern string) *UiaccBackend {
	re, _ := regexp.Compile(pattern)
	return u.add(uiaccPredicate{field: uiaccFPackage, op: uiaccOpStrMatches, s: pattern, re: re})
}

// ----- 选择器：bounds（物理像素） -----

// Bounds 设置选择器的 bounds 属性
func (u *UiaccBackend) Bounds(left, top, right, bottom int) *UiaccBackend {
	return u.add(uiaccPredicate{
		field: uiaccFBounds, op: uiaccOpBoundsEq,
		l: float32(left), t: float32(top), r: float32(right), bt: float32(bottom),
	})
}

// BoundsInside 设置选择器的 boundsInside 属性
func (u *UiaccBackend) BoundsInside(left, top, right, bottom int) *UiaccBackend {
	return u.add(uiaccPredicate{
		field: uiaccFBounds, op: uiaccOpBoundsInside,
		l: float32(left), t: float32(top), r: float32(right), bt: float32(bottom),
	})
}

// BoundsContains 设置选择器的 boundsContains 属性
func (u *UiaccBackend) BoundsContains(left, top, right, bottom int) *UiaccBackend {
	return u.add(uiaccPredicate{
		field: uiaccFBounds, op: uiaccOpBoundsContains,
		l: float32(left), t: float32(top), r: float32(right), bt: float32(bottom),
	})
}

// ----- 选择器：bool 类 -----

// Clickable 设置选择器的 clickable 属性
func (u *UiaccBackend) Clickable(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFClickable, op: uiaccOpBool, b: v})
}

// Selected 设置选择器的 selected 属性
func (u *UiaccBackend) Selected(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFSelected, op: uiaccOpBool, b: v})
}

// Enabled 设置选择器的 enabled 属性
func (u *UiaccBackend) Enabled(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFEnabled, op: uiaccOpBool, b: v})
}

// Scrollable 设置选择器的 scrollable 属性
func (u *UiaccBackend) Scrollable(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFScrollable, op: uiaccOpBool, b: v})
}

// Editable 设置选择器的 editable 属性
func (u *UiaccBackend) Editable(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFEditable, op: uiaccOpBool, b: v})
}

// Checked 设置选择器的 checked 属性
func (u *UiaccBackend) Checked(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFChecked, op: uiaccOpBool, b: v})
}

// Password 设置选择器的 password 属性
func (u *UiaccBackend) Password(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFPassword, op: uiaccOpBool, b: v})
}

// Index 设置选择器的 index 属性
func (u *UiaccBackend) Index(v int) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFIndex, op: uiaccOpIntEq, i: v})
}

// ----- 生命：查找 + 动作 -----

// Click 点击屏幕上的文本（先按 text 匹配，未命中再按 desc 匹配）
func (u *UiaccBackend) Click(text string) bool {
	n := u.Text(text).FindOnce()
	if n == nil {
		n = u.Desc(text).FindOnce()
	}
	if n != nil {
		return n.Click()
	}
	return false
}

// WaitFor 等待控件出现并返回节点对象
// timeout 单位为毫秒，0 代表无限等待，超时返回 nil。
func (u *UiaccBackend) WaitFor(timeout int) *UiaccNode {
	start := time.Now()
	for {
		if u == nil || u.lease == nil || u.lease.released.Load() {
			return nil
		}
		if n := u.FindOnce(); n != nil {
			return n
		}
		if timeout > 0 && time.Since(start).Milliseconds() >= int64(timeout) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// FindOnce 查找第一个符合条件的节点，返回它在查询瞬间的属性快照；
// 后台缓存每 100ms 整份替换，返回的 *UiObject 与缓存解耦，想拿最新状态请
// 重新 FindOnce。
func (u *UiaccBackend) FindOnce() *UiaccNode {
	nodes := u.snapshot()
	for i := range nodes {
		if u.includeNode(&nodes[i]) && u.match(&nodes[i]) {
			n := nodes[i]
			n.lease = u.lease
			return &n
		}
	}
	return nil
}

// Find 查找所有符合条件的节点，返回它们在查询瞬间的属性快照数组。
func (u *UiaccBackend) Find() []*UiaccNode {
	nodes := u.snapshot()
	var out []*UiaccNode
	for i := range nodes {
		if u.includeNode(&nodes[i]) && u.match(&nodes[i]) {
			n := nodes[i]
			n.lease = u.lease
			out = append(out, &n)
		}
	}
	return out
}

// Click 点击该控件，并返回是否点击成功
func (n *UiaccNode) Click() bool { return uiaccNativeAction(n, 1, "", 0, 0) }

// ----- 读取（与安卓版 Getter 一一对应） -----

// GetClickable 获取控件的 clickable 属性
func (n *UiaccNode) GetClickable() bool { return n.Clickable }

// GetSelected 获取控件的 selected 属性
func (n *UiaccNode) GetSelected() bool { return n.Selected }

// GetEnabled 获取控件的 enabled 属性
func (n *UiaccNode) GetEnabled() bool { return n.Enabled }

// GetScrollable 获取控件的 scrollable 属性
func (n *UiaccNode) GetScrollable() bool { return n.Scrollable }

// GetEditable 获取控件的 editable 属性
func (n *UiaccNode) GetEditable() bool { return n.Editable }

// GetChecked 获取控件的 checked 属性
func (n *UiaccNode) GetChecked() bool { return n.Checked }

// GetPassword 获取控件的 password 属性
func (n *UiaccNode) GetPassword() bool { return n.Password }

// GetChildCount 获取控件的子控件数目
func (n *UiaccNode) GetChildCount() int { return n.ChildCount }

// GetIndex 获取控件在父控件中的索引
func (n *UiaccNode) GetIndex() int { return n.IndexInParent }

// GetBounds 获取控件在屏幕上的范围（物理像素）
func (n *UiaccNode) GetBounds() UiaccRect {
	l := int(n.X)
	t := int(n.Y)
	r := int(n.X + n.W)
	bt := int(n.Y + n.H)
	w := r - l
	h := bt - t
	return UiaccRect{
		Left: l, Top: t, Right: r, Bottom: bt,
		Width: w, Height: h,
		CenterX: l + w/2, CenterY: t + h/2,
	}
}

// GetBoundsInParent 获取控件在父控件中的范围（物理像素）
func (n *UiaccNode) GetBoundsInParent() UiaccRect {
	if n.IndexInParent < 0 {
		return UiaccRect{}
	}
	l := int(n.BPX)
	t := int(n.BPY)
	r := int(n.BPX + n.BPW)
	bt := int(n.BPY + n.BPH)
	w := r - l
	h := bt - t
	return UiaccRect{
		Left: l, Top: t, Right: r, Bottom: bt,
		Width: w, Height: h,
		CenterX: l + w/2, CenterY: t + h/2,
	}
}

// GetId 获取控件的 accessibilityIdentifier
func (n *UiaccNode) GetId() string { return n.ID }

// GetText 获取控件的文本内容
func (n *UiaccNode) GetText() string { return n.Label }

// GetDesc 获取控件的描述内容（iOS 把 accessibilityValue 对齐到安卓的 contentDescription）
func (n *UiaccNode) GetDesc() string { return n.Value }

// GetPackageName 获取控件的包名
func (n *UiaccNode) GetPackageName() string { return n.Bundle }

// GetClassName 获取控件的类名（class2 为空时回退到 role）
func (n *UiaccNode) GetClassName() string {
	if n.Class2 != "" {
		return n.Class2
	}
	return n.Role
}

// ToString 返回节点的文字摘要，字段与安卓版 toString 对齐。
// 注：iOS sweep 已经在源头过滤离屏/幽灵节点，返回的节点天然可见，
// 因此这里不再输出 "visible" 字段。
func (n *UiaccNode) ToString() string {
	b := n.GetBounds()
	return fmt.Sprintf(
		"text=%s desc=%s id=%s className=%s packageName=%s bounds=[%d,%d,%d,%d] "+
			"clickable=%t scrollable=%t editable=%t selected=%t enabled=%t "+
			"checked=%t password=%t childCount=%d index=%d",
		n.GetText(), n.GetDesc(), n.GetId(), n.GetClassName(), n.GetPackageName(),
		b.Left, b.Top, b.Right, b.Bottom,
		n.GetClickable(), n.GetScrollable(), n.GetEditable(), n.GetSelected(), n.GetEnabled(),
		n.GetChecked(), n.GetPassword(),
		n.GetChildCount(), n.GetIndex(),
	)
}

// uiaccTree is immutable after publication. Relationships never cross refreshes.
type uiaccTree struct {
	nodes    []UiaccNode
	byID     map[uint64]int
	children map[int][]int
}

func (u *UiaccBackend) includeNode(n *UiaccNode) bool {
	for _, p := range u.preds {
		if p.field == uiaccFVisible {
			return true
		}
	}
	return n.Visible
}
func (n *UiaccNode) current() *UiaccNode {
	if n == nil || n.lease == nil || n.lease.released.Load() {
		return nil
	}
	if n.displayId > 0 {
		target, ok := VdisplayNodeTarget(n.displayId)
		if !ok || target != n.target {
			return nil
		}
	}
	p := n.lease.uiaccState.cache.Load()
	if p == nil || len(*p) == 0 {
		return nil
	}
	tree := (*p)[0].tree
	if tree == nil {
		return nil
	}
	index, ok := tree.byID[n.NativeID]
	if !ok {
		return nil
	}
	copy := tree.nodes[index]
	copy.lease = n.lease
	return &copy
}
func (n *UiaccNode) IsValid() bool { return n.current() != nil }
func (n *UiaccNode) relative(index int) *UiaccNode {
	if !n.IsValid() || n.tree == nil || index < 0 || index >= len(n.tree.nodes) {
		return nil
	}
	copy := n.tree.nodes[index]
	copy.lease = n.lease
	if !copy.IsValid() {
		return nil
	}
	return &copy
}
func (n *UiaccNode) GetParent() *UiaccNode {
	if n == nil {
		return nil
	}
	return n.relative(n.ParentIndex)
}
func (n *UiaccNode) GetChild(index int) *UiaccNode {
	if n == nil || n.tree == nil || index < 0 {
		return nil
	}
	for _, row := range n.tree.children[n.row] {
		if n.tree.nodes[row].IndexInParent == index {
			return n.relative(row)
		}
	}
	return nil
}
func (n *UiaccNode) GetChildren() []*UiaccNode {
	if !n.IsValid() || n.tree == nil {
		return nil
	}
	var out []*UiaccNode
	for _, row := range n.tree.children[n.row] {
		if v := n.relative(row); v != nil {
			out = append(out, v)
		}
	}
	return out
}
func (n *UiaccNode) GetSiblings() []*UiaccNode {
	if !n.IsValid() || n.tree == nil || n.ParentIndex < 0 {
		return nil
	}
	var out []*UiaccNode
	for _, row := range n.tree.children[n.ParentIndex] {
		if row != n.row {
			if v := n.relative(row); v != nil {
				out = append(out, v)
			}
		}
	}
	return out
}
func uiaccNativeAction(n *UiaccNode, op int, text string, start, end int) bool {
	if n == nil || strings.IndexByte(text, 0) >= 0 || start < 0 || end < 0 || int64(start) > 2147483647 || int64(end) > 2147483647 {
		return false
	}
	// Native actions retain one snapshot reference and use a separate action
	// mutex; waiting for an edit must not stop background snapshot collection.
	if !n.IsValid() {
		return false
	}
	str := C.CString(text)
	defer C.free(unsafe.Pointer(str))
	return C.AGUIAccAction(C.int(n.displayId), C.uint64_t(n.NativeID), C.int(op), str, C.int(start), C.int(end)) != 0
}
func (n *UiaccNode) ClickCenter() bool {
	uiaccSweepMu.Lock()
	defer uiaccSweepMu.Unlock()
	latest := n.current()
	if latest == nil {
		return false
	}
	b := latest.GetBounds()
	if !latest.Visible || b.Width <= 0 || b.Height <= 0 || b.CenterX < 0 || b.CenterY < 0 {
		return false
	}
	MotionTouchDown(b.CenterX, b.CenterY, 0, n.displayId)
	time.Sleep(25 * time.Millisecond)
	MotionTouchUp(b.CenterX, b.CenterY, 0, n.displayId)
	return true
}
func (n *UiaccNode) ClickLongClick() bool     { return uiaccNativeAction(n, 2, "", 0, 0) }
func (n *UiaccNode) Show() bool               { return uiaccNativeAction(n, 3, "", 0, 0) }
func (n *UiaccNode) SetText(text string) bool { return uiaccNativeAction(n, 10, text, 0, 0) }
func (n *UiaccNode) SetSelection(start, end int) bool {
	return uiaccNativeAction(n, 11, "", start, end)
}
func (n *UiaccNode) GetAccessibilityFocused() bool { return uiaccNativeAction(n, 101, "", 0, 0) }
func (n *UiaccNode) GetCheckable() bool            { return n != nil && n.Checkable }
func (n *UiaccNode) GetVisible() bool              { return n != nil && n.Visible }
func (n *UiaccNode) GetMultiLine() bool            { return n != nil && n.MultiLine }
func (u *UiaccBackend) Checkable(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFCheckable, op: uiaccOpBool, b: v})
}
func (u *UiaccBackend) Visible(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFVisible, op: uiaccOpBool, b: v})
}
func (u *UiaccBackend) MultiLine(v bool) *UiaccBackend {
	return u.add(uiaccPredicate{field: uiaccFMultiLine, op: uiaccOpBool, b: v})
}

func (n *UiaccNode) Copy() bool { return uiaccNativeAction(n, 12, "", 0, 0) }

func (n *UiaccNode) Cut() bool { return uiaccNativeAction(n, 13, "", 0, 0) }

func (n *UiaccNode) Paste() bool { return uiaccNativeAction(n, 14, "", 0, 0) }

// ScrollForward 通过命中节点的原生 AX 动作滚动，不注入坐标手势。
func (n *UiaccNode) ScrollForward() bool { return uiaccNativeAction(n, 20, "", 0, 0) }

// ScrollBackward 通过命中节点的原生 AX 动作滚动，不注入坐标手势。
func (n *UiaccNode) ScrollBackward() bool { return uiaccNativeAction(n, 21, "", 0, 0) }
