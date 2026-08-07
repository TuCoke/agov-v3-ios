// AutoGo 云控服务端。分层:proto(类型)· hub(状态中枢)· automation(识别/多步)· router(命令路由)。
// main 只做装配:建 hub → 建 router → HTTP + 两个 WS 端点(/agent 设备、/client 控制台)。
package main

import (
	"crypto/subtle"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gorilla/websocket"

	"autogov1/server/brain"
	"autogov1/server/devices"
	"autogov1/server/discovery"
	"autogov1/server/flows"
	"autogov1/server/hub"
	"autogov1/server/mcp"
	"autogov1/server/proto"
	"autogov1/server/router"
)

var (
	h   = hub.New()
	rtr = router.New(h)

	// authToken 公网鉴权密钥。由 AUTOGO_TOKEN 环境变量注入;空=不鉴权(本地开发)。
	// 设了之后 /agent /client /mcp 都要带 ?token= 或 Authorization: Bearer,否则 401。
	authToken = os.Getenv("AUTOGO_TOKEN")

	upgrader = websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		// 跨域交给 token 鉴权兜底:别的网页能发起 WS 但拿不到 token,连不上。
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	// serverWSPort 本机 WS 监听端口(从 -addr 解析);注册后据此拼本机 LAN 端点下发给 agent。
	serverWSPort int
)

// lanAgentEndpoints 枚举本机私网 IPv4,拼成 agent 可连的 ws://ip:port/agent 列表。
// 注册后下发给 agent(B 方案):agent 借 adb reverse 先连上 → 拿到这些 LAN 地址 → 拔 USB
// 后自动改用它们连,无需在 APK 里写死服务端 IP;PC 的 IP 变了,下次注册自动上报新的。
func lanAgentEndpoints() []string {
	if serverWSPort == 0 {
		return nil
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var out []string
	for _, a := range addrs {
		var ip net.IP
		switch v := a.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		ip4 := ip.To4()
		if ip4 == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || !ip.IsPrivate() {
			continue
		}
		out = append(out, fmt.Sprintf("ws://%s:%d/agent", ip4.String(), serverWSPort))
	}
	return out
}

// tokenOK 校验请求是否带对 token(query ?token= 或 Authorization: Bearer)。
// 未配置 authToken 时恒为 true(本地开发不鉴权)。常量时间比较防时序侧信道。
func tokenOK(r *http.Request) bool {
	if authToken == "" {
		return true
	}
	t := r.URL.Query().Get("token")
	if t == "" {
		if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer ") {
			t = strings.TrimPrefix(a, "Bearer ")
		}
	}
	return subtle.ConstantTimeCompare([]byte(t), []byte(authToken)) == 1
}

