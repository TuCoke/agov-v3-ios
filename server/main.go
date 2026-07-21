// AutoGo 云控服务端。分层:proto(类型)· hub(状态中枢)· automation(识别/多步)· router(命令路由)。
// main 只做装配:建 hub → 建 router → HTTP + 两个 WS 端点(/agent 设备、/client 控制台)。
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/websocket"

	"autogov1/server/brain"
	"autogov1/server/discovery"
	"autogov1/server/hub"
	"autogov1/server/mcp"
	"autogov1/server/proto"
	"autogov1/server/router"
)

var (
	h   = hub.New()
	rtr = router.New(h)

	upgrader = websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		CheckOrigin:     func(r *http.Request) bool { return true }, // 骨架阶段放行跨域;生产需鉴权
	}
)

func main() {
	addr := flag.String("addr", ":9091", "监听地址")
	webDir := flag.String("web", "./web", "控制端静态文件目录")
	flag.Parse()

	// 载入模型配置(llm.env)供 MCP 执行(brain)用;并把环回 MCP 地址告诉 brain。
	_ = brain.LoadEnvFile("llm.env")
	_ = brain.LoadEnvFile("../llm.env")
	if os.Getenv("MCP_URL") == "" {
		_ = os.Setenv("MCP_URL", "http://127.0.0.1"+*addr+"/mcp")
	}

	// UDP 自动发现:agent 广播即可找到本服务端(免配 IP),回复 WS 端口。
	if _, portStr, e := net.SplitHostPort(*addr); e == nil {
		if wsPort, e2 := strconv.Atoi(portStr); e2 == nil {
			go discovery.Serve(9092, wsPort)
		}
	}

	http.HandleFunc("/agent", handleAgent)
	http.HandleFunc("/client", handleClient)
	http.Handle("/mcp", mcp.Handler(h)) // MCP 工具端点(与 /client 并存,供 LLM 宿主驱动)
	http.Handle("/", http.FileServer(http.Dir(*webDir)))

	log.Printf("AutoGo 云控服务端启动: %s", *addr)
	log.Printf("  Agent  连接: ws://<ip>%s/agent", *addr)
	log.Printf("  Client 连接: ws://<ip>%s/client", *addr)
	log.Printf("  MCP    端点: http://<ip>%s/mcp (StreamableHTTP)", *addr)
	log.Printf("  控制台: http://<ip>%s/", *addr)
	if err := http.ListenAndServe(*addr, nil); err != nil {
		log.Fatal("服务端启动失败: ", err)
	}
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
	h.AddDevice(dev)
	defer h.RemoveDevice(dev)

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
				lvl := "ok"
				if !m.OK {
					lvl = "warn"
				}
				h.Logf(dev.ID, lvl, "%s", m.Msg)
			case "yolo_result":
				h.ForwardYolo(dev.ID, &m)
			case "ui_result":
				// 先看是不是 agentv2 内部请求的控件树;不是才广播给控制台
				if !h.OnUITree(dev.ID, m.Nodes) {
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
