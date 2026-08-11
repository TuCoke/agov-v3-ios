// AutoGo 云控服务端。分层:proto(类型)· hub(状态中枢)· automation(识别/多步)· router(命令路由)。
// main 只做装配:建 hub → 建 router → HTTP + 两个 WS 端点(/agent 设备、/client 控制台)。
package main

import (
	"crypto/subtle"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"autogov1/server/brain"
	"autogov1/server/devices"
	"autogov1/server/discovery"
	"autogov1/server/dispatch"
	"autogov1/server/flows"
	"autogov1/server/hub"
	"autogov1/server/kernel"
	"autogov1/server/materials"
	"autogov1/server/mcp"
	"autogov1/server/proto"
	"autogov1/server/router"
)

var (
	h   = hub.New()
	rtr = router.New(h)

	// 派发队列:同一台设备上的活一条接一条,不同设备并行。
	// 建在这里(而不是 handler 里)是因为它要跨请求存活 —— 队列的意义就在于
	// 记住"还有谁在排队",每次请求新建一个等于没有队列。
	dispatchQ = dispatch.NewQueue(h)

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
	var out []string

	// 公网/穿透入口。这一条【必须显式配置】,推断不出来 ——
	// 网卡上只能看到 VPS 的内网地址(10.x)和 docker 网桥(172.17.0.1 之类),
	// 把它们下发给公网上的手机全是死地址,而且会被 agent 持久化进端点文件,
	// 之后每次重连都去挨个乱试。真机上就是这么"切不到公网"的。
	// 例:AUTOGO_PUBLIC_URL=wss://frpc.api-y.cn/agent
	if pub := strings.TrimSpace(os.Getenv("AUTOGO_PUBLIC_URL")); pub != "" {
		out = append(out, pub) // 排最前:公网可达性最高
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return out
	}
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		if virtualIface(ifc.Name) {
			continue // docker/网桥/虚拟网卡:只有宿主机自己到得了,下发出去纯属噪声
		}
		addrs, e := ifc.Addrs()
		if e != nil {
			continue
		}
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
	}
	return out
}

// virtualIface 判断是不是容器/虚拟网卡 —— 这类地址只有宿主机自己可达。
func virtualIface(name string) bool {
	n := strings.ToLower(name)
	for _, p := range []string{"docker", "br-", "veth", "virbr", "vmnet", "tun", "tap", "cni", "flannel", "kube"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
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

// staticCache 给静态资源加缓存头(见调用处注释:防发版后白屏)。
func staticCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			w.Header().Set("Pragma", "no-cache") // 老浏览器只认这个
			w.Header().Set("Expires", "0")
		}
		next.ServeHTTP(w, r)
	})
}

// ---- 任务状态推送 ----
//
// 任务每推进一步都会触发 OnChange,几十台设备同时跑时频率很高。
// 直接广播会把控制端刷爆,所以做了合并:100ms 内的多次变化只发最后一次。

var taskPushPending int32

func pushTasksTo(c *hub.Client) {
	data, err := json.Marshal(rtr.TaskManager().Jobs())
	if err != nil {
		return
	}
	h.SendTo(c, proto.ServerMsg{Type: "tasks", Jobs: data})
}

func broadcastTasks() {
	if !atomic.CompareAndSwapInt32(&taskPushPending, 0, 1) {
		return // 已有一次待发,合并掉
	}
	time.AfterFunc(100*time.Millisecond, func() {
		atomic.StoreInt32(&taskPushPending, 0)
		data, err := json.Marshal(rtr.TaskManager().Jobs())
		if err != nil {
			return
		}
		h.Broadcast(proto.ServerMsg{Type: "tasks", Jobs: data})
	})
}

