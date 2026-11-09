package commands

// watch —— 设备端"盯图循环"：一次请求，手机自己反复截图找图，命中即点。
//
// 【它解决什么】把"循环"从电脑挪进手机。之前 Python 每轮都要发一次 HTTP:
//   新建 TLS(~400ms) + 服务端往返(~100ms) + 设备截图(~400ms) + 匹配(~300ms)
// 四张模板一轮就是 4.8 秒。watch 之后：
//   一轮 = 截图(~400ms) + 四张模板对【同一帧】匹配(~200ms) ≈ 0.5~0.6 秒，
// 而且整段只有一次网络交互。
//
// 【为什么模板走指纹缓存】模板图每次跟着请求传是几十 KB；按 sha1 存一次，
// 之后只传 40 字节指纹（见 tplstore.go）。

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"autogov1/v2/agent/core"
	"autogov1/v2/agent/tplstore"
	"autogov1/v2/device/android/capture"
	"autogov1/v2/device/android/images"
	motion "autogov1/v2/device/android/input"
)

func init() {
	core.Register("watch", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { watch(ctx, c) }) })
}

// watchTpl 一个待找模板。B64 只在第一次上传时带，之后按 Sha1 命中缓存。
type watchTpl struct {
	Sha1 string `json:"sha1"`
	B64  string `json:"b64,omitempty"`
}

// watchSpec 是 watch 命令的入参（放在 proto.Cmd.Text 里，JSON）。
type watchSpec struct {
	Tpl           []watchTpl `json:"tpl"`
	X1            float64    `json:"x1"`
	Y1            float64    `json:"y1"`
	X2            float64    `json:"x2"`
	Y2            float64    `json:"y2"`
	Thresh        float64    `json:"thresh"`
	EveryMs       int        `json:"everyMs"`
	TimeoutMs     int        `json:"timeoutMs"`
	Tap           bool       `json:"tap"`
	CooldownMs    int        `json:"cooldownMs"`
	MaxHits       int        `json:"maxHits"`
	ReportEveryMs int        `json:"reportEveryMs"`
}

const (
	watchMaxTimeout     = 600 // 秒：一台机最长占 10 分钟，防止忘了停
	watchMaxTpl         = 8   // 一次最多 8 张模板：再多一轮就慢了，收益也不大
	watchMinEveryMs     = 50  // 下限：再快就是纯耗电，匹配本身也要几十毫秒
	watchDefaultEveryMs = 200
)

// watchResult 命中/超时的统一返回。
type watchResult struct {
	Hit     bool    `json:"hit"`
	X       float64 `json:"x,omitempty"`
	Y       float64 `json:"y,omitempty"`
	Score   float64 `json:"score,omitempty"`
	Tpl     string  `json:"tpl,omitempty"`
	Ms      int64   `json:"ms"`
	Tries   int     `json:"tries"`
	Hits    int     `json:"hits"`
	Best    float64 `json:"best"`
	Reason  string  `json:"reason,omitempty"`
	CapMs   int64   `json:"capMs,omitempty"`   // 截图累计耗时（定位瓶颈用）
	MatchMs int64   `json:"matchMs,omitempty"` // 匹配累计耗时
}

