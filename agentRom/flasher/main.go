// Gomaton Flasher —— 独立 fastboot 批量刷机小工具(纯 Go 单二进制)。
//
// 定位:agentRom 用 WSL 预先做好定制镜像(system_agov.img + boot_agov.img),
// 这个工具只负责【把做好的镜像批量刷进多台设备】—— 纯 fastboot、免 WSL、谁都能用。
// 注入不在这里(见 agentRom 那套),两件事拆开(用户拍板)。
//
// 界面就是 web/index.html(内嵌进 exe),本机起个 localhost 小服务 + 自动开浏览器;
// 后端 Go 调 fastboot,逐台并发刷、实时回进度(SSE)。
//
// 这是【HTTP/浏览器版原型】,先跑通逻辑;另有一份原生窗口版(src-tauri,同一份 web/index.html
// 靠 window.__TAURI__ 自动切到 invoke 通道)。两版共用 fastboot 逻辑与界面,互不删除。
package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
)

//go:embed web
var webFS embed.FS

// —— 数据模型 ——

// Device 一台处于 fastboot 模式的设备。
type Device struct {
	Serial   string `json:"serial"`
	Product  string `json:"product"`  // getvar product,用于机型校验
	Unlocked bool   `json:"unlocked"` // BL 是否解锁
	Model    string `json:"model"`    // 展示名(暂用 product)
}

// ROM 一个【已做好】的定制镜像包(一个文件夹)。
type ROM struct {
	Dir     string `json:"dir"`
	Name    string `json:"name"`    // 机型名(展示)
	Product string `json:"product"` // 期望的 fastboot product(机型校验;空=不校验)
	Android string `json:"android"`
	Verity  bool   `json:"verity"` // 该机型 verity/AVB 是否开(开则需刷 disable 的 vbmeta)
	System  string `json:"system"`
	Boot    string `json:"boot"`
	Vbmeta  string `json:"vbmeta"`
	OK      bool   `json:"ok"`   // 镜像齐不齐,能不能刷
	Warn    string `json:"warn"` // 提示(缺件 / 无机型校验信息)
}

// Opts 刷机选项。
type Opts struct {
	Reboot        bool `json:"reboot"`
	DisableVbmeta bool `json:"disableVbmeta"`
	Concurrency   int  `json:"concurrency"`
}

// Event SSE 事件(进度 / 日志 / 全部完成)。
type Event struct {
	Type   string `json:"type"` // progress | log | alldone
	Serial string `json:"serial,omitempty"`
	Phase  string `json:"phase,omitempty"` // check|vbmeta|system|boot|reboot|done
	Pct    int    `json:"pct,omitempty"`
	State  string `json:"state,omitempty"` // wait|run|done|fail
	Level  string `json:"level,omitempty"` // info|ok|warn|err
	Text   string `json:"text,omitempty"`
	At     string `json:"at,omitempty"`
}

// —— SSE 广播 hub ——

type hub struct {
	mu   sync.Mutex
	subs map[chan Event]bool
}

func newHub() *hub { return &hub{subs: map[chan Event]bool{}} }

func (h *hub) sub() chan Event {
	ch := make(chan Event, 128)
	h.mu.Lock()
	h.subs[ch] = true
	h.mu.Unlock()
	return ch
}
func (h *hub) unsub(ch chan Event) {
	h.mu.Lock()
	if h.subs[ch] {
		delete(h.subs, ch)
		close(ch)
	}
	h.mu.Unlock()
}
func (h *hub) emit(e Event) {
	h.mu.Lock()
	for ch := range h.subs {
		select {
		case ch <- e:
		default: // 订阅端跟不上就丢这条,不阻塞刷机
		}
	}
	h.mu.Unlock()
}

// —— 应用状态 ——

type app struct {
	fb   string
	hub  *hub
	mu   sync.Mutex
	rom  ROM
	devs []Device
	stop atomic.Bool
	busy atomic.Bool
}

func (a *app) stopped() bool { return a.stop.Load() }

