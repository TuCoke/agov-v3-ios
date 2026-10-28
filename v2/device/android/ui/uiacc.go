// Package uiacc UI 控件树读取 + 链式选择器(仿 AutoGo uiacc)。
// 底层用 `uiautomator dump` 读当前界面控件树 XML —— shell/root 即可,**无需开启无障碍服务**。
// 特点:按 文字/描述/id/类名 找控件,分辨率/位置无关,比找图/坐标稳。
// 代价:一次约 1~2s、是快照(非事件级)、个别加密窗口(FLAG_SECURE)读不到。
package uiacc

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/system/shell"
)

// Node 一个 UI 控件(树已扁平化,前序 DFS)。坐标为像素。
// 状态位/parent/index 由 dump 带出:状态位供状态选择器,parent/index 供树导航(GetParent/Children)。
type Node struct {
	Text  string `json:"text"`
	Desc  string `json:"desc"`
	ID    string `json:"id"`
	Class string `json:"class"`
	Pkg   string `json:"pkg"`
	// 状态位(对标 AutoGo uiacc 的状态选择器)
	Clickable     bool `json:"clickable"`
	LongClickable bool `json:"longClickable"`
	Checkable     bool `json:"checkable"`
	Checked       bool `json:"checked"`
	Scrollable    bool `json:"scrollable"`
	Editable      bool `json:"editable"`
	Enabled       bool `json:"enabled"`
	Selected      bool `json:"selected"`
	Focusable     bool `json:"focusable"`
	Focused       bool `json:"focused"`
	Password      bool `json:"password"`
	// 层级(树导航)
	Index  int `json:"index"`  // 在父节点中的序号
	Parent int `json:"parent"` // 父节点扁平索引(-1=根)
	Self   int `json:"-"`      // 本节点扁平索引(Dump 后由 Go 回填,不走 JSON)
	// 边界像素
	X1 int `json:"x1"`
	Y1 int `json:"y1"`
	X2 int `json:"x2"`
	Y2 int `json:"y2"`
}

// CenterX/CenterY 控件中心像素坐标。
func (n Node) CenterX() int { return (n.X1 + n.X2) / 2 }
func (n Node) CenterY() int { return (n.Y1 + n.Y2) / 2 }

// Width/Height 控件像素宽高。
func (n Node) Width() int  { return n.X2 - n.X1 }
func (n Node) Height() int { return n.Y2 - n.Y1 }

// IsRoot 是否根节点。
func (n Node) IsRoot() bool { return n.Parent < 0 }

// ---- 树导航(对标 AutoGo UiObject.GetParent/GetChild/GetChildren)----
// 节点扁平但带 parent/index/self,可 O(n) 还原父子关系。

// ParentOf 返回 n 的父节点;无父(根)返回 false。
func ParentOf(nodes []Node, n Node) (Node, bool) {
	if n.Parent < 0 || n.Parent >= len(nodes) {
		return Node{}, false
	}
	return nodes[n.Parent], true
}

// ChildrenOf 返回 n 的直接子节点(按 Index 天然有序,因扁平表是前序)。
func ChildrenOf(nodes []Node, n Node) []Node {
	var out []Node
	for _, c := range nodes {
		if c.Parent == n.Self {
			out = append(out, c)
		}
	}
	return out
}

// ChildAt 返回 n 的第 i 个直接子节点。
func ChildAt(nodes []Node, n Node, i int) (Node, bool) {
	for _, c := range nodes {
		if c.Parent == n.Self && c.Index == i {
			return c, true
		}
	}
	return Node{}, false
}

// fillSelf 回填每个节点的扁平索引(= 数组下标,与 dump 中的 parent 引用一致)。
func fillSelf(nodes []Node) {
	for i := range nodes {
		nodes[i].Self = i
	}
}

// ---- XML 解析(uiautomator 的嵌套 node)----

type xmlNode struct {
	Text          string    `xml:"text,attr"`
	Desc          string    `xml:"content-desc,attr"`
	ID            string    `xml:"resource-id,attr"`
	Class         string    `xml:"class,attr"`
	Pkg           string    `xml:"package,attr"`
	Clickable     string    `xml:"clickable,attr"`
	LongClickable string    `xml:"long-clickable,attr"`
	Checkable     string    `xml:"checkable,attr"`
	Checked       string    `xml:"checked,attr"`
	Scrollable    string    `xml:"scrollable,attr"`
	Enabled       string    `xml:"enabled,attr"`
	Selected      string    `xml:"selected,attr"`
	Focusable     string    `xml:"focusable,attr"`
	Focused       string    `xml:"focused,attr"`
	Password      string    `xml:"password,attr"`
	Bounds        string    `xml:"bounds,attr"`
	Nodes         []xmlNode `xml:"node"`
	// 注:uiautomator XML 无 editable 属性,该状态仅 utils.dex 路径可得(此处恒 false)。
}