func main() {
	addr := flag.String("addr", ":9091", "监听地址")
	webDir := flag.String("web", "./web", "控制端静态文件目录")
	flag.Parse()

	rtr.TaskManager().OnChange = broadcastTasks

	// 派发成功才记发布记录 —— 失败也记的话,那条素材会被当成"已派发",
	// 界面上标着发过了、再也不会重发,而它其实根本没发出去。
	dispatchQ.OnDone = func(it *dispatch.Item) {
		_ = materials.AddPublication(materials.Publication{
			MaterialID: it.MaterialID, DeviceID: it.DeviceID, Status: "done", Note: it.Flow,
		})
	}
	dispatchQ.OnChange = broadcastDispatch

	// 载入模型配置(llm.env)供 MCP 执行(brain)用;并把环回 MCP 地址告诉 brain。
	loadLLMEnv()
	if os.Getenv("MCP_URL") == "" {
		// tools=agent:brain 只要 core+app+vision 这 24 个工具,而不是全量 76 个。
		// 实测全量工具定义 36KB / 约 16,500 token,且**每一轮决策都要重发一遍**;
		// 精简到 24 个后降到约 5,300(-68%)。工具越多模型选得越差是有共识的
		// (接 MCP 平均掉 9.5% 效果,主因就是上下文被工具定义占满、注意力被稀释)。
		// 外部宿主不带 ?tools= 时仍是全量,行为不变。
		u := "http://127.0.0.1" + *addr + "/mcp?tools=agent"
		if authToken != "" { // brain 自己调 MCP 也要带 token
			u += "&token=" + authToken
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

	// 运行时数据目录(脚本模板 / 设备档案 / 素材 + 图片 + 发布记录)。
	//
	// 必须能独立于程序目录:线上更新是"覆盖二进制和 web/",数据要是也躺在同一个目录里,
	// 哪天部署脚本多写一句 rm -rf 就全没了 —— 素材图和发布记录是攒出来的,丢了补不回来。
	// 独立之后备份/迁移也只针对这一个目录,还能单独挂盘。
	// 默认 ./data 保持本地开发原样,线上由 install-server.sh 设成 /var/lib/autogo-server。
	dataDir := os.Getenv("AUTOGO_DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}
	flows.SetDir(filepath.Join(dataDir, "flows"))
	devices.SetDir(filepath.Join(dataDir, "devices"))
	materials.SetDir(filepath.Join(dataDir, "materials"))
	kernel.SetDir(filepath.Join(dataDir, "kernels")) // 内核包(agent 自更新用)
	log.Printf("  数据目录: %s(脚本/设备档案/素材;AUTOGO_DATA_DIR 可改)", dataDir)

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
	http.HandleFunc("/api/flows", withAuth(handleFlows))                     // 脚本管理 CRUD
	http.HandleFunc("/api/devices", withAuth(handleDevices))                 // 设备档案 CRUD
	http.HandleFunc("/api/materials", withAuth(handleMaterials))             // 素材库 CRUD
	http.HandleFunc("/api/materials/upload", withAuth(handleMaterialUpload)) // 素材图片上传
	http.HandleFunc("/api/dispatch", withAuth(handleDispatch))               // 素材派发到设备(预览/执行)
	http.HandleFunc("/api/kernels", withAuth(handleKernels))                 // 内核包列表/最新版
	http.HandleFunc("/api/kernels/file/", withAuth(handleKernelFile))        // 内核包下载(设备取)
	http.HandleFunc("/api/kernels/push", withAuth(handleKernelPush))         // 推送更新到设备
	http.HandleFunc("/api/shell", withAuth(handleShell))                     // 下发 shell 脚本到设备并回传输出
	http.HandleFunc("/api/dispatch/status", withAuth(handleDispatchStatus))  // 派发队列状态(任务页)
	// 素材图片静态服务。单独挂而不是塞进 webDir:素材是运行时数据,
	// 和前端构建产物混在一起会被下次发版覆盖掉。
	http.Handle("/materials/img/", http.StripPrefix("/materials/img/", http.FileServer(http.Dir(materials.ImageDir()))))
	http.Handle("/mcp", withAuthH(mcp.Handler(h))) // MCP 工具端点(与 /client 并存,供 LLM 宿主驱动)
	// 静态控制台页不鉴权(没 token 也只是空壳)。
	// 缓存策略必须区分对待,否则每次发版用户都会白屏:
	//   assets/*  文件名带内容 hash,内容永不变 → 可以长缓存
	//   index.html 每次发版都变(引用新 hash),而旧 hash 文件已被删除 ——
	//              一旦被缓存,浏览器就拿旧 HTML 去请求不存在的 JS,404 → 整页空白,
	//              而且连报错都看不到。实测踩过,必须 no-cache。
	http.Handle("/", staticCache(http.FileServer(http.Dir(*webDir))))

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
	pushTasksTo(c) // 新控制端接上先补一份任务快照,不然要等下次状态变化才看得到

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
//
//	GET  /api/flows            列出全部
//	GET  /api/flows?name=X     取一个
//	POST /api/flows            保存(body=Flow JSON)
//	DELETE /api/flows?name=X   删除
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

// handleMaterials 素材库 CRUD:
//
//	GET    /api/materials              列出(?platform=xhs 只看适用该平台的)
//	GET    /api/materials?id=X         取一条
//	POST   /api/materials              保存(body=Material JSON;id 为空则新建)
//	DELETE /api/materials?id=X         删除
//
// 返回列表时一并带上「已派发」统计,前端要用它显示 N 并在派发面板里灰掉重复组合 ——
// 分两个请求拿会出现列表和统计不同步的瞬间。
func handleMaterials(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		if id := r.URL.Query().Get("id"); id != "" {
			m, err := materials.Get(id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(m)
			return
		}
		list, err := materials.List(r.URL.Query().Get("platform"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		sent, sentTo, err := materials.SentCount()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"items": list, "sent": sent, "sentTo": sentTo})
	case http.MethodPost:
		var m materials.Material
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		saved, err := materials.Save(&m)
		if err != nil {
			// 标题为空/没选平台属于用户输入问题,给 400 而不是 500,前端才能如实提示
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(saved)
	case http.MethodDelete:
		if err := materials.Delete(r.URL.Query().Get("id")); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleMaterialUpload 图片上传(multipart,字段名 file,可多选)。
// 返回 {urls:[...]},前端把它填进素材的 images。
func handleMaterialUpload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// 32MB 内存上限,超出落临时文件;素材图通常几百 KB,够用
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var urls []string
	for _, fh := range r.MultipartForm.File["file"] {
		f, err := fh.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			continue
		}
		url, err := materials.SaveImage(fh.Filename, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		urls = append(urls, url)
	}
	if len(urls) == 0 {
		http.Error(w, "没有收到文件(字段名应为 file)", http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"urls": urls})
}

// handleDevices 设备档案(重命名/分组/备注):
//
//	GET  /api/devices    列出全部档案
//	POST /api/devices    保存一台(body=Profile JSON),存后立即重广播设备列表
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

// handleDispatch 素材派发:选素材 + 选流程 + 选设备 → 展开 → 下发回放。
//
//	POST /api/dispatch            真派发
//	POST /api/dispatch?preview=1  只返回展开后的步骤,不下发(界面拿去预览)
//
// 预览和执行走【同一条展开路径】。做成两套实现的话,界面上看到的步骤
// 和真正跑的步骤迟早会不一致 —— 那种偏差极难发现,因为两边看起来都"对"。
func handleDispatch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req dispatch.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求解析失败: "+err.Error(), http.StatusBadRequest)
		return
	}
	if r.URL.Query().Get("preview") == "1" {
		req.Preview = true
	}

	// 图片 URL 要补成设备够得着的绝对地址。手机上的 agent 连的是本机的
	// 局域网地址,不是 127.0.0.1 —— 用请求里的 Host 拼(用户从哪个地址打开
	// 控制台,设备多半也能从那个地址下载)。
	base := "http://" + r.Host
	if fw := r.Header.Get("X-Forwarded-Proto"); fw == "https" {
		base = "https://" + r.Host
	}

	plan, err := dispatch.BuildPlan(req, base)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Preview {
		_ = json.NewEncoder(w).Encode(plan)
		return
	}

	// 校验全部通过后才开跑,每台独立回放互不阻塞。
	// 交给队列,不再各起各的 goroutine。
	//
	// 裸 goroutine 的问题:选了 3 条素材发给同一台手机,就是 3 条流程同时操作
	// 同一块屏幕 —— 一条在勾图、另一条在点发布,状态互相踩,而事后看日志
	// 每一步都"成功"。队列保证同设备一条接一条,不同设备之间照旧并行。
	batch := dispatchQ.Submit(plan.Flow, plan.Jobs)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok": true, "任务数": len(plan.Jobs), "批次": batch.ID,
	})
}

// handleKernels 内核包分发。
//
//	GET /api/kernels                列出所有包(控制台展示可选版本)
//	GET /api/kernels?arch=arm64     该架构的最新包
//	GET /api/kernels/file/<文件名>   下载包本体(设备来取)
func handleKernels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	arch := r.URL.Query().Get("arch")
	if arch != "" {
		k, ok := kernel.Latest(arch)
		if !ok {
			http.Error(w, "没有 "+arch+" 架构的内核包", http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(kernelJSON(r, k))
		return
	}
	all, err := kernel.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := make([]map[string]any, 0, len(all))
	for _, k := range all {
		out = append(out, kernelJSON(r, k))
	}
	_ = json.NewEncoder(w).Encode(out)
}

// kernelJSON 补上设备可访问的下载地址。
//
// 地址必须用请求里的 Host 拼:agent 在手机上跑,127.0.0.1 对它是它自己。
// 这跟素材图那边同一个道理 —— 那次漏补全,现象是"下载失败"却看不出根因在地址。
func kernelJSON(r *http.Request, k kernel.Info) map[string]any {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return map[string]any{
		"版本": k.Version, "架构": k.Arch, "大小": k.Size, "sha256": k.SHA256,
		"url": scheme + "://" + r.Host + "/api/kernels/file/" + filepath.Base(k.File),
	}
}

func handleKernelFile(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(strings.TrimPrefix(r.URL.Path, "/api/kernels/file/"))
	if name == "" || name == "." || name == "/" {
		http.Error(w, "bad name", http.StatusBadRequest)
		return
	}
	// 只认 kernel.Dir() 下的文件,并且经过 Base() 去掉了任何路径成分 ——
	// 否则 ../../ 就能把服务端上的任意文件读走。
	http.ServeFile(w, r, filepath.Join(kernel.Dir(), name))
}

// handleKernelPush 把更新推给指定设备。
//
//	POST /api/kernels/push {"设备":["phone"],"版本":"1.2.3","架构":"arm64"}
//
// 版本留空 = 推该架构的最新包。
func handleKernelPush(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Devices []string `json:"设备"`
		Version string   `json:"版本"`
		Arch    string   `json:"架构"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求解析失败: "+err.Error(), http.StatusBadRequest)
		return
	}
	if len(req.Devices) == 0 {
		http.Error(w, "没选设备", http.StatusBadRequest)
		return
	}
	if req.Arch == "" {
		req.Arch = "arm64"
	}
	var k kernel.Info
	var ok bool
	if req.Version == "" {
		k, ok = kernel.Latest(req.Arch)
	} else {
		k, ok = kernel.Get(req.Version, req.Arch)
	}
	if !ok {
		http.Error(w, "找不到对应的内核包", http.StatusNotFound)
		return
	}
	info := kernelJSON(r, k)
	url, _ := info["url"].(string)
	for _, id := range req.Devices {
		h.Logf(id, "info", "▶ 推送内核更新 %s(%s)", k.Version, k.Arch)
		// val=包地址 text=sha256 path=版本号(复用现有字段,不改 proto)
		h.SendCmd(id, &proto.Cmd{Cmd: "self_update", Val: url, Text: k.SHA256, Path: k.Version})
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok": true, "版本": k.Version, "设备数": len(req.Devices),
	})
}

// handleShell 把一段 shell 脚本下发给指定设备执行,并把输出原样带回。
//
//	POST /api/shell {"设备":["phone"],"脚本":"...","超时":60}
//
// 用 Query 而不是 SendCmd:运维要看的就是输出,即发不等回执等于什么都没做。
// 多台设备并发跑,各自的输出分开返回 —— 合并成一坨的话,排查时根本分不清是哪台。
func handleShell(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Devices []string `json:"设备"`
		Script  string   `json:"脚本"`
		Timeout int      `json:"超时"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求解析失败: "+err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Script) == "" {
		http.Error(w, "脚本为空", http.StatusBadRequest)
		return
	}
	if len(req.Devices) == 0 {
		http.Error(w, "没选设备", http.StatusBadRequest)
		return
	}
	if req.Timeout <= 0 {
		req.Timeout = 60
	}

	type result struct {
		Device string `json:"设备"`
		OK     bool   `json:"成功"`
		Output string `json:"输出"`
		Err    string `json:"错误,omitempty"`
	}
	out := make([]result, len(req.Devices))
	var wg sync.WaitGroup
	for i, id := range req.Devices {
		wg.Add(1)
		go func(i int, id string) {
			defer wg.Done()
			out[i] = result{Device: id}
			// 等待上限比脚本超时多给 15s:设备侧超时后还要把结果发回来,
			// 这边卡得一样紧的话,超时脚本的输出永远拿不到。
			rep, err := h.Query(id, &proto.Cmd{Cmd: "shell", Text: req.Script, Value: req.Timeout},
				time.Duration(req.Timeout+15)*time.Second)
			if err != nil {
				out[i].Err = err.Error()
				return
			}
			var d struct {
				Output string `json:"output"`
				Error  string `json:"error"`
			}
			_ = json.Unmarshal(rep.Data, &d)
			out[i].OK = rep.OK
			out[i].Output = d.Output
			if !rep.OK {
				if d.Error != "" {
					out[i].Err = d.Error
				} else {
					out[i].Err = rep.Msg
				}
			}
		}(i, id)
	}
	wg.Wait()
	_ = json.NewEncoder(w).Encode(map[string]any{"结果": out})
}

// ---- 派发队列状态推送 ----
//
// 和任务推送同一套合并策略:一份活 39 步、每步都会触发一次变更,
// 几台设备同时跑时频率很高,直接广播会把控制台刷爆。

var dispatchPushPending int32

func broadcastDispatch() {
	if !atomic.CompareAndSwapInt32(&dispatchPushPending, 0, 1) {
		return // 已有一次待发,合并掉
	}
	time.AfterFunc(150*time.Millisecond, func() {
		atomic.StoreInt32(&dispatchPushPending, 0)
		data, err := json.Marshal(dispatchQ.Batches())
		if err != nil {
			return
		}
		h.Broadcast(proto.ServerMsg{Type: "dispatch", Jobs: data})
	})
}

// handleDispatchStatus 派发队列快照(任务页轮询/首次加载用;实时更新走 WS 推送)。
func handleDispatchStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(dispatchQ.Batches())
}
