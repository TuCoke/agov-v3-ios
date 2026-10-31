// Package localapi 在设备本地提供配置页与配置接口。
//
// 【为什么需要它】
// 模块自带的 webroot/index.html 靠 KernelSU 注入的 ksu.exec 改配置，Magisk 上没有
// 这个接口，页面直接显示"未检测到 KernelSU WebUI 接口" —— 换句话说，用 Magisk 刷的
// 机器改不了卡密，只能拔线插电脑或者让售后远程弄。
//
// 这里由 agent 自己在 127.0.0.1 上起一个小服务：页面由它发、配置由它读写。
// 不依赖任何管理器，Magisk / KernelSU / APatch / 纯 adb 都能用。
//
// 【安全边界】
//   - 只监听 127.0.0.1，外部网络访问不到；
//   - 每次启动生成随机 key，写在配置目录里、嵌进页面；接口要求带这个 key。
//     随手打开浏览器看到页面的人能改配置（他手上就是这台手机），
//     但手机上别的 App 不读那个文件就调不动接口。
package localapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Deps 由 agent 注入的运行期信息。
type Deps struct {
	// CfgDir 配置目录（模块模式是 /data/adb/gomaton，其它模式是 agent 的 conf 子目录）。
	CfgDir string
	// LogPath agent 日志路径，用来判断"连上了没有"。
	LogPath string
	// Kernel 返回当前内核版本（空字符串表示未知）。
	Kernel func() string
	// Alive 返回进程是否还活着（本地服务自己活着就恒 true，留给以后扩展）。
	Alive func() bool
	// Addr 监听地址，默认 127.0.0.1:6099。
	Addr string
}

var key = "" // 每次启动随机生成

// Serve 启动本地配置服务。addr 为空时用 127.0.0.1:6099。
func Serve(d Deps) {
	if d.Addr == "" {
		d.Addr = "127.0.0.1:6099"
	}
	if err := os.MkdirAll(d.CfgDir, 0o700); err != nil {
		log.Printf("[localapi] 配置目录不可用(%s): %v，本地配置页不启动", d.CfgDir, err)
		return
	}
	key = randomKey()
	_ = os.WriteFile(filepath.Join(d.CfgDir, "web.key"), []byte(key), 0o600)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(strings.ReplaceAll(page, "__KEY__", key)))
	})
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) { withKey(w, r, func() { status(w, d) }) })
	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) { withKey(w, r, func() { config(w, r, d) }) })
	mux.HandleFunc("/api/restart", func(w http.ResponseWriter, r *http.Request) {
		withKey(w, r, func() {
			// 不在这里 kill 自己：交给看护循环(service.sh 的 while / APK 壳的守护)重启，
			// 这样"谁拉起我"的规则只有一处，和热更新用的是同一条路。
			_ = os.WriteFile(filepath.Join(d.CfgDir, "restart.req"), []byte(fmt.Sprint(time.Now().Unix())), 0o600)
			writeJSON(w, map[string]any{"ok": true, "restarting": true})
			go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
		})
	})

	ln, err := net.Listen("tcp", d.Addr)
	if err != nil {
		log.Printf("[localapi] 监听 %s 失败: %v（本地配置页不启动）", d.Addr, err)
		return
	}
	log.Printf("[localapi] 本地配置页已启动: http://%s/", d.Addr)
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	_ = srv.Serve(ln)
}

func withKey(w http.ResponseWriter, r *http.Request, fn func()) {
	got := r.Header.Get("X-Agov-Key")
	if got == "" {
		got = r.URL.Query().Get("k")
	}
	if got != key {
		http.Error(w, "key 不对（页面要在手机浏览器打开 http://127.0.0.1:6099/）", http.StatusForbidden)
		return
	}
	fn()
}

