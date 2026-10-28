package app

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"autogov1/v2/adapters/localdevice"
	"autogov1/v2/core/ai"
	"autogov1/v2/core/operation"
)

// 给 APK 的本地 API(只绑回环)。
//
//	GET  /status        内核在不在、设备连上没、有没有任务在跑
//	POST /task          发一个任务(模型配置随任务下发,见下)
//	POST /task/pause    暂停 / 继续
//	POST /task/stop     停止
//	GET  /events        SSE 事件流(步骤 / 状态 / 即将注入)
//
// 【模型配置为什么随任务下发,而不是内核自己存】
// 内核是 shell 身份,读不到 App 的私有目录;而把用户的 API Key 写到 shell 能读的
// 共享位置(/data/local/tmp/autogov2)就等于半公开 —— 同机任何应用都能读走。
// 所以 Key 只在回环 HTTP 里走一次,内核用完就扔,不落盘、不写日志。
func (k *kernel) apiMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/status", k.guard(k.handleStatus))
	mux.HandleFunc("/task", k.guard(k.handleTask))
	mux.HandleFunc("/task/pause", k.guard(k.handlePause))
	mux.HandleFunc("/task/stop", k.guard(k.handleStop))
	mux.HandleFunc("/events", k.guard(k.handleEvents))
	mux.HandleFunc("/shutdown", k.guard(k.handleShutdown))
	return mux
}

// guard 口令校验。
//
// 只绑回环挡住了局域网,但挡不住【同一台手机上的其它 App】—— 它们也能连回环。
// APK 启动内核时传一个随机口令进来,双方都有,别的应用没有。
// 口令为空 = 不校验(开发期方便 curl;装机时 APK 一定会传)。
func (k *kernel) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !localdevice.Authorized(r, k.apiToken) {
			http.Error(w, "单机接入认证失败", 401)
			return
		}
		next(w, r.WithContext(operation.WithPrincipal(r.Context(), localdevice.Principal(k.deviceID))))
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func (k *kernel) handleStatus(w http.ResponseWriter, r *http.Request) {
	running := k.brain.Running()
	writeJSON(w, map[string]any{
		"ok":      true,
		"kernel":  "local",
		"device":  k.deviceID,
		"online":  k.online(),
		"busy":    len(running) > 0,
		"running": running,
	})
}

// taskReq POST /task 的请求体。
type taskReq struct {
	Goal     string `json:"goal"`
	BaseURL  string `json:"base"`
	APIKey   string `json:"key"`
	Model    string `json:"model"`
	MaxSteps int    `json:"maxSteps"`
	Periodic bool   `json:"periodic"`
}

