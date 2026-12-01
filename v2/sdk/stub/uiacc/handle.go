// 节点句柄 API（对标 AutoGo 2.x 的 uiacc：find 一次拿句柄，之后按句柄 performAction，
// 不再每次全量 dump）。句柄只在当前窗口代次内有效：窗口变化时 Java 侧会整体失效。
package uiacc

// Handle 一次查找得到的节点句柄（0 = 无效）。
type Handle uint64

// Find 找到首个匹配控件，返回句柄与矩形；句柄可用于 Click/LongClick/SetText。
// by 取值：text/textContains/textStartsWith/textMatches/desc/descContains/id/idContains/class。
func Find(by, val string) (Handle, Rect, bool) {
	var r0 Handle
	var r1 Rect
	var r2 bool
	return r0, r1, r2
}

// ok <handle> <cx> <cy> <l> <t> <r> <b>

// Click 点击该句柄对应控件（不可点击时向上找可点祖先）。
func (h Handle) Click() bool { var r0 bool; return r0 }

// LongClick 长按。
func (h Handle) LongClick() bool { var r0 bool; return r0 }

// SetText 给该句柄写文本（输入框）。
func (h Handle) SetText(s string) bool { var r0 bool; return r0 }

// Invalidate 主动失效全部句柄（切界面/切应用后调用，避免点到旧节点）。
func Invalidate() {}

// FindRaw 诊断用：返回桥的原始回执（排查桥版本/命令是否生效）。
func FindRaw(by, val string) (string, bool) { var r0 string; var r1 bool; return r0, r1 }
