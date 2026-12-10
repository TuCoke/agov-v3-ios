//go:build ios

// Package uiacc provides iOS accessibility queries and host-owned UIKit node actions.
//
// 工作方式：
//
//   - New(displayId) 为对应屏幕启动或复用后台 goroutine，循环调 C 层
//     抓取目标应用节点 → 按源屏幕像素转换 → 覆盖该屏缓存，
//     之后 sleep 100ms 继续抓。
//
//   - FindOnce / Find 只在缓存上做纯 Go 匹配，返回的 *UiObject 直接
//     携带节点全部属性，后续 GetXxx() 不再走 CGO。
//
//   - Release() 引用计数归零时才真正停后台 goroutine。
package uiacc

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -Wno-deprecated-declarations -Wno-unused-function
#cgo LDFLAGS: -framework Foundation -framework CoreFoundation -framework CoreGraphics

#include "axcore.h"
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"gomaton.dev/sdk/internal/frameview"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"gomaton.dev/sdk/internal/axpoll"
	"gomaton.dev/sdk/internal/displayid"
	"gomaton.dev/sdk/internal/vdisplayhost"
	"gomaton.dev/sdk/motion"
)

// ======================================================================
// UiObject 与 Rect
// ======================================================================

// UiObject 是一个屏幕节点的全部属性快照。坐标单位：物理像素。
type UiObject struct {
	nativeHandle    uint64
	nativeCheckable bool
	nativeSource    *vdisplayhost.NodeSource
	displayId       int
	lease           *sessionLease
	target          string
	tree            []UiObject
	row             int
	nodeKey         string
	ParentIndex     int  `json:"parentIndex"`
	Visible         bool `json:"visible"`
	MultiLine       bool `json:"multiLine"`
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

func (n *UiObject) UnmarshalJSON(data []byte) error {
	type raw UiObject
	row := struct {
		*raw
		Key       string `json:"nodeKey"`
		Handle    uint64 `json:"handle"`
		Checkable bool   `json:"checkable"`
	}{raw: (*raw)(n)}
	n.ParentIndex = -1
	if err := json.Unmarshal(data, &row); err != nil {
		return err
	}
	n.nodeKey = row.Key
	n.nativeHandle, n.nativeCheckable = row.Handle, row.Checkable
	return nil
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

// ======================================================================
// 后台缓存 + 刷新循环
// ======================================================================

type displayState struct {
	cache   atomic.Pointer[[]UiObject]
	refs    int
	stop    chan struct{}
	alive   chan struct{}
	first   chan struct{}
	retired chan struct{}
}

// 根选择器、派生选择器与节点共享一次租用，Release 可重复调用。
type sessionLease struct {
	released atomic.Bool
	state    *displayState
}

var (
	loopMu  sync.Mutex
	loops   = make(map[int]*displayState)
	sweepMu sync.Mutex // AX runtime queries are serialized; caches remain per display.
)

func loopAcquire(displayId int) *sessionLease {
	for {
		loopMu.Lock()
		state := loops[displayId]
		if state != nil && state.refs == 0 {
			retired := state.retired
			loopMu.Unlock()
			<-retired
			continue
		}
		if state == nil {
			state = &displayState{stop: make(chan struct{}), alive: make(chan struct{}), first: make(chan struct{}), retired: make(chan struct{})}
			loops[displayId] = state
			go state.refresh(displayId)
		}
		state.refs++
		loopMu.Unlock()
		return &sessionLease{state: state}
	}
}

func (state *displayState) refresh(displayId int) {
	defer close(state.alive)
	sawFirst := false
	var lastErr string
	errStreak := 0
	var lastLog time.Time
	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()
	for {
		select {
		case <-state.stop:
			return
		default:
		}
		nodes, err := sweepOnce(displayId)
		if err == nil {
			state.cache.Store(&nodes)
			if !sawFirst {
				sawFirst = true
				close(state.first)
			}
			if errStreak > 0 {
				fmt.Fprintf(os.Stderr, "uiacc: display=%d AX recovered after %d failures; nodes=%d\n", displayId, errStreak, len(nodes))
			}
			errStreak = 0
		} else {
			// Never retain nodes from a destroyed screen or the previous application.
			state.cache.Store(nil)
			errStreak++
			msg := err.Error()
			if errStreak == 1 || time.Since(lastLog) >= 30*time.Second || msg != lastErr {
				fmt.Fprintf(os.Stderr, "uiacc: display=%d sweep failed (#%d): %s\n", displayId, errStreak, msg)
				lastErr = msg
				lastLog = time.Now()
			}
		}
		timer.Reset(axpoll.Delay(errStreak))
		select {
		case <-state.stop:
			return
		case <-timer.C:
		}
	}
}

func (u *Uiacc) snapshot() []UiObject {
	if u == nil || u.lease == nil || u.lease.released.Load() {
		return nil
	}
	p := u.lease.state.cache.Load()
	if p == nil {
		return nil
	}
	return *p
}

func sweepOnce(displayId int) ([]UiObject, error) {
	if displayId > 0 {
		var nodes []UiObject
		var token string
		var err error
		if source, ok := vdisplayhost.LookupNodeSource(displayId); source.ContextSource == "frontboard" {
			if !ok {
				return nil, errors.New("secondary AX scene has no live render context")
			}
			if source.NodeToken == "" || source.SceneID == "" || source.Generation == 0 || source.PID <= 1 {
				return nil, errors.New("secondary AX source is not ready")
			}
			sweepMu.Lock()
			var buf [256]C.char
			p := C.AGUIAccSweepForContext(C.int(displayId), C.int(source.PID), C.uint32_t(source.ContextID), C.int(source.Width), C.int(source.Height), C.double(source.Scale), &buf[0], C.size_t(len(buf)))
			if p == nil {
				err = fmt.Errorf("secondary AX: %s", C.GoString(&buf[0]))
			} else {
				err = json.Unmarshal([]byte(C.GoString(p)), &nodes)
				C.free(unsafe.Pointer(p))
			}
			sweepMu.Unlock()
			if err != nil {
				return nil, err
			}
			if after, valid := vdisplayhost.LookupNodeSource(displayId); !valid || after != source {
				C.AGUIAccForget(C.int(displayId))
				return nil, errors.New("secondary AX source changed")
			}
			for _, n := range nodes {
				if n.Bundle != "" && n.Bundle != source.BundleID {
					C.AGUIAccForget(C.int(displayId))
					return nil, errors.New("secondary AX bundle mismatch")
				}
			}
			for i := range nodes {
				nodes[i].nativeSource = &source
				if nodes[i].Password {
					nodes[i].Label, nodes[i].Value = "", ""
				}
			}
			token = source.NodeToken
		} else {
			token, err = vdisplayhost.ReadNodes(displayId, &nodes)
		}
		if err != nil {
			return nil, err
		}
		for i := range nodes {
			nodes[i].displayId, nodes[i].target = displayId, token
		}
		for i := range nodes {
			nodes[i].row = i
			nodes[i].tree = nodes
		}
		return nodes, nil
	}
	sweepMu.Lock()
	defer sweepMu.Unlock()
	var errBuf [256]C.char
	cstr := C.AGUIAccSweep(0, 0, 0, 0, 0, &errBuf[0], C.size_t(len(errBuf)))
	if cstr == nil {
		msg := C.GoString(&errBuf[0])
		if msg == "" {
			msg = "AGUIAccSweep returned NULL"
		}
		return nil, errors.New(msg)
	}
	defer C.free(unsafe.Pointer(cstr))

	raw := C.GoString(cstr)
	var nodes []UiObject
	if err := json.Unmarshal([]byte(raw), &nodes); err != nil {
		return nil, err
	}
	for i := range nodes {
		if nodes[i].Password {
			nodes[i].Label, nodes[i].Value = "", ""
		}
	}
	for i := range nodes {
		nodes[i].row = i
		nodes[i].tree = nodes
	}
	return nodes, nil
}

// ======================================================================
// Uiacc：选择器链
// ======================================================================

type predOp int

const (
	opStrEq predOp = iota
	opStrContains
	opStrStarts
	opStrEnds
	opStrMatches
	opBool
	opIntEq
	opBoundsEq
	opBoundsInside
	opBoundsContains
)

type predField int

const (
	fText predField = iota
	fDesc
	fId
	fClass
	fPackage

	fCheckable
	fVisible
	fMultiLine
	fClickable
	fEnabled
	fSelected
	fScrollable
	fEditable
	fChecked
	fPassword
	fIndex

	fBounds
)

type predicate struct {
	field predField
	op    predOp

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
type Uiacc struct {
	preds     []predicate
	displayId int
	lease     *sessionLease
}

func (u *Uiacc) add(p predicate) *Uiacc {
	np := make([]predicate, len(u.preds), len(u.preds)+1)
	copy(np, u.preds)
	np = append(np, p)
	return &Uiacc{preds: np, displayId: u.displayId, lease: u.lease}
}

func (u *Uiacc) match(n *UiObject) bool {
	for i := range u.preds {
		if !evalPred(&u.preds[i], n) {
			return false
		}
	}
	return true
}

func evalPred(p *predicate, n *UiObject) bool {
	switch p.field {
	case fText:
		return evalStr(p, n.Label)
	case fDesc:
		return evalStr(p, n.Value)
	case fId:
		return evalStr(p, n.ID)
	case fClass:
		cls := n.Class2
		if cls == "" {
			cls = n.Role
		}
		return evalStr(p, cls)
	case fPackage:
		return evalStr(p, n.Bundle)

	case fCheckable:
		return n.GetCheckable() == p.b
	case fVisible:
		return n.GetVisible() == p.b
	case fMultiLine:
		return n.GetMultiLine() == p.b
	case fClickable:
		return p.op == opBool && n.Clickable == p.b
	case fEnabled:
		return p.op == opBool && n.Enabled == p.b
	case fSelected:
		return p.op == opBool && n.Selected == p.b
	case fScrollable:
		return p.op == opBool && n.Scrollable == p.b
	case fEditable:
		return p.op == opBool && n.Editable == p.b
	case fChecked:
		return p.op == opBool && n.Checked == p.b
	case fPassword:
		return p.op == opBool && n.Password == p.b
	case fIndex:
		return p.op == opIntEq && n.IndexInParent == p.i

	case fBounds:
		nl, nt := n.X, n.Y
		nr, nb := n.X+n.W, n.Y+n.H
		switch p.op {
		case opBoundsEq:
			return nl == p.l && nt == p.t && nr == p.r && nb == p.bt
		case opBoundsInside:
			return nl >= p.l && nt >= p.t && nr <= p.r && nb <= p.bt
		case opBoundsContains:
			return nl <= p.l && nt <= p.t && nr >= p.r && nb >= p.bt
		}
	}
	return false
}

func evalStr(p *predicate, got string) bool {
	switch p.op {
	case opStrEq:
		return got == p.s
	case opStrContains:
		return strings.Contains(got, p.s)
	case opStrStarts:
		return strings.HasPrefix(got, p.s)
	case opStrEnds:
		return strings.HasSuffix(got, p.s)
	case opStrMatches:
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
func New(displayId ...int) *Uiacc {
	id := displayid.First(displayId)
	if id < 0 {
		id = 0
	}
	lease := loopAcquire(id)
	select {
	case <-lease.state.first:
	// Cold AX startup may require a bounded mobile helper (3s) followed by
	// snapshot recovery. Do not return before that first recovery can complete.
	case <-time.After(8 * time.Second):
		fmt.Fprintf(os.Stderr, "uiacc: display=%d initial AX readiness timed out; collector remains active until Release\n", id)
	}
	return &Uiacc{displayId: id, lease: lease}
}

// Release 释放当前 Uiacc 对象持有的引用。
// 当所有 Uiacc 对象都调用 Release 后，才真正关闭后台扫描循环。
func (u *Uiacc) Release() {
	if u == nil || u.lease == nil || u.lease.released.Swap(true) {
		return
	}
	state := u.lease.state
	loopMu.Lock()
	state.refs--
	last := state.refs == 0
	if last {
		close(state.stop)
	}
	loopMu.Unlock()
	if last {
		<-state.alive
		state.cache.Store(nil)
		C.AGUIAccForget(C.int(u.displayId))
		loopMu.Lock()
		delete(loops, u.displayId)
		close(state.retired)
		loopMu.Unlock()
	}
}

// ----- 选择器：字符串类 -----

// Text 设置选择器的 text 属性
func (u *Uiacc) Text(v string) *Uiacc {
	return u.add(predicate{field: fText, op: opStrEq, s: v})
}

// TextContains 设置选择器的 textContains 属性
func (u *Uiacc) TextContains(v string) *Uiacc {
	return u.add(predicate{field: fText, op: opStrContains, s: v})
}

// TextStartsWith 设置选择器的 textStartsWith 属性
func (u *Uiacc) TextStartsWith(v string) *Uiacc {
	return u.add(predicate{field: fText, op: opStrStarts, s: v})
}

// TextEndsWith 设置选择器的 textEndsWith 属性
func (u *Uiacc) TextEndsWith(v string) *Uiacc {
	return u.add(predicate{field: fText, op: opStrEnds, s: v})
}

// TextMatches 设置选择器的 textMatches 属性
func (u *Uiacc) TextMatches(pattern string) *Uiacc {
	re, _ := regexp.Compile(pattern)
	return u.add(predicate{field: fText, op: opStrMatches, s: pattern, re: re})
}

// Desc 设置选择器的 desc 属性
func (u *Uiacc) Desc(v string) *Uiacc {
	return u.add(predicate{field: fDesc, op: opStrEq, s: v})
}

// DescContains 设置选择器的 descContains 属性
func (u *Uiacc) DescContains(v string) *Uiacc {
	return u.add(predicate{field: fDesc, op: opStrContains, s: v})
}

// DescStartsWith 设置选择器的 descStartsWith 属性
func (u *Uiacc) DescStartsWith(v string) *Uiacc {
	return u.add(predicate{field: fDesc, op: opStrStarts, s: v})
}

// DescEndsWith 设置选择器的 descEndsWith 属性
func (u *Uiacc) DescEndsWith(v string) *Uiacc {
	return u.add(predicate{field: fDesc, op: opStrEnds, s: v})
}

// DescMatches 设置选择器的 descMatches 属性
func (u *Uiacc) DescMatches(pattern string) *Uiacc {
	re, _ := regexp.Compile(pattern)
	return u.add(predicate{field: fDesc, op: opStrMatches, s: pattern, re: re})
}

// Id 设置选择器的 id 属性
func (u *Uiacc) Id(v string) *Uiacc {
	return u.add(predicate{field: fId, op: opStrEq, s: v})
}

// IdContains 设置选择器的 idContains 属性
func (u *Uiacc) IdContains(v string) *Uiacc {
	return u.add(predicate{field: fId, op: opStrContains, s: v})
}

// IdStartsWith 设置选择器的 idStartsWith 属性
func (u *Uiacc) IdStartsWith(v string) *Uiacc {
	return u.add(predicate{field: fId, op: opStrStarts, s: v})
}

// IdEndsWith 设置选择器的 idEndsWith 属性
func (u *Uiacc) IdEndsWith(v string) *Uiacc {
	return u.add(predicate{field: fId, op: opStrEnds, s: v})
}

// IdMatches 设置选择器的 idMatches 属性
func (u *Uiacc) IdMatches(pattern string) *Uiacc {
	re, _ := regexp.Compile(pattern)
	return u.add(predicate{field: fId, op: opStrMatches, s: pattern, re: re})
}

// ClassName 设置选择器的 className 属性
func (u *Uiacc) ClassName(v string) *Uiacc {
	return u.add(predicate{field: fClass, op: opStrEq, s: v})
}

// ClassNameContains 设置选择器的 classNameContains 属性
func (u *Uiacc) ClassNameContains(v string) *Uiacc {
	return u.add(predicate{field: fClass, op: opStrContains, s: v})
}

// ClassNameStartsWith 设置选择器的 classNameStartsWith 属性
func (u *Uiacc) ClassNameStartsWith(v string) *Uiacc {
	return u.add(predicate{field: fClass, op: opStrStarts, s: v})
}

// ClassNameEndsWith 设置选择器的 classNameEndsWith 属性
func (u *Uiacc) ClassNameEndsWith(v string) *Uiacc {
	return u.add(predicate{field: fClass, op: opStrEnds, s: v})
}

// ClassNameMatches 设置选择器的 classNameMatches 属性
func (u *Uiacc) ClassNameMatches(pattern string) *Uiacc {
	re, _ := regexp.Compile(pattern)
	return u.add(predicate{field: fClass, op: opStrMatches, s: pattern, re: re})
}

// PackageName 设置选择器的 packageName 属性
func (u *Uiacc) PackageName(v string) *Uiacc {
	return u.add(predicate{field: fPackage, op: opStrEq, s: v})
}

// PackageNameContains 设置选择器的 packageNameContains 属性
func (u *Uiacc) PackageNameContains(v string) *Uiacc {
	return u.add(predicate{field: fPackage, op: opStrContains, s: v})
}

// PackageNameStartsWith 设置选择器的 packageNameStartsWith 属性
func (u *Uiacc) PackageNameStartsWith(v string) *Uiacc {
	return u.add(predicate{field: fPackage, op: opStrStarts, s: v})
}

// PackageNameEndsWith 设置选择器的 packageNameEndsWith 属性
func (u *Uiacc) PackageNameEndsWith(v string) *Uiacc {
	return u.add(predicate{field: fPackage, op: opStrEnds, s: v})
}

// PackageNameMatches 设置选择器的 packageNameMatches 属性
func (u *Uiacc) PackageNameMatches(pattern string) *Uiacc {
	re, _ := regexp.Compile(pattern)
	return u.add(predicate{field: fPackage, op: opStrMatches, s: pattern, re: re})
}

// ----- 选择器：bounds（物理像素） -----

// Bounds 设置选择器的 bounds 属性
func (u *Uiacc) Bounds(left, top, right, bottom int) *Uiacc {
	return u.add(predicate{
		field: fBounds, op: opBoundsEq,
		l: float32(left), t: float32(top), r: float32(right), bt: float32(bottom),
	})
}

// BoundsInside 设置选择器的 boundsInside 属性
func (u *Uiacc) BoundsInside(left, top, right, bottom int) *Uiacc {
	return u.add(predicate{
		field: fBounds, op: opBoundsInside,
		l: float32(left), t: float32(top), r: float32(right), bt: float32(bottom),
	})
}

// BoundsContains 设置选择器的 boundsContains 属性
func (u *Uiacc) BoundsContains(left, top, right, bottom int) *Uiacc {
	return u.add(predicate{
		field: fBounds, op: opBoundsContains,
		l: float32(left), t: float32(top), r: float32(right), bt: float32(bottom),
	})
}

// ----- 选择器：bool 类 -----

// Clickable 设置选择器的 clickable 属性
func (u *Uiacc) Clickable(v bool) *Uiacc {
	return u.add(predicate{field: fClickable, op: opBool, b: v})
}

// Selected 设置选择器的 selected 属性
func (u *Uiacc) Selected(v bool) *Uiacc {
	return u.add(predicate{field: fSelected, op: opBool, b: v})
}

// Enabled 设置选择器的 enabled 属性
func (u *Uiacc) Enabled(v bool) *Uiacc {
	return u.add(predicate{field: fEnabled, op: opBool, b: v})
}

// Scrollable 设置选择器的 scrollable 属性
func (u *Uiacc) Scrollable(v bool) *Uiacc {
	return u.add(predicate{field: fScrollable, op: opBool, b: v})
}

// Editable 设置选择器的 editable 属性
func (u *Uiacc) Editable(v bool) *Uiacc {
	return u.add(predicate{field: fEditable, op: opBool, b: v})
}

// Checked 设置选择器的 checked 属性
func (u *Uiacc) Checked(v bool) *Uiacc {
	return u.add(predicate{field: fChecked, op: opBool, b: v})
}

// Password 设置选择器的 password 属性
func (u *Uiacc) Password(v bool) *Uiacc {
	return u.add(predicate{field: fPassword, op: opBool, b: v})
}

// Index 设置选择器的 index 属性
func (u *Uiacc) Index(v int) *Uiacc {
	return u.add(predicate{field: fIndex, op: opIntEq, i: v})
}

// ----- 生命：查找 + 动作 -----

// Click 点击屏幕上的文本（先按 text 匹配，未命中再按 desc 匹配）
func (u *Uiacc) Click(text string) bool {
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
func (u *Uiacc) WaitFor(timeout int) *UiObject {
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
func (u *Uiacc) FindOnce() *UiObject {
	nodes := u.snapshot()
	for i := range nodes {
		if u.match(&nodes[i]) {
			n := nodes[i]
			n.lease = u.lease
			return &n
		}
	}
	return nil
}

// Find 查找所有符合条件的节点，返回它们在查询瞬间的属性快照数组。
func (u *Uiacc) Find() []*UiObject {
	nodes := u.snapshot()
	var out []*UiObject
	for i := range nodes {
		if u.match(&nodes[i]) {
			n := nodes[i]
			n.lease = u.lease
			out = append(out, &n)
		}
	}
	return out
}

// Click 点击该控件，并返回是否点击成功
func (n *UiObject) Click() bool {
	if n != nil && n.nativeHandle != 0 {
		return n.nativeAction(1, "", 0, 0)
	}
	return n.clickPoint()
}

func (n *UiObject) clickPoint() bool {
	if n == nil || (n.lease != nil && n.lease.released.Load()) {
		return false
	}
	b := n.GetBounds()
	if b.Width <= 0 || b.Height <= 0 {
		return false
	}
	if n.displayId > 0 {
		return vdisplayhost.ClickNode(n.displayId, n.target, b.CenterX, b.CenterY)
	}
	motion.Click(b.CenterX, b.CenterY, 0, n.displayId)
	return true
}

// ----- 读取（与安卓版 Getter 一一对应） -----

// GetClickable 获取控件的 clickable 属性
func (n *UiObject) GetClickable() bool { return n.Clickable }

// GetSelected 获取控件的 selected 属性
func (n *UiObject) GetSelected() bool { return n.Selected }

// GetEnabled 获取控件的 enabled 属性
func (n *UiObject) GetEnabled() bool { return n.Enabled }

// GetScrollable 获取控件的 scrollable 属性
func (n *UiObject) GetScrollable() bool { return n.Scrollable }

// GetEditable 获取控件的 editable 属性
func (n *UiObject) GetEditable() bool { return n.Editable }

// GetChecked 获取控件的 checked 属性
func (n *UiObject) GetChecked() bool { return n.Checked }

// GetPassword 获取控件的 password 属性
func (n *UiObject) GetPassword() bool { return n.Password }

// GetChildCount 获取控件的子控件数目
func (n *UiObject) GetChildCount() int { return n.ChildCount }

// GetIndex 获取控件在父控件中的索引
func (n *UiObject) GetIndex() int { return n.IndexInParent }

// GetBounds 获取控件在屏幕上的范围（物理像素）
func (n *UiObject) GetBounds() Rect {
	l := int(n.X)
	t := int(n.Y)
	r := int(n.X + n.W)
	bt := int(n.Y + n.H)
	w := r - l
	h := bt - t
	return Rect{
		Left: l, Top: t, Right: r, Bottom: bt,
		Width: w, Height: h,
		CenterX: l + w/2, CenterY: t + h/2,
	}
}

// GetBoundsInParent 获取控件在父控件中的范围（物理像素）
func (n *UiObject) GetBoundsInParent() Rect {
	if n.IndexInParent < 0 {
		return Rect{}
	}
	l := int(n.BPX)
	t := int(n.BPY)
	r := int(n.BPX + n.BPW)
	bt := int(n.BPY + n.BPH)
	w := r - l
	h := bt - t
	return Rect{
		Left: l, Top: t, Right: r, Bottom: bt,
		Width: w, Height: h,
		CenterX: l + w/2, CenterY: t + h/2,
	}
}

// GetId 获取控件的 accessibilityIdentifier
func (n *UiObject) GetId() string { return n.ID }

// GetText 获取控件的文本内容
func (n *UiObject) GetText() string { return n.Label }

// GetDesc 获取控件的描述内容（iOS 把 accessibilityValue 对齐到安卓的 contentDescription）
func (n *UiObject) GetDesc() string { return n.Value }

// GetPackageName 获取控件的包名
func (n *UiObject) GetPackageName() string { return n.Bundle }

// GetClassName 获取控件的类名（class2 为空时回退到 role）
func (n *UiObject) GetClassName() string {
	if n.Class2 != "" {
		return n.Class2
	}
	return n.Role
}

// ToString 返回节点的文字摘要，字段与安卓版 toString 对齐。
// 注：iOS sweep 已经在源头过滤离屏/幽灵节点，返回的节点天然可见，
// 因此这里不再输出 "visible" 字段。
func (n *UiObject) ToString() string {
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

func (u *Uiacc) Checkable(v bool) *Uiacc {
	return u.add(predicate{field: fCheckable, op: opBool, b: v})
}
func (u *Uiacc) Visible(v bool) *Uiacc { return u.add(predicate{field: fVisible, op: opBool, b: v}) }
func (u *Uiacc) MultiLine(v bool) *Uiacc {
	return u.add(predicate{field: fMultiLine, op: opBool, b: v})
}
func (n *UiObject) GetCheckable() bool { return n != nil && (n.nativeCheckable || n.Toggle) }
func (n *UiObject) GetVisible() bool {
	return n != nil && (n.Visible || n.displayId == 0 && n.W > 0 && n.H > 0)
}
func (n *UiObject) GetMultiLine() bool { return n != nil && (n.MultiLine || n.Class2 == "UITextView") }
func (n *UiObject) action(name, text string, start, end int) bool {
	if n == nil || n.lease == nil || n.lease.released.Load() {
		return false
	}
	if n.nativeHandle == 0 && name != "valid" && name != "focused" {
		defer frameview.Invalidate(n.displayId)
	}
	if n.nativeHandle != 0 {
		ops := map[string]int{"valid": 0, "setText": 10, "selection": 11, "copy": 12, "cut": 13, "paste": 14, "scrollForward": 20, "scrollBackward": 21, "focused": 101, "show": 3}
		op, ok := ops[name]
		return ok && n.nativeAction(op, text, start, end)
	}
	if n.displayId == 0 {
		return n.IsValid() && vdisplayhost.PrimaryNodeAction(n.Bundle, n.ID, name, text, start, end)
	}
	return vdisplayhost.NodeAction(n.displayId, n.target, n.nodeKey, name, text, start, end)
}
func (n *UiObject) IsValid() bool {
	if n == nil || n.lease == nil || n.lease.released.Load() {
		return false
	}
	if n.nativeHandle != 0 {
		return n.nativeAction(0, "", 0, 0)
	}
	if n.displayId > 0 {
		return n.action("valid", "", 0, 0)
	}
	latest := n.lease.state.cache.Load()
	if latest == nil || n.row < 0 || n.row >= len(*latest) {
		return false
	}
	v := (*latest)[n.row]
	return v.ID == n.ID && v.Bundle == n.Bundle && v.Class2 == n.Class2 && v.ParentIndex == n.ParentIndex && v.IndexInParent == n.IndexInParent && v.GetBounds() == n.GetBounds()
}
func (n *UiObject) relative(row int) *UiObject {
	if row < 0 || row >= len(n.tree) {
		return nil
	}
	v := n.tree[row]
	v.lease = n.lease
	return &v
}
func (n *UiObject) GetParent() *UiObject {
	if !n.IsValid() {
		return nil
	}
	return n.relative(n.ParentIndex)
}
func (n *UiObject) GetChild(index int) *UiObject {
	if !n.IsValid() || index < 0 {
		return nil
	}
	for i, v := range n.tree {
		if v.ParentIndex == n.row && v.IndexInParent == index {
			return n.relative(i)
		}
	}
	return nil
}
func (n *UiObject) GetChildren() []*UiObject {
	if !n.IsValid() {
		return nil
	}
	var out []*UiObject
	for i, v := range n.tree {
		if v.ParentIndex == n.row {
			out = append(out, n.relative(i))
		}
	}
	return out
}
func (n *UiObject) GetSiblings() []*UiObject {
	if !n.IsValid() || n.ParentIndex < 0 {
		return nil
	}
	var out []*UiObject
	for i, v := range n.tree {
		if i != n.row && v.ParentIndex == n.ParentIndex {
			out = append(out, n.relative(i))
		}
	}
	return out
}
func (n *UiObject) ClickCenter() bool {
	if !n.IsValid() {
		return false
	}
	if n.nativeHandle != 0 {
		latest := n.currentNative()
		return latest != nil && latest.GetVisible() && latest.clickPoint()
	}
	return n.clickPoint()
}
func (n *UiObject) ClickLongClick() bool {
	if n != nil && n.nativeHandle != 0 {
		return n.nativeAction(2, "", 0, 0)
	}
	if !n.IsValid() || !n.GetVisible() || n.displayId != 0 {
		return false
	}
	r := n.GetBounds()
	motion.LongClick(r.CenterX, r.CenterY, 500, 0, 0)
	return true
}
func (n *UiObject) SetText(text string) bool { return n.action("setText", text, 0, 0) }
func (n *UiObject) SetSelection(start, end int) bool {
	return start >= 0 && end >= start && n.action("selection", "", start, end)
}
func (n *UiObject) GetAccessibilityFocused() bool { return n.action("focused", "", 0, 0) }
func (n *UiObject) Copy() bool                    { return n.action("copy", "", 0, 0) }
func (n *UiObject) Cut() bool                     { return n.action("cut", "", 0, 0) }
func (n *UiObject) Paste() bool                   { return n.action("paste", "", 0, 0) }
func (n *UiObject) ScrollForward() bool           { return n.action("scrollForward", "", 0, 0) }
func (n *UiObject) ScrollBackward() bool          { return n.action("scrollBackward", "", 0, 0) }
func (n *UiObject) Show() bool                    { return n.action("show", "", 0, 0) }