func (k *kernel) handleTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "要 POST", http.StatusMethodNotAllowed)
		return
	}
	var req taskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"ok": false, "err": "请求体不是 JSON: " + err.Error()})
		return
	}
	req.Goal = strings.TrimSpace(req.Goal)
	if req.Goal == "" {
		writeJSON(w, map[string]any{"ok": false, "err": "没说要做什么"})
		return
	}
	// 三项缺一不可。【错误要给人话】—— 这句会原样显示在手机上,
	// "invalid config" 那种对用户毫无用处。
	if req.BaseURL == "" || req.APIKey == "" || req.Model == "" {
		writeJSON(w, map[string]any{"ok": false, "err": "模型还没配好:接口地址、模型名、API Key 三项都要填"})
		return
	}

	// 设备要在线才有"眼睛"(brain 第一步就要截图)。用户点得快的时候 session
	// 可能还在建,等一小会儿比直接报错好 —— 后者会让人以为激活失败了。
	if !k.waitOnline(3 * time.Second) {
		writeJSON(w, map[string]any{"ok": false, "err": "内核还没连上这台设备,稍等一下再试"})
		return
	}

	cfg := brain.Config{
		APIKey:   req.APIKey,
		BaseURL:  req.BaseURL,
		Model:    req.Model,
		MCPURL:   k.mcpURL(),
		MaxSteps: req.MaxSteps,
		Label:    "本机 · " + req.Model,
	}
	opts := brain.RunOptions{Principal: localdevice.Principal(k.deviceID), Periodic: req.Periodic, MaxSteps: req.MaxSteps}

	k.events.reset()
	k.events.state("running", "")
	// 【不要在日志里打 Key】。这行日志会进 logcat,而 logcat 谁都能读。
	log.Printf("[task] 开始: %s(模型 %s,最多 %d 步)", trunc(req.Goal, 40), req.Model, req.MaxSteps)

	err := k.brain.Start(k.deviceID, req.Goal, k.apiToken, cfg, opts,
		k.brainLog,
		func(res brain.RunResult) {
			// 结局分四类,措辞必须分开:完成 / 用户停的 / 该人上手了 / 真失败。
			// 混成一句"结束"的话,用户不知道要不要自己接手 —— 而"需要人工接管"
			// (登录、验证码、支付)恰恰是最常见的那一类。
			switch res.Outcome {
			case brain.OutcomeFinished:
				k.events.state("done", res.Human())
			case brain.OutcomeCanceled:
				k.events.state("stopped", res.Human())
			case brain.OutcomeTakeover:
				k.events.state("takeover", res.Human())
			default:
				k.events.state("failed", res.Human())
			}
			log.Printf("[task] 结束: outcome=%s 步数=%d %s",
				res.Outcome, res.Steps, trunc(res.Human(), 60))
		})
	if err != nil {
		k.events.state("failed", err.Error())
		writeJSON(w, map[string]any{"ok": false, "err": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (k *kernel) handlePause(w http.ResponseWriter, r *http.Request) {
	pause := r.URL.Query().Get("on") != "0"
	ok := k.brain.Pause(k.deviceID, pause)
	writeJSON(w, map[string]any{"ok": ok})
}

func (k *kernel) handleStop(w http.ResponseWriter, r *http.Request) {
	ok := k.brain.Stop(k.deviceID)
	if ok {
		k.events.state("stopped", "用户停止")
	}
	writeJSON(w, map[string]any{"ok": ok})
}

// handleEvents SSE 事件流。
//
// 【为什么是 SSE 而不是 WebSocket】单向推送、纯文本、HttpURLConnection 直接读行就行 ——
// APK 那边不用引任何库(这个 APK 是零第三方依赖的)。断线重连也简单。
func (k *kernel) handleEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "不支持流式", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	// 关掉可能的中间层缓冲(手机上没有反代,但留着无害)。
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	ch := k.events.subscribe()
	defer k.events.unsubscribe(ch)

	// 先把最近的事件补给它:APK 可能在任务跑起来之后才连上(用户点了开始就切走、
	// 悬浮窗服务后起、断线重连),没有回看界面上就缺一段。
	for _, b := range k.events.backlog() {
		fmt.Fprintf(w, "data: %s\n\n", b)
	}
	fl.Flush()

	// 心跳注释行:手机上 Wi-Fi 休眠/系统省电会静默掐掉空闲连接,
	// 而 APK 那边只会傻等 —— 定时发个空注释让双方都知道链路还活着。
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case b, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		case <-tick.C:
			fmt.Fprint(w, ": ping\n\n")
			fl.Flush()
		}
	}
}

// handleShutdown 内核自己退出。
//
// 【为什么要有这个接口】用户按「全部停止」时,APK 必须能真的把内核停掉 ——
// 不然它还在后台占着 UiAutomation 槽位和内存,而用户以为已经停了。
// 而 APK 是普通应用,杀不了 shell 身份的进程(kill 权限不够),只能请它自己走。
//
// 【为什么不做成"停止任务就够了"】停任务只是不再决策,内核进程还在;
// 用户说"不想操作了"通常是想要彻底安静,包括不再有任何东西看着他的屏幕。
func (k *kernel) handleShutdown(w http.ResponseWriter, r *http.Request) {
	log.Printf("[api] 收到停止请求,内核退出")
	k.brain.StopAll()
	k.events.state("stopped", "内核已停止")
	writeJSON(w, map[string]any{"ok": true})
	// 延一下再退:让上面这个响应先写回去,否则 APK 那边看到的是"连接被重置",
	// 会当成失败去重试。
	go func() {
		time.Sleep(300 * time.Millisecond)
		os.Exit(0)
	}()
}

// brainLog brain 的每一条打点:既推给 APK(SSE),也落内核日志。
//
// 【为什么必须两边都写】只接 SSE 的话,任务里出的问题在设备上一点痕迹都没有 ——
// 而 SSE 只有 APK 正连着的时候才有人听。真机上就吃过这个亏:
// IME 会话到底开了没有,日志里查无实据,只能靠猜。诊断包也要靠这份日志。
//
// 截断到 300 字:act 那类打点里可能塞着截图 base64 或整棵控件树,
// 原样写进日志会把它冲爆(而日志是排查唯一的依据)。
func (k *kernel) brainLog(kind, msg string) {
	log.Printf("[brain] %-8s %s", kind, trunc(msg, 300))
	k.events.onBrainLog(kind, msg)
}
