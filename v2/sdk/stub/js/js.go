// Package js 设备端 JS 引擎（Rhino，跑在 utils.dex 桥进程里）。
//
// 对标 AutoGo 2.x 的技术栈：SDK 逻辑可以用 JS 热更（他们的 uiacc.js / autoRefresh.js 就是这么跑的）。
// 这里只暴露最小入口：Eval 执行一段 JS 并返回字符串结果。
package js

// Eval 在设备端 Rhino 引擎里执行 JS，返回 Context.toString 的结果。
// ok=false 表示桥不可用或引擎初始化失败（此时 error 文本里带原因）。
func Eval(src string) (string, bool) { var r0 string; var r1 bool; return r0, r1 }

// EvalInt 执行 JS 并把结果当整数返回（0 表示失败）。
func EvalInt(src string) (int, bool) { var r0 int; var r1 bool; return r0, r1 }