type hierarchy struct {
	Nodes []xmlNode `xml:"node"`
}

// Dump 读当前界面控件树,返回扁平节点列表。
// ① 优先走 utils.dex 的 UiAutomation(毫秒级、可 performAction,= AutoGo 方案);
// ② 不可用则回退 sh `uiautomator dump`(慢/只读,失败重试一次)。
// 注:两者底层同一服务,不能并存——utils 通了就不再跑 sh dump。
func Dump() ([]Node, error) {
	if nodes, ok := dumpViaUtils(); ok {
		fillSelf(nodes)
		return nodes, nil
	}
	nodes, err := dumpOnce()
	if err != nil || len(nodes) == 0 {
		nodes, err = dumpOnce() // 界面未 idle 时首次可能失败,重试一次
	}
	fillSelf(nodes)
	return nodes, err
}

// dumpViaUtils 经 utils.dex(UiAutomation)拿控件树。回执 "ok <base64(JSON 节点数组)>"。
func dumpViaUtils() ([]Node, bool) {
	reply, ok := motion.UtilsExec("ui.dump")
	if !ok {
		return nil, false
	}
	// 回执 = "ok <原始 JSON>"(桥已改长度前缀分帧,树直传、不再 base64)。取首个空格后即 JSON。
	sp := strings.IndexByte(reply, ' ')
	if sp < 0 {
		return nil, false
	}
	var nodes []Node
	if json.Unmarshal([]byte(reply[sp+1:]), &nodes) != nil {
		return nil, false
	}
	return nodes, true
}

func dumpOnce() ([]Node, error) {
	out, err := shell.Out("uiautomator dump /data/local/tmp/autogov2/uidump.xml >/dev/null 2>&1; cat /data/local/tmp/autogov2/uidump.xml 2>/dev/null")
	if err != nil {
		return nil, err
	}
	i := strings.Index(out, "<hierarchy")
	if i < 0 {
		return nil, fmt.Errorf("dump 无有效 XML(界面可能未就绪或受保护)")
	}
	var h hierarchy
	if err := xml.Unmarshal([]byte(out[i:]), &h); err != nil {
		return nil, fmt.Errorf("解析控件树失败: %v", err)
	}
	var flat []Node
	var walk func(ns []xmlNode, parentIdx int)
	walk = func(ns []xmlNode, parentIdx int) {
		for ci, x := range ns {
			self := len(flat)
			n := Node{
				Text: x.Text, Desc: x.Desc, ID: x.ID, Class: x.Class, Pkg: x.Pkg,
				Clickable: x.Clickable == "true", LongClickable: x.LongClickable == "true",
				Checkable: x.Checkable == "true", Checked: x.Checked == "true",
				Scrollable: x.Scrollable == "true", Enabled: x.Enabled == "true",
				Selected: x.Selected == "true", Focusable: x.Focusable == "true",
				Focused: x.Focused == "true", Password: x.Password == "true",
				Index: ci, Parent: parentIdx,
			}
			n.X1, n.Y1, n.X2, n.Y2 = parseBounds(x.Bounds)
			flat = append(flat, n)
			walk(x.Nodes, self)
		}
	}
	walk(h.Nodes, -1)
	return flat, nil
}

// parseBounds 解析 "[x1,y1][x2,y2]"。
func parseBounds(s string) (x1, y1, x2, y2 int) {
	fs := strings.Fields(strings.NewReplacer("[", " ", "]", " ", ",", " ").Replace(s))
	if len(fs) == 4 {
		x1, _ = strconv.Atoi(fs[0])
		y1, _ = strconv.Atoi(fs[1])
		x2, _ = strconv.Atoi(fs[2])
		y2, _ = strconv.Atoi(fs[3])
	}
	return
}

// ---- 链式选择器(仿 AutoGo:.Text("登录").Clickable().FindOne())----