// withAuth 给 HandlerFunc 套 token 校验。
func withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !tokenOK(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// withAuthH 给 Handler 套 token 校验(用于 /mcp)。
func withAuthH(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !tokenOK(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	addr := flag.String("addr", ":9091", "监听地址")
	webDir := flag.String("web", "./web", "控制端静态文件目录")
	flag.Parse()

	// 载入模型配置(llm.env)供 MCP 执行(brain)用;并把环回 MCP 地址告诉 brain。
	loadLLMEnv()
	if os.Getenv("MCP_URL") == "" {
		u := "http://127.0.0.1" + *addr + "/mcp"
		if authToken != "" { // brain 自己调 MCP 也要带 token
			u += "?token=" + authToken
		}
		_ = os.Setenv("MCP_URL", u)
	}

	// UDP 自动发现:agent 广播即可找到本服务端(免配 IP),回复 WS 端口。
	if _, portStr, e := net.SplitHostPort(*addr); e == nil {
		if wsPort, e2 := strconv.Atoi(portStr); e2 == nil {
			serverWSPort = wsPort // 供注册后给 agent 下发本机 LAN 端点用(B 方案:免写死 IP)
			go discovery.Serve(9092, wsPort)
		}
	}

	flows.SeedDefaults() // 首次启动写入内置脚本模板(小红书发文等)

	// 设备档案:加载 + 注入 hub 快照解析器(备注名覆盖显示名/补分组/备注,重连不丢)
	devices.Load()
	hub.ProfileResolver = func(id string) (string, string, string, bool) {
		p := devices.Get(id)
		if p == nil {
			return "", "", "", false
		}
		return p.Name, p.Group, p.Note, true
	}

	http.HandleFunc("/agent", withAuth(handleAgent))
	http.HandleFunc("/client", withAuth(handleClient))
	http.HandleFunc("/api/flows", withAuth(handleFlows))     // 脚本管理 CRUD
	http.HandleFunc("/api/devices", withAuth(handleDevices)) // 设备档案 CRUD
	http.Handle("/mcp", withAuthH(mcp.Handler(h)))       // MCP 工具端点(与 /client 并存,供 LLM 宿主驱动)
	http.Handle("/", http.FileServer(http.Dir(*webDir))) // 静态控制台页不鉴权(没 token 也只是空壳)

	log.Printf("AutoGo 云控服务端启动: %s", *addr)
	log.Printf("  Agent  连接: ws://<ip>%s/agent", *addr)
	log.Printf("  Client 连接: ws://<ip>%s/client", *addr)
	log.Printf("  MCP    端点: http://<ip>%s/mcp (StreamableHTTP)", *addr)
	log.Printf("  控制台: http://<ip>%s/", *addr)
	if authToken != "" {
		log.Printf("  鉴权: 已开启(AUTOGO_TOKEN);连接需带 ?token= 或 Authorization: Bearer")
	} else {
		log.Printf("  鉴权: 未开启(本地开发);公网部署务必设 AUTOGO_TOKEN 环境变量")
	}
	// 把模型配置有没有加载上打出来 —— 否则要等到点了「AI 执行」才知道没配,
	// 而那时报的是"缺 LLM_API_KEY",看不出到底是文件没找到还是内容不对。
	if c := brain.ConfigFromEnv(); c.APIKey != "" && c.BaseURL != "" && c.Model != "" {
		log.Printf("  模型: %s @ %s(llm.env 已加载)", c.Model, c.BaseURL)
	} else {
		wd, _ := os.Getwd()
		log.Printf("  模型: 未配置 —— AI 执行/视觉定位不可用。把 llm.env 放到二进制同目录(当前工作目录 %s)", wd)
	}
	if err := http.ListenAndServe(*addr, nil); err != nil {
		log.Fatal("服务端启动失败: ", err)
	}
}

// loadLLMEnv 找并载入 llm.env。
//
// 只用相对路径太脆:进程的工作目录取决于谁拉起它 —— systemd 的 WorkingDirectory、
// 手动 cd 到别处再跑、面板类工具托管,都会让 "llm.env" 指向意料之外的地方,
// 现象是文件明明装好了却一直报"缺 LLM_API_KEY"(线上踩过)。
// 二进制同目录才是稳的:install-server.sh 正是把两者放在一起的。
// LoadEnvFile 不覆盖已存在的环境变量,所以靠前的来源优先(systemd Environment= 最高)。
func loadLLMEnv() {
	tried := []string{"llm.env", "../llm.env"}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		tried = append(tried, filepath.Join(d, "llm.env"), filepath.Join(d, "..", "llm.env"))
	}
	for _, p := range tried {
		_ = brain.LoadEnvFile(p)
	}
}

// forwardedAddr 取反向代理转发过来的真实客户端地址:优先 X-Forwarded-For 的第一个 IP,
// 否则 X-Real-IP;都没有(直连,无代理)返回空 → 调用方回退用 WS 远端地址。
func forwardedAddr(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff == "" {
		return strings.TrimSpace(r.Header.Get("X-Real-IP"))
	}
	if i := strings.IndexByte(xff, ','); i >= 0 {
		xff = xff[:i]
	}
	return strings.TrimSpace(xff)
}

// handleAgent 设备端连接:首帧 register,之后持续收心跳/结果/二进制流。
func handleAgent(w http.ResponseWriter, r *http.Request) {
	raw, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("agent 升级失败: %v", err)
		return
	}
	conn := hub.NewSafeConn(raw)
	defer conn.Close()

	mt, data, err := conn.ReadMessage()
	if err != nil || mt != websocket.TextMessage {
		log.Printf("agent 未发送 register 文本帧, 断开")
		return
	}
	var reg proto.AgentMsg
	if err := json.Unmarshal(data, &reg); err != nil || reg.Type != "register" || reg.DeviceID == "" {
		log.Printf("agent register 无效: %v", err)
		return
	}

	dev := hub.NewDevice(reg, conn)
	// 经反向代理(nginx/frp)转发时,WS 远端地址是回环(127.0.0.1)→ 会被误判成 adb。
	// nginx 已传 X-Forwarded-For/X-Real-IP(见 deploy-server/nginx-autogov.conf),用它重判真实连接类型。
	if a := forwardedAddr(r); a != "" {
		dev.Addr = a
		dev.Conn = hub.ClassifyConn(a)
	}
	h.AddDevice(dev)
	defer h.RemoveDevice(dev)

	// B 方案:把本机 LAN 端点下发给 agent,拔 USB / 换网也能自己连回来(APK 不写死 IP)。
	if eps := lanAgentEndpoints(); len(eps) > 0 {
		_ = conn.WriteJSON(map[string]any{"type": "cmd", "cmd": "server_endpoints", "text": strings.Join(eps, ",")})
	}

	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		switch mt {
		case websocket.BinaryMessage:
			if len(data) < 1 {
				continue
			}
			switch data[0] { // [type][payload]
			case proto.BinVideo:
				h.RelayVideo(dev.ID, data[1:])
			case proto.BinThumbnail:
				h.RelayThumbnail(dev.ID, data[1:])
			case proto.BinScreenshot:
				h.OnScreenshot(dev.ID, data[1:])
			}
		case websocket.TextMessage:
			var m proto.AgentMsg
			if err := json.Unmarshal(data, &m); err != nil {
				continue
			}
			switch m.Type {
			case "heartbeat":
				h.UpdateDeviceStatus(dev.ID, m.Battery, m.FgApp)
			case "result":
				h.ForwardResult(dev.ID, &m)
			case "findtap_result":
				h.ForwardFindtap(dev.ID, &m)
			case "op_result":
				// 先看是不是某个查询往返(Query)在等的回执(按 id 配对);是则交付,不再落日志。
				if !h.OnOpResult(dev.ID, m.ID, m.OK, m.Msg, m.Data) {
					lvl := "ok"
					if !m.OK {
						lvl = "warn"
					}
					h.Logf(dev.ID, lvl, "%s", m.Msg)
				}
			case "yolo_result":
				h.ForwardYolo(dev.ID, &m)
			case "ocr_result":
				h.ForwardOCR(dev.ID, &m)
			case "ui_result":
				// 先看是不是 agentv2/brain/MCP 内部请求的控件树(按 id 精确配对);不是才广播给控制台。
				// 动作类 ui_result(ui_click/ui_scroll/ui_long_click)无 id → 一律走广播,不会误消费 dump 等待者。
				if !h.OnUITree(dev.ID, m.ID, m.Nodes) {
					h.ForwardUI(dev.ID, &m)
				}
			}
		}
	}
}

