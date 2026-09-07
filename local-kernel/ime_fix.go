package main

import (
	"log"
	"strings"
	"time"

	"autogov1/agent/core"
	"autogov1/agent/motion"
	"autogov1/agent/shell"
)

// 覆盖注册 ime_on —— 修一个"部分 ROM 上 IME 会话永远开不起来"的真 bug。
//
// 【症状】任务全程输入都走粘贴,而粘贴在很多搜索框里不触发联想/搜索按钮,
// 评论框(底部弹层)还会被"中途切输入法"这个动作收起来。日志里只有一句
// 轻描淡写的"IME 会话未开(可能没装 ADBKeyBoard)",而 ADBKeyBoard 明明装着、也启用着。
//
// 【根因】agent 的 motion.IMEBegin 切完之后,用
// `settings get secure default_input_method` 确认切没切成。
// 而这个值在有些 ROM 上【不跟着更新】—— 雷电 Android 9 实测:
//
//	$ ime set com.android.adbkeyboard/.AdbIME
//	Input method com.android.adbkeyboard/.AdbIME  selected     ← 切成功
//	$ dumpsys input_method | grep mCurMethodId
//	mCurMethodId=com.android.adbkeyboard/.AdbIME                ← 系统认它了
//	$ settings get secure default_input_method
//	com.android.inputmethod.pinyin/.InputService                ← 这个值 4.8 秒都没变
//
// 于是 IMEBegin 判成"切换后未就绪"并报错,会话不开。
//
// 【为什么在这儿覆盖,而不去改 agent/】不动云控内核是这个模块的前提。
// core.Register 是后注册覆盖(它只打一行"命令重复注册"的日志),而 package main 的
// init() 在 agent/commands 的 init() 之后跑 —— 所以本地版可以只在自己这边修。
// ⚠️ 云控版仍带着这个 bug,值得单独提一次(改动很小:验证多问一次 dumpsys)。
func init() {
	core.Register("ime_on", func(ctx *core.Ctx, c core.Cmd) { go imeOnFixed(ctx, c) })
}

func imeOnFixed(ctx *core.Ctx, c core.Cmd) {
	// 【仍然先调 agent 那份】它做了三件我们不该重写的事:记住原输入法(写标记文件)、
	// ime enable、ime set。标记文件是 ime_off / 崩溃兜底切回去的唯一依据,
	// 自己另写一套就会出现"切过去了但切不回来"——那比不开会话严重得多。
	err := motion.IMEBegin()
	if err == nil {
		reply(ctx, c.ID, true, "IME 会话已开启(ADBKeyBoard)")
		return
	}
	// IMEBegin 已经切过了,只是它的验证方式在这台 ROM 上失效。换 dumpsys 再问一次。
	if imeActiveByDumpsys(2 * time.Second) {
		log.Printf("[ime] secure setting 没更新,但 dumpsys 确认已切到 ADBKeyBoard(该 ROM 的已知差异)")
		reply(ctx, c.ID, true, "IME 会话已开启(ADBKeyBoard,dumpsys 确认)")
		return
	}
	reply(ctx, c.ID, false, "开 IME 会话失败: "+err.Error())
}

// imeActiveByDumpsys 问系统"现在的输入法是谁"。
//
// dumpsys input_method 的 mCurMethodId 是 InputMethodManagerService 自己的状态,
// 比 secure setting 更接近事实(setting 是持久化的那一份,某些 ROM 会滞后或不写)。
func imeActiveByDumpsys(within time.Duration) bool {
	deadline := time.Now().Add(within)
	for {
		out, err := shell.Out("dumpsys input_method")
		if err == nil {
			for _, line := range strings.Split(out, "\n") {
				if strings.Contains(line, "mCurMethodId") &&
					strings.Contains(line, "com.android.adbkeyboard") {
					return true
				}
			}
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// reply 发一条 op_result(commands 包里的 opResult 是私有的,这里照它的格式写一份)。
func reply(ctx *core.Ctx, id string, ok bool, msg string) {
	m := map[string]any{"type": "op_result", "deviceId": ctx.ID, "ok": ok, "msg": msg}
	if id != "" {
		m["id"] = id
	}
	_ = ctx.Conn.WriteJSON(m)
}