func watch(ctx *core.Ctx, c core.Cmd) {
	var srcTag string // 截图来源（live/screencap），诊断用
	reply := func(ok bool, msg string, r watchResult) {
		opResult(ctx, c.ID, ok, msg, map[string]any{
			"hit": r.Hit, "x": r.X, "y": r.Y, "score": r.Score, "tpl": r.Tpl,
			"ms": r.Ms, "tries": r.Tries, "hits": r.Hits, "best": r.Best, "reason": r.Reason,
			"capMs": r.CapMs, "matchMs": r.MatchMs, "src": srcTag,
		})
	}

	spec, err := parseWatchSpec(c.Text)
	if err != nil {
		reply(false, "参数错误: "+err.Error(), watchResult{})
		return
	}

	// 同一台设备同时只允许一个盯图循环：两个循环抢截图，除了互相拖慢没有别的作用。
	if !beginWatch() {
		reply(false, "已有盯图任务在跑，请先停止它", watchResult{})
		return
	}
	defer endWatch()

	tpls, err := loadWatchTemplates(spec.Tpl)
	if err != nil {
		reply(false, err.Error(), watchResult{})
		return
	}

	start := time.Now()
	deadline := start.Add(time.Duration(spec.TimeoutMs) * time.Millisecond)
	lastReport := start
	tries, hits := 0, 0
	var capMs, matchMs int64
	best := 0.0
	var bestTpl string

	log.Printf("[watch] 开始 模板=%d 区域=(%.2f,%.2f,%.2f,%.2f) 阈值=%.2f 间隔=%dms 上限=%ds tap=%v",
		len(tpls), spec.X1, spec.Y1, spec.X2, spec.Y2, spec.Thresh, spec.EveryMs, spec.TimeoutMs/1000, spec.Tap)

	for {
		if err := ctxErr(ctx); err != nil {
			reply(true, "已取消", watchResult{Tries: tries, Hits: hits, Best: best, Ms: time.Since(start).Milliseconds(), Reason: "cancelled"})
			log.Printf("[watch] 已取消 tries=%d", tries)
			return
		}
		if time.Now().After(deadline) {
			reply(true, fmt.Sprintf("超时未命中(tries=%d best=%.3f)", tries, best),
				watchResult{Tries: tries, Hits: hits, Best: best, Ms: time.Since(start).Milliseconds(), Reason: "timeout", CapMs: capMs, MatchMs: matchMs})
			log.Printf("[watch] 超时未命中 tries=%d best=%.3f", tries, best)
			return
		}

		roundStart := time.Now()

		// 【关键】整轮只截一次图，所有模板共用这一帧。
		// 以前 find_image 每调一次就截一次，四张模板 = 四次截图，白花 1.2 秒。
		//
		// 识别闸只在这一小段持有：如果整段循环都占着 recogMu，别人 OCR/找图
		// 会被堵 5 分钟（findgate.go 里写的那个"识别排队"就会变成"识别饿死"）。
		var frame *capture.Frame
		var matchErr error
		acquireFind()
		capStart := time.Now()
		frame, matchErr = capture.Grab()
		capMs += time.Since(capStart).Milliseconds()
		if frame != nil {
			srcTag = frame.Src // live=桥内截屏(快) / screencap=起进程(慢)
		}
		var gray []byte
		var gw, gh int
		if matchErr == nil {
			gray, gw, gh = frame.Gray(), frame.W, frame.H
		}
		// 多尺度每 N 轮才做一次：它准但慢（每张模板都要重算缩放），
		// 而盯图 99% 的时间是"没命中"，每轮都做等于把时间全花在等待上。
		// 第 1 轮必做（可能是冷启动/换页面），之后每 5 轮补一次兜底。
		allowMulti := tries == 0 || tries%5 == 0
		matchStart := time.Now()
		var roundBest images.Match
		if matchErr == nil {
			for _, t := range tpls {
				m, e := matchOnceOpt(gray, gw, gh, t.png, [4]float64{spec.X1, spec.Y1, spec.X2, spec.Y2}, spec.Thresh, allowMulti)
				if e != nil {
					continue
				}
				if m.Score > roundBest.Score {
					roundBest = m
					bestTpl = t.sha
				}
			}
		}
		matchMs += time.Since(matchStart).Milliseconds()
		releaseFind()
		tries++

		if matchErr != nil {
			// 截图失败（锁屏/权限/内存紧张）不是致命错误：继续盯，但要退避，
			// 否则会以每 200ms 一次的频率刷日志并把 CPU 烧满。
			log.Printf("[watch] 截图失败: %v", matchErr)
			sleepOrDone(ctx, 1000*time.Millisecond)
			continue
		}
		if roundBest.Score > best {
			best = roundBest.Score
		}

		if roundBest.Found && roundBest.Score >= spec.Thresh {
			hits++
			x, y, score := roundBest.NX, roundBest.NY, roundBest.Score
			if spec.Tap {
				if inputFailure(ctx, c, motion.TapChecked(x, y)) {
					return
				}
			}
			log.Printf("[watch] 命中 tpl=%s 置信=%.3f (%.3f,%.3f) 用时=%s tries=%d → 点击=%v",
				bestTpl, score, x, y, time.Since(start).Round(time.Millisecond), tries, spec.Tap)
			if hits >= spec.MaxHits {
				reply(true, fmt.Sprintf("命中 @(%.3f,%.3f) 置信 %.3f", x, y, score),
					watchResult{Hit: true, X: x, Y: y, Score: score, Tpl: bestTpl,
						Ms: time.Since(start).Milliseconds(), Tries: tries, Hits: hits, Best: best})
				return
			}
			sleepOrDone(ctx, time.Duration(spec.CooldownMs)*time.Millisecond)
		} else {
			// 睡到下一个周期。减去本轮已经花掉的时间，保证节奏稳定而不是
			// "匹配 400ms + 睡 200ms = 实际 600ms 一轮"。
			wait := time.Duration(spec.EveryMs)*time.Millisecond - time.Since(roundStart)
			if wait < 0 {
				wait = 0
			}
			sleepOrDone(ctx, wait)
		}

		if spec.ReportEveryMs > 0 && time.Since(lastReport) >= time.Duration(spec.ReportEveryMs)*time.Millisecond {
			lastReport = time.Now()
			// 心跳不是结果，用 console 通知而不是 op_result：
			// 一个请求只能有一个 op_result，发了心跳就没法再回最终结果。
			// 心跳走控制台广播（和 findtap_result 同一条路），不能占用 op_result：
			// 一个请求只能回一次最终结果，心跳把它用掉了，最后的结果就发不出去。
			if ctx.Conn != nil {
				_ = ctx.Conn.WriteJSON(map[string]any{
					"type": "watch_progress", "deviceId": ctx.ID,
					"tries": tries, "best": best, "elapsedMs": time.Since(start).Milliseconds(),
				})
			}
			log.Printf("[watch] 已盯 %s tries=%d best=%.3f", time.Since(start).Round(time.Second), tries, best)
		}
	}
}

