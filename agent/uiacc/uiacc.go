// Package uiacc UI 控件树读取 + 链式选择器(仿 AutoGo uiacc)。
// 底层用 `uiautomator dump` 读当前界面控件树 XML —— shell/root 即可,**无需开启无障碍服务**。
// 特点:按 文字/描述/id/类名 找控件,分辨率/位置无关,比找图/坐标稳。
// 代价:一次约 1~2s、是快照(非事件级)、个别加密窗口(FLAG_SECURE)读不到。
package uiacc

import (
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"autogov1/agent/motion"
	"autogov1/agent/shell"
)

// Node 一个 UI 控件(树已扁平化)。坐标为像素。
type Node struct {
	Text      string `json:"text"`
	Desc      string `json:"desc"`
	ID        string `json:"id"`
	Class     string `json:"class"`
	Pkg       string `json:"pkg"`
	Clickable bool   `json:"clickable"`
	X1        int    `json:"x1"` // utils.dex(UiAutomation)的 dump 直接反序列化到这里
	Y1        int    `json:"y1"`
	X2        int    `json:"x2"`
	Y2        int    `json:"y2"`
}

// CenterX/CenterY 控件中心像素坐标。
func (n Node) CenterX() int { return (n.X1 + n.X2) / 2 }
func (n Node) CenterY() int { return (n.Y1 + n.Y2) / 2 }

// ---- XML 解析(uiautomator 的嵌套 node)----

type xmlNode struct {
	Text      string    `xml:"text,attr"`
	Desc      string    `xml:"content-desc,attr"`
	ID        string    `xml:"resource-id,attr"`
	Class     string    `xml:"class,attr"`
	Pkg       string    `xml:"package,attr"`
	Clickable string    `xml:"clickable,attr"`
	Bounds    string    `xml:"bounds,attr"`
	Nodes     []xmlNode `xml:"node"`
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
		return nodes, nil
	}
	nodes, err := dumpOnce()
	if err != nil || len(nodes) == 0 {
		nodes, err = dumpOnce() // 界面未 idle 时首次可能失败,重试一次
	}
	return nodes, err
}

// dumpViaUtils 经 utils.dex(UiAutomation)拿控件树。回执 "ok <base64(JSON 节点数组)>"。
func dumpViaUtils() ([]Node, bool) {
	reply, ok := motion.UtilsExec("ui.dump")
	if !ok {
		return nil, false
	}
	sp := strings.IndexByte(reply, ' ')
	if sp < 0 {
		return nil, false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(reply[sp+1:]))
	if err != nil {
		return nil, false
	}
	var nodes []Node
	if json.Unmarshal(raw, &nodes) != nil {
		return nil, false
	}
	return nodes, true
}

func dumpOnce() ([]Node, error) {
	out, err := shell.Out("uiautomator dump /data/local/tmp/uidump.xml >/dev/null 2>&1; cat /data/local/tmp/uidump.xml 2>/dev/null")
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
	var walk func(ns []xmlNode)
	walk = func(ns []xmlNode) {
		for _, x := range ns {
			n := Node{Text: x.Text, Desc: x.Desc, ID: x.ID, Class: x.Class, Pkg: x.Pkg, Clickable: x.Clickable == "true"}
			n.X1, n.Y1, n.X2, n.Y2 = parseBounds(x.Bounds)
			flat = append(flat, n)
			walk(x.Nodes)
		}
	}
	walk(h.Nodes)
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

// Selector 选择条件(空条件不参与匹配)。
type Selector struct {
	text, textContains, textStartsWith, textMatches string
	desc, descContains, id, idContains, class       string
	clickableOnly                                   bool
}

func New() *Selector                                  { return &Selector{} }
func (s *Selector) Text(v string) *Selector           { s.text = v; return s }
func (s *Selector) TextContains(v string) *Selector   { s.textContains = v; return s }
func (s *Selector) TextStartsWith(v string) *Selector { s.textStartsWith = v; return s }
func (s *Selector) TextMatches(v string) *Selector    { s.textMatches = v; return s }
func (s *Selector) Desc(v string) *Selector           { s.desc = v; return s }
func (s *Selector) DescContains(v string) *Selector   { s.descContains = v; return s }
func (s *Selector) ID(v string) *Selector             { s.id = v; return s }
func (s *Selector) IDContains(v string) *Selector     { s.idContains = v; return s }
func (s *Selector) Class(v string) *Selector          { s.class = v; return s }
func (s *Selector) Clickable() *Selector              { s.clickableOnly = true; return s }

func (s *Selector) match(n Node) bool {
	if s.text != "" && n.Text != s.text {
		return false
	}
	if s.textContains != "" && !strings.Contains(n.Text, s.textContains) {
		return false
	}
	if s.textStartsWith != "" && !strings.HasPrefix(n.Text, s.textStartsWith) {
		return false
	}
	if s.textMatches != "" {
		if ok, _ := regexp.MatchString(s.textMatches, n.Text); !ok {
			return false
		}
	}
	if s.desc != "" && n.Desc != s.desc {
		return false
	}
	if s.descContains != "" && !strings.Contains(n.Desc, s.descContains) {
		return false
	}
	if s.id != "" && n.ID != s.id && !strings.HasSuffix(n.ID, "/"+s.id) {
		return false
	}
	if s.idContains != "" && !strings.Contains(n.ID, s.idContains) {
		return false
	}
	if s.class != "" && !strings.Contains(n.Class, s.class) {
		return false
	}
	if s.clickableOnly && !n.Clickable {
		return false
	}
	return true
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