// Selector 选择条件(空/nil 条件不参与匹配)。对标 AutoGo uiacc:文本/描述/id/类 + 状态位 + 几何。
type Selector struct {
	text, textContains, textStartsWith, textEndsWith, textMatches string
	desc, descContains, descEndsWith, descMatches                 string
	id, idContains, idEndsWith, idMatches                         string
	class, classEndsWith, classMatches                            string
	pkg                                                           string
	// 状态选择器(nil=不约束;非 nil=要求该状态==*值)
	clickable, longClickable, checkable, checked, scrollable  *bool
	editable, enabled, selected, focusable, focused, password *bool
	// 层级/几何
	index          *int
	boundsExact    *[4]int // 边界完全相等 [x1,y1,x2,y2]
	boundsInside   *[4]int // 控件完全落在该区域内
	boundsContains *[4]int // 控件完全包含该区域
}

func pbool(v bool) *bool { return &v }

func New() *Selector { return &Selector{} }

// 文本/描述/id/类(空串不约束)
func (s *Selector) Text(v string) *Selector           { s.text = v; return s }
func (s *Selector) TextContains(v string) *Selector   { s.textContains = v; return s }
func (s *Selector) TextStartsWith(v string) *Selector { s.textStartsWith = v; return s }
func (s *Selector) TextEndsWith(v string) *Selector   { s.textEndsWith = v; return s }
func (s *Selector) TextMatches(v string) *Selector    { s.textMatches = v; return s }
func (s *Selector) Desc(v string) *Selector           { s.desc = v; return s }
func (s *Selector) DescContains(v string) *Selector   { s.descContains = v; return s }
func (s *Selector) DescEndsWith(v string) *Selector   { s.descEndsWith = v; return s }
func (s *Selector) DescMatches(v string) *Selector    { s.descMatches = v; return s }
func (s *Selector) ID(v string) *Selector             { s.id = v; return s }
func (s *Selector) IDContains(v string) *Selector     { s.idContains = v; return s }
func (s *Selector) IDEndsWith(v string) *Selector     { s.idEndsWith = v; return s }
func (s *Selector) IDMatches(v string) *Selector      { s.idMatches = v; return s }
func (s *Selector) Class(v string) *Selector          { s.class = v; return s } // 子串匹配(类名多为全限定)
func (s *Selector) ClassEndsWith(v string) *Selector  { s.classEndsWith = v; return s }
func (s *Selector) ClassMatches(v string) *Selector   { s.classMatches = v; return s }
func (s *Selector) Pkg(v string) *Selector            { s.pkg = v; return s }

// 状态选择器(对标 AutoGo:.Clickable(true).Scrollable(true)…)
func (s *Selector) Clickable(v bool) *Selector     { s.clickable = pbool(v); return s }
func (s *Selector) LongClickable(v bool) *Selector { s.longClickable = pbool(v); return s }
func (s *Selector) Checkable(v bool) *Selector     { s.checkable = pbool(v); return s }
func (s *Selector) Checked(v bool) *Selector       { s.checked = pbool(v); return s }
func (s *Selector) Scrollable(v bool) *Selector    { s.scrollable = pbool(v); return s }
func (s *Selector) Editable(v bool) *Selector      { s.editable = pbool(v); return s }
func (s *Selector) Enabled(v bool) *Selector       { s.enabled = pbool(v); return s }
func (s *Selector) Selected(v bool) *Selector      { s.selected = pbool(v); return s }
func (s *Selector) Focusable(v bool) *Selector     { s.focusable = pbool(v); return s }
func (s *Selector) Focused(v bool) *Selector       { s.focused = pbool(v); return s }
func (s *Selector) Password(v bool) *Selector      { s.password = pbool(v); return s }

// 层级/几何选择器
func (s *Selector) Index(v int) *Selector { i := v; s.index = &i; return s }

// Bounds 控件边界完全等于 [x1,y1,x2,y2]。
func (s *Selector) Bounds(x1, y1, x2, y2 int) *Selector {
	s.boundsExact = &[4]int{x1, y1, x2, y2}
	return s
}

// BoundsInside 控件完全落在区域 [x1,y1,x2,y2] 之内。
func (s *Selector) BoundsInside(x1, y1, x2, y2 int) *Selector {
	s.boundsInside = &[4]int{x1, y1, x2, y2}
	return s
}

// BoundsContains 控件完全包含区域 [x1,y1,x2,y2]。
func (s *Selector) BoundsContains(x1, y1, x2, y2 int) *Selector {
	s.boundsContains = &[4]int{x1, y1, x2, y2}
	return s
}

func reMatch(pat, s string) bool { ok, _ := regexp.MatchString(pat, s); return ok }