// handleClient 控制端连接:读消息 → router 分发。视频/设备列表由 hub 主动下发。
func handleClient(w http.ResponseWriter, r *http.Request) {
	raw, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("client 升级失败: %v", err)
		return
	}
	conn := hub.NewSafeConn(raw)
	defer conn.Close()

	c := hub.NewClient(conn)
	h.AddClient(c)
	defer h.RemoveClient(c)

	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if mt != websocket.TextMessage {
			continue
		}
		var m proto.ClientMsg
		if err := json.Unmarshal(data, &m); err != nil {
			continue
		}
		rtr.Dispatch(c, &m)
	}
}

// handleFlows 脚本管理 CRUD(REST):
//   GET  /api/flows            列出全部
//   GET  /api/flows?name=X     取一个
//   POST /api/flows            保存(body=Flow JSON)
//   DELETE /api/flows?name=X   删除
func handleFlows(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		if name := r.URL.Query().Get("name"); name != "" {
			f, err := flows.Get(name)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(f)
			return
		}
		list, err := flows.List()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var f flows.Flow
		if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := flows.Save(&f); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	case http.MethodDelete:
		if err := flows.Delete(r.URL.Query().Get("name")); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleDevices 设备档案(重命名/分组/备注):
//   GET  /api/devices    列出全部档案
//   POST /api/devices    保存一台(body=Profile JSON),存后立即重广播设备列表
func handleDevices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		_ = json.NewEncoder(w).Encode(devices.List())
	case http.MethodPost:
		var p devices.Profile
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.ID == "" {
			http.Error(w, "bad profile", http.StatusBadRequest)
			return
		}
		if err := devices.Save(&p); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		h.BroadcastDeviceList() // 立即让控制台看到新名字/分组
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
