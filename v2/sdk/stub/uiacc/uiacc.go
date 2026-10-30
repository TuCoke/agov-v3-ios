// Package uiacc UI 控件树读取 + 链式选择器(仿 AutoGo uiacc)。
// 底层用 `uiautomator dump` 读当前界面控件树 XML —— shell/root 即可,**无需开启无障碍服务**。
// 特点:按 文字/描述/id/类名 找控件,分辨率/位置无关,比找图/坐标稳。
// 代价:一次约 1~2s、是快照(非事件级)、个别加密窗口(FLAG_SECURE)读不到。
package uiacc

import (
	"time"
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
func (n Node) CenterX() int { var r0 int; return r0 }
func (n Node) CenterY() int { var r0 int; return r0 }

// Width/Height 控件像素宽高。
func (n Node) Width() int  { var r0 int; return r0 }
func (n Node) Height() int { var r0 int; return r0 }

// IsRoot 是否根节点。
func (n Node) IsRoot() bool { var r0 bool; return r0 }

// ---- 树导航(对标 AutoGo UiObject.GetParent/GetChild/GetChildren)----
// 节点扁平但带 parent/index/self,可 O(n) 还原父子关系。

// ParentOf 返回 n 的父节点;无父(根)返回 false。
func ParentOf(nodes []Node, n Node) (Node, bool) { var r0 Node; var r1 bool; return r0, r1 }

// ChildrenOf 返回 n 的直接子节点(按 Index 天然有序,因扁平表是前序)。
func ChildrenOf(nodes []Node, n Node) []Node { var r0 []Node; return r0 }

// ChildAt 返回 n 的第 i 个直接子节点。
func ChildAt(nodes []Node, n Node, i int) (Node, bool) { var r0 Node; var r1 bool; return r0, r1 }

// fillSelf 回填每个节点的扁平索引(= 数组下标,与 dump 中的 parent 引用一致)。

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
func Dump() ([]Node, error) { var r0 []Node; var r1 error; return r0, r1 }

// 界面未 idle 时首次可能失败,重试一次

// dumpViaUtils 经 utils.dex(UiAutomation)拿控件树。回执 "ok <base64(JSON 节点数组)>"。

// 回执 = "ok <原始 JSON>"(桥已改长度前缀分帧,树直传、不再 base64)。取首个空格后即 JSON。

// parseBounds 解析 "[x1,y1][x2,y2]"。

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

func New() *Selector { var r0 *Selector; return r0 }

// 文本/描述/id/类(空串不约束)
func (s *Selector) Text(v string) *Selector           { var r0 *Selector; return r0 }
func (s *Selector) TextContains(v string) *Selector   { var r0 *Selector; return r0 }
func (s *Selector) TextStartsWith(v string) *Selector { var r0 *Selector; return r0 }
func (s *Selector) TextEndsWith(v string) *Selector   { var r0 *Selector; return r0 }
func (s *Selector) TextMatches(v string) *Selector    { var r0 *Selector; return r0 }
func (s *Selector) Desc(v string) *Selector           { var r0 *Selector; return r0 }
func (s *Selector) DescContains(v string) *Selector   { var r0 *Selector; return r0 }
func (s *Selector) DescEndsWith(v string) *Selector   { var r0 *Selector; return r0 }
func (s *Selector) DescMatches(v string) *Selector    { var r0 *Selector; return r0 }
func (s *Selector) ID(v string) *Selector             { var r0 *Selector; return r0 }
func (s *Selector) IDContains(v string) *Selector     { var r0 *Selector; return r0 }
func (s *Selector) IDEndsWith(v string) *Selector     { var r0 *Selector; return r0 }
func (s *Selector) IDMatches(v string) *Selector      { var r0 *Selector; return r0 }
func (s *Selector) Class(v string) *Selector          { var r0 *Selector; return r0 } // 子串匹配(类名多为全限定)
func (s *Selector) ClassEndsWith(v string) *Selector  { var r0 *Selector; return r0 }
func (s *Selector) ClassMatches(v string) *Selector   { var r0 *Selector; return r0 }
func (s *Selector) Pkg(v string) *Selector            { var r0 *Selector; return r0 }

// 状态选择器(对标 AutoGo:.Clickable(true).Scrollable(true)…)
func (s *Selector) Clickable(v bool) *Selector     { var r0 *Selector; return r0 }
func (s *Selector) LongClickable(v bool) *Selector { var r0 *Selector; return r0 }
func (s *Selector) Checkable(v bool) *Selector     { var r0 *Selector; return r0 }
func (s *Selector) Checked(v bool) *Selector       { var r0 *Selector; return r0 }
func (s *Selector) Scrollable(v bool) *Selector    { var r0 *Selector; return r0 }
func (s *Selector) Editable(v bool) *Selector      { var r0 *Selector; return r0 }
func (s *Selector) Enabled(v bool) *Selector       { var r0 *Selector; return r0 }
func (s *Selector) Selected(v bool) *Selector      { var r0 *Selector; return r0 }
func (s *Selector) Focusable(v bool) *Selector     { var r0 *Selector; return r0 }
func (s *Selector) Focused(v bool) *Selector       { var r0 *Selector; return r0 }
func (s *Selector) Password(v bool) *Selector      { var r0 *Selector; return r0 }

// 层级/几何选择器
func (s *Selector) Index(v int) *Selector { var r0 *Selector; return r0 }

// Bounds 控件边界完全等于 [x1,y1,x2,y2]。
func (s *Selector) Bounds(x1, y1, x2, y2 int) *Selector { var r0 *Selector; return r0 }

// BoundsInside 控件完全落在区域 [x1,y1,x2,y2] 之内。
func (s *Selector) BoundsInside(x1, y1, x2, y2 int) *Selector { var r0 *Selector; return r0 }

// BoundsContains 控件完全包含区域 [x1,y1,x2,y2]。
func (s *Selector) BoundsContains(x1, y1, x2, y2 int) *Selector { var r0 *Selector; return r0 }

// 文本

// 描述

// id(id 常带 pkg 前缀,故 exact 也允许 ".../<val>" 后缀匹配)

// 类名 / 包名

// 状态位

// 层级/几何

// stateOK:want 为 nil 不约束;否则要求 have==*want。

// WaitFor 轮询控件树直到 sel 命中或超时(对标 AutoGo uiacc.WaitFor)。间隔 300ms。
// 命中返回节点 + true;超时返回 零值 + false。自动化"等界面就绪"的地基,替代盲 sleep。
func WaitFor(sel *Selector, timeout time.Duration) (Node, bool) {
	var r0 Node
	var r1 bool
	return r0, r1
}

// FindOne 返回第一个匹配的控件。
func (s *Selector) FindOne(nodes []Node) (Node, bool) { var r0 Node; var r1 bool; return r0, r1 }

// FindAll 返回所有匹配的控件。
func (s *Selector) FindAll(nodes []Node) []Node { var r0 []Node; return r0 }
