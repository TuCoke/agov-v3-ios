//go:build android

// 节点句柄 API（对标 AutoGo 2.x 的 uiacc：find 一次拿句柄，之后按句柄 performAction，
// 不再每次全量 dump）。句柄只在当前窗口代次内有效：窗口变化时 Java 侧会整体失效。
package uiacc

import (
	"encoding/base64"
	"strconv"
	"strings"

	"gomaton.dev/sdk/internal/bridge"
)

// Handle 一次查找得到的节点句柄（0 = 无效）。
type Handle uint64

func b64enc(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

func replyOK(s string) bool { return strings.HasPrefix(s, "ok") }

// Find 找到首个匹配控件，返回句柄与矩形；句柄可用于 Click/LongClick/SetText。
// by 取值：text/textContains/textStartsWith/textMatches/desc/descContains/id/idContains/class。
func Find(by, val string) (Handle, Rect, bool) {
	reply, generation, ok := bridge.ExecAt("ui.find "+by+" "+b64enc(val), 0)
	if !ok || !replyOK(reply) {
		return 0, Rect{}, false
	}
	f := strings.Fields(reply)
	if len(f) < 8 {
		return 0, Rect{}, false
	}
	h, err := strconv.ParseUint(f[1], 10, 32)
	if err != nil || h == 0 {
		return 0, Rect{}, false
	}
	atoi := func(s string) int { v, _ := strconv.Atoi(s); return v }
	// ok <handle> <cx> <cy> <l> <t> <r> <b>
	l, tp, r2, b := atoi(f[4]), atoi(f[5]), atoi(f[6]), atoi(f[7])
	return Handle(uint64(generation)<<32 | h), Rect{Left: l, Top: tp, Right: r2, Bottom: b,
		CenterX: atoi(f[2]), CenterY: atoi(f[3]), Width: r2 - l, Height: b - tp}, true
}

// Click 点击该句柄对应控件（不可点击时向上找可点祖先）。
func (h Handle) Click() bool {
	if h>>32 == 0 {
		return false
	}
	r, _, ok := bridge.ExecAt("ui.clickh "+strconv.FormatUint(uint64(uint32(h)), 10), uint32(h>>32))
	return ok && replyOK(r)
}

// LongClick 长按。
func (h Handle) LongClick() bool {
	if h>>32 == 0 {
		return false
	}
	r, _, ok := bridge.ExecAt("ui.longclickh "+strconv.FormatUint(uint64(uint32(h)), 10), uint32(h>>32))
	return ok && replyOK(r)
}

// SetText 给该句柄写文本（输入框）。
func (h Handle) SetText(s string) bool {
	if h>>32 == 0 {
		return false
	}
	r, _, ok := bridge.ExecAt("ui.settexth "+strconv.FormatUint(uint64(uint32(h)), 10)+" "+b64enc(s), uint32(h>>32))
	return ok && replyOK(r)
}

// Invalidate 主动失效全部句柄（切界面/切应用后调用，避免点到旧节点）。
func Invalidate() {
	_, _ = bridge.Exec("ui.invalidate")
}

// FindRaw 诊断用：返回桥的原始回执（排查桥版本/命令是否生效）。
func FindRaw(by, val string) (string, bool) { return bridge.Exec("ui.find " + by + " " + b64enc(val)) }
