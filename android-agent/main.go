package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/Dasongzi1366/AutoGo/device"
	"github.com/gorilla/websocket"
)

// 默认走 adb reverse 的 USB 隧道:PC 上执行 `adb reverse tcp:9091 tcp:9091` 后,
// 手机的 127.0.0.1:9091 即通到 PC 的服务端,和 WiFi 是否同网段无关(USB 联调最稳)。
// 走局域网/公网时改成 PC 的实际 IP,或用环境变量 AGENT_SERVER 覆盖。
const defaultServer = "ws://127.0.0.1:9091/agent"

// Agent 是设备端运行时:持有到 Server 的连接与编码状态。
type Agent struct {
	server    string
	id        string
	name      string
	displayId int

	mu       sync.Mutex
	conn     *websocket.Conn
	writeMu  sync.Mutex
	encoding bool
	videoCmd *exec.Cmd

	width, height int
}

func main() {
	def := defaultServer
	if env := os.Getenv("AGENT_SERVER"); env != "" {
		def = env
	}
	server := flag.String("server", def, "服务端 Agent 端点")
	id := flag.String("id", "", "设备ID(默认取设备型号+分辨率)")
	name := flag.String("name", "", "设备备注名")
	flag.Parse()

	w, h, _, _ := device.GetDisplayInfo(0)
	a := &Agent{server: *server, id: *id, name: *name, displayId: 0, width: w, height: h}
	if a.id == "" {
		a.id = defaultID(w, h)
	}
	if a.name == "" {
		a.name = a.id
	}

	// 保持屏幕常亮(USB/充电时)。否则灭屏 screenrecord 会 INVALID_LAYER_STACK 出不了帧。
	_ = exec.Command("svc", "power", "stayon", "true").Run()

	// 视频改由设备本地 screenrecord 提供(见 video.go),不再依赖被关的 core。
	vv := "hello"
	fmt.Println("测试打印 %s", vv)

	fmt.Printf("测试打印 %s", vv)
	// 断线重连主循环
	for {
		if err := a.run(); err != nil {
			log.Printf("连接断开: %v, 3s 后重连", err)
		}
		a.stopVideo() // 断线时停掉本地 screenrecord
		time.Sleep(3 * time.Second)
	}
}

// run 建立一次连接:拨出 -> 注册 -> 起心跳/缩略图 -> 读命令直到断开。
func (a *Agent) run() error {
	conn, _, err := websocket.DefaultDialer.Dial(a.server, nil)
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.conn = conn
	a.mu.Unlock()
	defer conn.Close()

	// 注册
	if err := a.writeJSON(registerMsg{
		Type: "register", DeviceID: a.id, Name: a.name,
		Model: "AutoGo", Width: a.width, Height: a.height, AndroidVer: "",
	}); err != nil {
		return err
	}
	log.Printf("已连接并注册: %s (%dx%d)", a.id, a.width, a.height)

	// 后台任务:心跳 + 缩略图
	stop := make(chan struct{})
	defer close(stop)
	go a.heartbeatLoop(stop)
	go a.thumbnailLoop(stop)

	// 读命令
	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		if mt != websocket.TextMessage {
			continue
		}
		var c Cmd
		if err := json.Unmarshal(data, &c); err != nil {
			continue
		}
		a.handleCmd(&c)
	}
}

// defaultID 仅用于本地测试;真实部署应通过 -id 给每台设备分配稳定 ID。
func defaultID(w, h int) string {
	return fmt.Sprintf("AG-%dx%d", w, h)
}