func (s *Selector) match(n Node) bool {
	// 文本
	if s.text != "" && n.Text != s.text {
		return false
	}
	if s.textContains != "" && !strings.Contains(n.Text, s.textContains) {
		return false
	}
	if s.textStartsWith != "" && !strings.HasPrefix(n.Text, s.textStartsWith) {
		return false
	}
	if s.textEndsWith != "" && !strings.HasSuffix(n.Text, s.textEndsWith) {
		return false
	}
	if s.textMatches != "" && !reMatch(s.textMatches, n.Text) {
		return false
	}
	// 描述
	if s.desc != "" && n.Desc != s.desc {
		return false
	}
	if s.descContains != "" && !strings.Contains(n.Desc, s.descContains) {
		return false
	}
	if s.descEndsWith != "" && !strings.HasSuffix(n.Desc, s.descEndsWith) {
		return false
	}
	if s.descMatches != "" && !reMatch(s.descMatches, n.Desc) {
		return false
	}
	// id(id 常带 pkg 前缀,故 exact 也允许 ".../<val>" 后缀匹配)
	if s.id != "" && n.ID != s.id && !strings.HasSuffix(n.ID, "/"+s.id) {
		return false
	}
	if s.idContains != "" && !strings.Contains(n.ID, s.idContains) {
		return false
	}
	if s.idEndsWith != "" && !strings.HasSuffix(n.ID, s.idEndsWith) {
		return false
	}
	if s.idMatches != "" && !reMatch(s.idMatches, n.ID) {
		return false
	}
	// 类名 / 包名
	if s.class != "" && !strings.Contains(n.Class, s.class) {
		return false
	}
	if s.classEndsWith != "" && !strings.HasSuffix(n.Class, s.classEndsWith) {
		return false
	}
	if s.classMatches != "" && !reMatch(s.classMatches, n.Class) {
		return false
	}
	if s.pkg != "" && n.Pkg != s.pkg {
		return false
	}
	// 状态位
	if !stateOK(s.clickable, n.Clickable) || !stateOK(s.longClickable, n.LongClickable) ||
		!stateOK(s.checkable, n.Checkable) || !stateOK(s.checked, n.Checked) ||
		!stateOK(s.scrollable, n.Scrollable) || !stateOK(s.editable, n.Editable) ||
		!stateOK(s.enabled, n.Enabled) || !stateOK(s.selected, n.Selected) ||
		!stateOK(s.focusable, n.Focusable) || !stateOK(s.focused, n.Focused) ||
		!stateOK(s.password, n.Password) {
		return false
	}
	// 层级/几何
	if s.index != nil && n.Index != *s.index {
		return false
	}
	if s.boundsExact != nil {
		b := *s.boundsExact
		if n.X1 != b[0] || n.Y1 != b[1] || n.X2 != b[2] || n.Y2 != b[3] {
			return false
		}
	}
	if s.boundsInside != nil {
		b := *s.boundsInside
		if !(n.X1 >= b[0] && n.Y1 >= b[1] && n.X2 <= b[2] && n.Y2 <= b[3]) {
			return false
		}
	}
	if s.boundsContains != nil {
		b := *s.boundsContains
		if !(n.X1 <= b[0] && n.Y1 <= b[1] && n.X2 >= b[2] && n.Y2 >= b[3]) {
			return false
		}
	}
	return true
}

// stateOK:want 为 nil 不约束;否则要求 have==*want。
func stateOK(want *bool, have bool) bool { return want == nil || *want == have }

// WaitFor 轮询控件树直到 sel 命中或超时(对标 AutoGo uiacc.WaitFor)。间隔 300ms。
// 命中返回节点 + true;超时返回 零值 + false。自动化"等界面就绪"的地基,替代盲 sleep。
func WaitFor(sel *Selector, timeout time.Duration) (Node, bool) {
	deadline := time.Now().Add(timeout)
	for {
		if nodes, err := Dump(); err == nil {
			if n, ok := sel.FindOne(nodes); ok {
				return n, true
			}
		}
		if !time.Now().Before(deadline) {
			return Node{}, false
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// FindOne 返回第一个匹配的控件。
func (s *Selector) FindOne(nodes []Node) (Node, bool) {
	for _, n := range nodes {
		if s.match(n) {
			return n, true
		}
	}
	return Node{}, false
}

// FindAll 返回所有匹配的控件。
func (s *Selector) FindAll(nodes []Node) []Node {
	var out []Node
	for _, n := range nodes {
		if s.match(n) {
			out = append(out, n)
		}
	}
	return out
}
