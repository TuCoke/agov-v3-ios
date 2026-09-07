// Package tk 是测试用的小日志助手,统一输出格式,方便一眼看出每个 API 能用不能用。
//
// 约定:
//   [V] 读类 API —— 打印返回值(值合理=可用)。
//   [A] 动作类 API —— 打印返回的 bool(true=命令被接受;真实效果需看画面)。
//   [-] 备注/说明。
package tk

import "gomaton.dev/sdk/utils"

// Sec 打印一节标题。
func Sec(title string) { utils.Log("==== %s ====", title) }

// V 打印读类 API 的返回值。
func V(api string, val any) { utils.Log("  [V] %-26s = %v", api, val) }

// A 打印动作类 API 的返回结果。
func A(api string, ok bool) { utils.Log("  [A] %-26s => %v", api, ok) }

// N 打印一条备注。
func N(format string, a ...any) { utils.Log("  [-] "+format, a...) }
