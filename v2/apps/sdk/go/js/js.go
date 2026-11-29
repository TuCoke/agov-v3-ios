// Package js 设备端 JS 引擎（Rhino，跑在 utils.dex 桥进程里）。
//
// 对标 AutoGo 2.x 的技术栈：SDK 逻辑可以用 JS 热更（他们的 uiacc.js / autoRefresh.js 就是这么跑的）。
// 这里只暴露最小入口：Eval 执行一段 JS 并返回字符串结果。
package js

import (
	"encoding/base64"
	"strings"

	"gomaton.dev/sdk/internal/bridge"
)

// Eval 在设备端 Rhino 引擎里执行 JS，返回 Context.toString 的结果。
// ok=false 表示桥不可用或引擎初始化失败（此时 error 文本里带原因）。
func Eval(src string) (string, bool) {
	reply, ok := bridge.Exec("js.eval " + base64.StdEncoding.EncodeToString([]byte(src)))
	if !ok {
		return "", false
	}
	if !strings.HasPrefix(reply, "ok ") {
		return "", false
	}
	return strings.TrimPrefix(reply, "ok "), true
}

// EvalInt 执行 JS 并把结果当整数返回（0 表示失败）。
func EvalInt(src string) (int, bool) {
	s, ok := Eval(src)
	if !ok {
		return 0, false
	}
	n := 0
	for _, r := range strings.TrimSpace(s) {
		if r < '0' || r > '9' {
			if r == '-' && n == 0 {
				continue
			}
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}
