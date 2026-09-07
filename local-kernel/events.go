package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"
)

// 事件流 —— 把 brain 的日志合成成 APK 要的东西,并推给所有 SSE 订阅者。
//
// APK 那边需要的是三种事件:
//
//	step   一步:{no, think, action, level}   → 悬浮窗那一行 + App 内的执行卡
//	acting 即将注入:{tool}                   → APK 收到就把悬浮窗置 400ms 不吃点击
//	state  状态变了:{state, note}             → 执行中/已暂停/已完成/失败
//
// 【为什么要"合成"】brain 吐的是给人看的日志(kind + 一句话),不是结构化步骤。
// 改 brain 让它多吐一份结构化的当然更"干净",但那要动一个正在服务云控版的包 ——
// 收益不值这个风险。合成逻辑集中在这一处,契约写在下面。
//
// ⚠️ 契约(brain/orchestrator.go 的 b.Log 调用点):
//
//	("step",     "第 N 步")
//	("decide",   "<tool> <json-args> — <reason>")
//	("act",      "<tool> → <结果>")
//	("ok"/"err"/"warn"/"info", 一句话)
//	("done",     "任务判定完成: <原因>")
//	("takeover", "需要人工接管: <原因>")
//	("pause"/"resume", 一句话)
//
// brain 改了这些字符串,这里要跟着改。失配的表现是"悬浮窗不动了"(不会崩)。
type eventHub struct {
	mu   sync.Mutex
	subs map[chan []byte]bool

	// ring 最近的事件。【必须有】APK 可能在任务跑起来之后才连上 /events
	// (用户点了开始就切走、悬浮窗服务后起、SSE 断线重连),没有回看的话
	// 那几步就永远丢了,界面上会缺一段。
	ring [][]byte

	// cur 正在攒的那一步。brain 是先说"第 N 步"再说"决定做什么",
	// 两条日志才凑出一步,所以要暂存。
	curNo    int
	curThink string
}

const ringMax = 40

func newEventHub() *eventHub {
	return &eventHub{subs: map[chan []byte]bool{}}
}

func (e *eventHub) subscribe() chan []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	// 带缓冲:慢订阅者不该把 brain 的执行线程堵住(见 emit 里的 default 分支)。
	ch := make(chan []byte, 64)
	e.subs[ch] = true
	return ch
}

func (e *eventHub) unsubscribe(ch chan []byte) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.subs[ch] {
		delete(e.subs, ch)
		close(ch)
	}
}

// backlog 最近的事件(新订阅者一上来先补这些)。
func (e *eventHub) backlog() [][]byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([][]byte, len(e.ring))
	copy(out, e.ring)
	return out
}

func (e *eventHub) emit(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	e.mu.Lock()
	e.ring = append(e.ring, b)
	if len(e.ring) > ringMax {
		e.ring = e.ring[len(e.ring)-ringMax:]
	}
	for ch := range e.subs {
		select {
		case ch <- b:
		default:
			// 【丢事件,不阻塞】这里是 brain 的执行线程。为一个卡住的订阅者
			// 阻塞在这儿 = 整个任务停在半路,而用户完全看不出为什么。
		}
	}
	e.mu.Unlock()
}

// reset 新任务开始:清掉上一轮的残留(否则 APK 会先看到上个任务的尾巴)。
func (e *eventHub) reset() {
	e.mu.Lock()
	e.ring = nil
	e.curNo, e.curThink = 0, ""
	e.mu.Unlock()
}

func (e *eventHub) state(s, note string) {
	e.emit(map[string]any{"type": "state", "state": s, "note": note})
}

// onBrainLog brain 的每条日志都经过这里 —— 合成 step / acting / state。
func (e *eventHub) onBrainLog(kind, msg string) {
	switch kind {
	case "step":
		// "第 N 步"
		if n := pickInt(msg); n > 0 {
			e.mu.Lock()
			e.curNo, e.curThink = n, ""
			e.mu.Unlock()
		}

	case "decide":
		d := parseDecide(msg)
		e.mu.Lock()
		no := e.curNo
		if no == 0 { // brain 没说"第几步"就直接决定(理论不会),自己往前走一格
			e.curNo++
			no = e.curNo
		}
		e.curThink = d.Reason
		e.mu.Unlock()

		// 先发 acting:APK 要在【注入之前】把悬浮窗置成不吃点击,晚一步就没意义了。
		if injectTools[d.Tool] {
			e.emit(map[string]any{"type": "acting", "tool": d.Tool})
		}
		e.emit(map[string]any{
			"type": "step", "no": no,
			"think": d.Reason, "action": phrase(d), "level": "info",
		})

	case "done":
		e.state("done", after(msg, ": "))
	case "takeover":
		// 需要人工接管:对用户来说这不是"失败",是"该你上手了"—— 措辞要分开。
		e.state("takeover", after(msg, ": "))
	case "pause":
		e.state("paused", "")
	case "resume":
		e.state("running", "")
	case "err":
		e.emit(map[string]any{"type": "step", "no": e.stepNo(), "think": "", "action": msg, "level": "err"})
	case "warn":
		e.emit(map[string]any{"type": "step", "no": e.stepNo(), "think": "", "action": msg, "level": "warn"})
	case "ok":
		// brain 的 "ok" 目前只用于 Note(模型记的笔记),对用户有意义,留着。
		e.emit(map[string]any{"type": "step", "no": e.stepNo(), "think": "", "action": msg, "level": "ok"})
	}
	// "act"(执行结果)和 "info" 故意不发:
	// act 是 "tool → 一大段返回值"(截图的 base64、控件树的 JSON 都可能在里面),
	// 发给界面既没用又费流量;真要看它去诊断包里翻。
}

func (e *eventHub) stepNo() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.curNo
}

// pickInt 取字符串里第一串数字("第 7 步" → 7)。
func pickInt(s string) int {
	start := -1
	for i, r := range s {
		if r >= '0' && r <= '9' {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			n, _ := strconv.Atoi(s[start:i])
			return n
		}
	}
	if start >= 0 {
		n, _ := strconv.Atoi(s[start:])
		return n
	}
	return 0
}

func after(s, sep string) string {
	if i := strings.Index(s, sep); i >= 0 {
		return strings.TrimSpace(s[i+len(sep):])
	}
	return s
}