// loadROM 从一个文件夹读定制镜像 + 可选的 rom.json 元信息。
func loadROM(dir string) ROM {
	r := ROM{Dir: dir}
	if b, err := os.ReadFile(filepath.Join(dir, "rom.json")); err == nil {
		_ = json.Unmarshal(b, &r)
	}
	r.Dir = dir
	r.System = firstExisting(dir, "system_agov.img", "system.img")
	r.Boot = firstExisting(dir, "boot_agov.img", "boot.img")
	if r.Vbmeta == "" {
		r.Vbmeta = firstExisting(dir, "vbmeta.img")
	}
	if r.Name == "" {
		r.Name = filepath.Base(dir)
	}
	switch {
	case r.System == "" || r.Boot == "":
		r.Warn = "缺 system_agov.img 或 boot_agov.img —— 先用 agentRom 做好镜像放进这个目录"
	case r.Product == "":
		r.OK = true
		r.Warn = "无 rom.json/product,无法机型校验(刷前请人工确认机型一致,刷错包会变砖)"
	default:
		r.OK = true
	}
	return r
}

// —— HTTP handlers ——

func (a *app) handleDevices(w http.ResponseWriter, _ *http.Request) {
	a.mu.Lock()
	a.devs = a.listDevices()
	resp := map[string]any{"rom": a.rom, "devices": a.devs, "fastboot": a.fb}
	a.mu.Unlock()
	writeJSON(w, resp)
}

func (a *app) handleROM(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Dir string `json:"dir"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	dir := filepath.Clean(body.Dir)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		writeJSON(w, ROM{Warn: "目录不存在:" + body.Dir})
		return
	}
	rom := loadROM(dir)
	a.mu.Lock()
	a.rom = rom
	a.mu.Unlock()
	writeJSON(w, rom)
}

func (a *app) handleFlash(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Serials []string `json:"serials"`
		Opts    Opts     `json:"opts"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	a.mu.Lock()
	rom := a.rom
	devs := a.devs
	a.mu.Unlock()

	if !rom.OK {
		writeJSON(w, map[string]any{"ok": false, "err": "还没选好可用的镜像包"})
		return
	}
	if a.busy.Load() {
		writeJSON(w, map[string]any{"ok": false, "err": "正在刷,别重复点"})
		return
	}
	if body.Opts.Concurrency <= 0 {
		body.Opts.Concurrency = 3
	}
	pick := map[string]bool{}
	for _, s := range body.Serials {
		pick[s] = true
	}
	var targets []Device
	for _, d := range devs {
		if pick[d.Serial] {
			targets = append(targets, d)
		}
	}
	if len(targets) == 0 {
		writeJSON(w, map[string]any{"ok": false, "err": "没有选中任何设备"})
		return
	}

	a.stop.Store(false)
	a.busy.Store(true)
	go func() {
		sem := make(chan struct{}, body.Opts.Concurrency)
		var wg sync.WaitGroup
		for _, d := range targets {
			wg.Add(1)
			go func(d Device) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				if a.stopped() {
					return
				}
				a.flashOne(d, rom, body.Opts)
			}(d)
		}
		wg.Wait()
		a.busy.Store(false)
		a.hub.emit(Event{Type: "alldone"})
	}()
	writeJSON(w, map[string]any{"ok": true, "count": len(targets)})
}

func (a *app) handleStop(w http.ResponseWriter, _ *http.Request) {
	a.stop.Store(true)
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) handleEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no flush", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	ch := a.hub.sub()
	defer a.hub.unsub(ch)
	fl.Flush()
	enc := json.NewEncoder(w)
	for {
		select {
		case <-r.Context().Done():
			return
		case e := <-ch:
			w.Write([]byte("data: "))
			_ = enc.Encode(e) // Encode 自带换行
			w.Write([]byte("\n"))
			fl.Flush()
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func openBrowser(url string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("cmd", "/c", "start", "", url).Start()
	case "darwin":
		_ = exec.Command("open", url).Start()
	default:
		_ = exec.Command("xdg-open", url).Start()
	}
}

func main() {
	a := &app{fb: locateFastboot(), hub: newHub()}
	log.Printf("fastboot: %s", a.fb)

	sub, _ := fs.Sub(webFS, "web")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/devices", a.handleDevices)
	mux.HandleFunc("/api/rom", a.handleROM)
	mux.HandleFunc("/api/flash", a.handleFlash)
	mux.HandleFunc("/api/stop", a.handleStop)
	mux.HandleFunc("/api/events", a.handleEvents)

	// 只听回环,随机空闲端口(避免端口冲突)。
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	url := "http://" + ln.Addr().String() + "/"
	log.Printf("界面: %s", url)
	if os.Getenv("FLASHER_NO_OPEN") == "" {
		openBrowser(url)
	}
	log.Fatal(http.Serve(ln, mux))
}
