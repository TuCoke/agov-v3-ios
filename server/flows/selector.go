package flows

import "strings"

// Node 是选择器匹配需要的控件字段(ui_dump 的子集)。
type Node struct {
	Text  string  `json:"text"`
	Desc  string  `json:"desc"`
	ID    string  `json:"id"`
	Class string  `json:"class"`
	CX    float64 `json:"cx"`
	CY    float64 `json:"cy"`
}

// MatchNode 判断一个控件是否命中选择器。
//
// by/val 是主条件,class 是【附加】条件(可空)。分成纯函数是为了能离线测 ——
// 这类匹配逻辑写错的代价是真机上点错东西,而真机排查一轮要几分钟。
func MatchNode(n Node, by, val, class string) bool {
	if !matchClass(n.Class, class) {
		return false
	}
	switch by {
	case "text", "":
		return n.Text == val
	case "desc":
		return n.Desc == val
	case "id":
		return n.ID == val
	case "textContains":
		return strings.Contains(n.Text, val)
	case "descContains":
		return strings.Contains(n.Desc, val)
	case "idContains":
		return strings.Contains(n.ID, val)
	case "class":
		// 只按类型找(少见,但下拉容器这种没文字没描述的控件只能这么定位)
		return matchClass(n.Class, val)
	}
	return false
}

// matchClass 用后缀匹配控件类型:流程里写 "TextView" 就能匹配
// "android.widget.TextView",不用背全限定名;写全限定名也照样匹配。
// want 为空 = 不约束。
func matchClass(got, want string) bool {
	if want == "" {
		return true
	}
	if got == want {
		return true
	}
	return strings.HasSuffix(got, "."+want)
}

// SupportedBy 列出支持的选择器种类,用于在流程里写错 by 时给出可读的错误。
func SupportedBy() []string {
	return []string{"text", "desc", "id", "textContains", "descContains", "idContains", "class"}
}

// KnownBy 判断 by 是否受支持(空串按 text 处理)。
func KnownBy(by string) bool {
	if by == "" {
		return true
	}
	for _, s := range SupportedBy() {
		if s == by {
			return true
		}
	}
	return false
}
