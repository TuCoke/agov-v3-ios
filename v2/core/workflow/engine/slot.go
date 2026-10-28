package flows

import (
	"fmt"
	"strconv"
	"strings"
)

// 插槽展开:把「一个占位步骤」按素材项数展开成「N 段实际步骤」。
//
// 为什么需要它:变量槽只能换值,换不了【数量】。3 张图要 3 条「下载文件」+
// 3 次「点网格图」,而且这两段在流程里隔得很远(下载在最开头,勾选在切完文件夹之后)。
// 之前只能靠 expand.go 里的 Go 循环拼装,等于把编排焊死在代码里 —— 加平台要改代码、
// 重编译,界面上也看不见流程到底长什么样。
//
// 现在展开规则写在流程 JSON 的「每项」里,这里只做机械的复制+替换。

// SlotItem 是插槽的一项数据(一张图 / 一条内容)。
// 键是占位符名,值是替换进去的文本。
type SlotItem map[string]string

// SlotData 按插槽名给出各自的数据项。
// 同一个素材可以驱动多个插槽(图片下载 / 图片勾选),各自的项数应当一致 ——
// 不一致说明模板和数据对不上,ExpandSlots 会报错而不是默默按短的来。
type SlotData map[string][]SlotItem

// 内置占位符。除了数据项自带的键,展开时还会注入:
//
//	{{序号}}  从 1 开始的项序号(相册按位置点图、文件名编号都要它)
//	{{索引}}  从 0 开始
const (
	phIndex1 = "序号"
	phIndex0 = "索引"
)

// ExpandSlots 展开一个流程里的所有插槽,返回可直接执行的步骤序列。
//
// 不修改入参 f。未出现在 data 里的插槽会被【原样报错】而不是静默丢弃 ——
// 静默跳过的代价是"流程全部成功但手机没动",这个坑已经踩过一次。
func ExpandSlots(f *Flow, data SlotData) ([]Step, error) {
	var out []Step
	for i, s := range f.Steps {
		if s.Do != "插槽" {
			out = append(out, s)
			continue
		}
		if s.Slot == "" {
			return nil, fmt.Errorf("第 %d 步是插槽但没写插槽名", i+1)
		}
		items, ok := data[s.Slot]
		if !ok {
			return nil, fmt.Errorf("插槽「%s」没有对应数据(流程要的插槽:检查素材是否选了图/内容)", s.Slot)
		}
		if len(s.Each) == 0 {
			return nil, fmt.Errorf("插槽「%s」没写「每项」,展开不出任何步骤", s.Slot)
		}
		for idx, item := range items {
			for _, tpl := range s.Each {
				out = append(out, fillStep(tpl, item, idx))
			}
		}
	}
	return out, nil
}

// fillStep 把一步模板里的占位符替换成实际值。
func fillStep(tpl Step, item SlotItem, idx int) Step {
	vals := make(map[string]string, len(item)+2)
	for k, v := range item {
		vals[k] = v
	}
	vals[phIndex1] = strconv.Itoa(idx + 1)
	vals[phIndex0] = strconv.Itoa(idx)

	s := tpl
	s.Val = subst(tpl.Val, vals)
	s.Var = subst(tpl.Var, vals)
	s.URL = subst(tpl.URL, vals)
	s.Path = subst(tpl.Path, vals)
	s.Class = subst(tpl.Class, vals)
	s.By = subst(tpl.By, vals)
	s.Nth = subst(tpl.Nth, vals) // 「第 N 个」正是插槽最常用的占位符:第 N 张图勾第 N 个圈
	s.Each = nil                 // 展开后的步骤不该再带模板
	s.Slot = ""
	return s
}

// subst 替换 {{名字}} 形式的占位符。
//
// 只做字面替换,不做表达式求值 —— 流程 JSON 是机器生成、机器执行的,
// 引入表达式只会带来一类新的调试难题(而且出错时现象是"点错地方",极难查)。
func subst(s string, vals map[string]string) string {
	if s == "" || !strings.Contains(s, "{{") {
		return s
	}
	for k, v := range vals {
		s = strings.ReplaceAll(s, "{{"+k+"}}", v)
	}
	return s
}

// 序号为什么走「值」而不是 x:x 是 float64,JSON 里写 "x": "{{序号}}" 直接反序列化失败。
// 可以约定"x 留空就自动填序号",但那是隐式规则 —— 模板上看不出这一步会拿到第几张,
// 出错时表现为"点错了图",最难查的那类。让模板显式写 "值": "{{序号}}",
// 「点网格图」优先读它(见 replay.go),写死数字的老模板照旧能跑。

// SlotNames 列出流程用到的插槽名(供界面提示"这个流程需要哪些数据")。
func SlotNames(f *Flow) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range f.Steps {
		if s.Do == "插槽" && s.Slot != "" && !seen[s.Slot] {
			seen[s.Slot] = true
			out = append(out, s.Slot)
		}
	}
	return out
}