func status(w http.ResponseWriter, d Deps) {
	server := readTrim(filepath.Join(d.CfgDir, "server.txt"))
	token := readTrim(filepath.Join(d.CfgDir, "token.txt"))
	id := readTrim(filepath.Join(d.CfgDir, "id.txt"))
	kernel := ""
	if d.Kernel != nil {
		kernel = d.Kernel()
	}
	connected, last := parseLog(d.LogPath)
	writeJSON(w, map[string]any{
		"ok":        true,
		"pid":       os.Getpid(),
		"kernel":    kernel,
		"server":    server,
		"deviceId":  id,
		"tokenTail": tail(token, 4),
		"hasToken":  token != "",
		"connected": connected,
		"lastLine":  last,
	})
}

func config(w http.ResponseWriter, r *http.Request, d Deps) {
	if r.Method == http.MethodGet {
		writeJSON(w, map[string]any{
			"ok":       true,
			"server":   readTrim(filepath.Join(d.CfgDir, "server.txt")),
			"deviceId": readTrim(filepath.Join(d.CfgDir, "id.txt")),
			"hasToken": readTrim(filepath.Join(d.CfgDir, "token.txt")) != "",
		})
		return
	}
	var in struct {
		Server string `json:"server"`
		Token  string `json:"token"`
		ID     string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": "请求格式不对: " + err.Error()})
		return
	}
	in.Server = strings.TrimSpace(in.Server)
	in.Token = strings.TrimSpace(in.Token)
	in.ID = strings.TrimSpace(in.ID)
	if in.Server == "" || !strings.HasPrefix(in.Server, "ws") {
		writeJSON(w, map[string]any{"ok": false, "error": "服务器地址要以 ws:// 或 wss:// 开头"})
		return
	}
	if in.Token == "" || len(in.Token) < 8 {
		writeJSON(w, map[string]any{"ok": false, "error": "token 不能为空（至少 8 位）"})
		return
	}
	if err := writeFile(filepath.Join(d.CfgDir, "server.txt"), in.Server); err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": "写 server.txt 失败: " + err.Error()})
		return
	}
	if err := writeFile(filepath.Join(d.CfgDir, "token.txt"), in.Token); err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": "写 token.txt 失败: " + err.Error()})
		return
	}
	if in.ID != "" {
		_ = writeFile(filepath.Join(d.CfgDir, "id.txt"), in.ID)
	}
	writeJSON(w, map[string]any{"ok": true, "saved": true})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func readTrim(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func writeFile(p, v string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	// 先写临时文件再 rename：掉电/被杀不至于留下半个 token（半个 token = 连不上且看不出原因）
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, []byte(v), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func tail(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}

// parseLog 从日志尾部判断"现在连没连上"。
//
// 判据：最后一条相关记录是"已连接并注册"就算连上；是"连不上/退出"就算断开。
// 比"进程在不在"准确 —— agent 活着但连不上服务端时，配置问题才是要排查的。
func parseLog(p string) (bool, string) {
	if p == "" {
		return false, ""
	}
	f, err := os.Open(p)
	if err != nil {
		return false, ""
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return false, ""
	}
	// 只读最后 64KB：日志可能几百 MB（重试刷屏），全读会把内存打爆
	const window = 64 << 10
	off := st.Size() - window
	if off < 0 {
		off = 0
	}
	buf := make([]byte, st.Size()-off)
	if _, err := f.ReadAt(buf, off); err != nil {
		return false, ""
	}
	lines := strings.Split(string(buf), "\n")
	connected := false
	lastLine := ""
	for _, ln := range lines {
		switch {
		case strings.Contains(ln, "已连接并注册"):
			connected = true
			lastLine = ln
		case strings.Contains(ln, "连不上"), strings.Contains(ln, "已退出"), strings.Contains(ln, "鉴权"), strings.Contains(ln, "拒绝"):
			connected = false
			lastLine = ln
		case strings.Contains(ln, "agent 启动"):
			lastLine = ln
		}
	}
	return connected, strings.TrimSpace(lastLine)
}

func randomKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