// watchTplData 已加载的模板（解码好的 PNG 字节，匹配时不用再解 base64）。
type watchTplData struct {
	sha string
	png []byte
}

// parseWatchSpec 解析并夹紧参数，非法直接报错（不做"猜一个默认值"这种宽容）。
func parseWatchSpec(text string) (watchSpec, error) {
	var s watchSpec
	if strings.TrimSpace(text) == "" {
		return s, fmt.Errorf("缺少参数(json)")
	}
	if err := json.Unmarshal([]byte(text), &s); err != nil {
		return s, fmt.Errorf("json 解析失败: %w", err)
	}
	if len(s.Tpl) == 0 {
		return s, fmt.Errorf("至少要一张模板")
	}
	if len(s.Tpl) > watchMaxTpl {
		return s, fmt.Errorf("模板最多 %d 张(当前 %d)", watchMaxTpl, len(s.Tpl))
	}
	if s.Thresh <= 0 || s.Thresh > 1 {
		s.Thresh = 0.68
	}
	if s.EveryMs < watchMinEveryMs {
		s.EveryMs = watchDefaultEveryMs
	}
	if s.TimeoutMs <= 0 {
		s.TimeoutMs = 300000
	}
	if s.TimeoutMs > watchMaxTimeout*1000 {
		s.TimeoutMs = watchMaxTimeout * 1000
	}
	if s.MaxHits <= 0 {
		s.MaxHits = 1
	}
	if s.CooldownMs < 0 {
		s.CooldownMs = 0
	}
	return s, nil
}

// loadWatchTemplates 逐张解析：带 b64 的先入库，只给 sha1 的从缓存读。
func loadWatchTemplates(tpls []watchTpl) ([]watchTplData, error) {
	out := make([]watchTplData, 0, len(tpls))
	for i, t := range tpls {
		sha := strings.TrimSpace(t.Sha1)
		if t.B64 != "" {
			got, err := tplstore.Store(t.B64)
			if err != nil {
				return nil, fmt.Errorf("第 %d 张模板: %w", i+1, err)
			}
			// 传了图就以实际内容为准：调用方算错 sha1 不该导致"永远找不到"。
			if sha != "" && sha != got {
				log.Printf("[watch] 第 %d 张模板指纹不符(给了 %s，实际 %s)，以实际为准", i+1, sha, got)
			}
			sha = got
		}
		if sha == "" {
			return nil, fmt.Errorf("第 %d 张模板既没有图也没有指纹", i+1)
		}
		raw, err := tplstore.Load(sha)
		if err != nil {
			return nil, fmt.Errorf("第 %d 张模板: %w", i+1, err)
		}
		out = append(out, watchTplData{sha: sha, png: raw})
	}
	return out, nil
}

// sleepOrDone 睡一段但能被取消/断开立刻打断。
func sleepOrDone(ctx *core.Ctx, d time.Duration) {
	if d <= 0 {
		return
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
	case <-ctx.Context.Done():
	}
}

// ctxErr 判断会话是否已结束（设备断线/被停止）。取不到 Done 时当"没取消"。
func ctxErr(ctx *core.Ctx) error {
	if ctx == nil {
		return nil
	}
	select {
	case <-ctx.Context.Done():
		return fmt.Errorf("ctx done")
	default:
		return nil
	}
}
