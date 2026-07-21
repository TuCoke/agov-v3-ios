// e2e 用纯 Go 同时扮演 Agent 与 Client 连上运行中的服务端,逐项断言核心链路。
// 用法: go run . -server 127.0.0.1:9091
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

const deviceID = "MOCK-1"

var pass, fail int

func check(name string, ok bool, detail string) {
	if ok {
		pass++
		fmt.Printf("  ✅ %s\n", name)
	} else {
		fail++
		fmt.Printf("  ❌ %s — %s\n", name, detail)
	}
}

// readUntil 在超时内反复读取 text 帧,交给 match 判定;返回匹配到的消息。
func readUntilText(c *websocket.Conn, timeout time.Duration, match func(map[string]any) bool) (map[string]any, bool) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		_ = c.SetReadDeadline(deadline)
		mt, data, err := c.ReadMessage()
		if err != nil {
			return nil, false
		}
		if mt != websocket.TextMessage {
			continue
		}
		var m map[string]any
		if json.Unmarshal(data, &m) == nil && match(m) {
			return m, true
		}
	}
	return nil, false
}

// readBinary 在超时内读取一个二进制帧。
func readBinary(c *websocket.Conn, timeout time.Duration) ([]byte, bool) {
	_ = c.SetReadDeadline(time.Now().Add(timeout))
	for {
		mt, data, err := c.ReadMessage()
		if err != nil {
			return nil, false
		}
		if mt == websocket.BinaryMessage {
			return data, true
		}
	}
}

func main() {
	server := flag.String("server", "127.0.0.1:9091", "服务端 host:port")
	flag.Parse()
	base := "ws://" + *server

	fmt.Println("== AutoGo 云控 端到端验证 ==")

	// 1) Agent 拨入并注册
	agent, _, err := websocket.DefaultDialer.Dial(base+"/agent", nil)
	if err != nil {
		fmt.Println("无法连接 /agent:", err)
		os.Exit(1)
	}
	defer agent.Close()
	_ = agent.WriteJSON(map[string]any{
		"type": "register", "deviceId": deviceID, "name": "模拟设备",
		"model": "Mock", "w": 1080, "h": 1920,
	})
	time.Sleep(300 * time.Millisecond) // 让服务端处理注册

	// 2) Client 接入,应在设备列表里看到 MOCK-1
	client, _, err := websocket.DefaultDialer.Dial(base+"/client", nil)
	if err != nil {
		fmt.Println("无法连接 /client:", err)
		os.Exit(1)
	}
	defer client.Close()

	_, ok := readUntilText(client, 3*time.Second, func(m map[string]any) bool {
		if m["type"] != "devices" {
			return false
		}
		devs, _ := m["devices"].([]any)
		for _, d := range devs {
			if dm, _ := d.(map[string]any); dm != nil && dm["id"] == deviceID {
				return true
			}
		}
		return false
	})
	check("注册后设备出现在 Client 的设备列表", ok, "3s 内未收到含 MOCK-1 的 devices 消息")

	// 3) Client 订阅 -> Agent 应收到 video_start
	_ = client.WriteJSON(map[string]any{"type": "subscribe", "deviceId": deviceID})
	_, ok = readUntilText(agent, 3*time.Second, func(m map[string]any) bool {
		return m["type"] == "cmd" && m["cmd"] == "video_start"
	})
	check("订阅触发 Agent 收到 video_start", ok, "3s 内未收到 video_start")

	// 4) Client 下发 touch -> Agent 应收到对应命令
	_ = client.WriteJSON(map[string]any{
		"type": "cmd", "deviceId": deviceID,
		"cmd": map[string]any{"cmd": "touch", "x": 0.5, "y": 0.5, "action": 0},
	})
	msg, ok := readUntilText(agent, 3*time.Second, func(m map[string]any) bool {
		return m["type"] == "cmd" && m["cmd"] == "touch"
	})
	xyOK := ok && msg["x"] == 0.5 && msg["y"] == 0.5
	check("命令路由:touch 正确送达 Agent", xyOK, fmt.Sprintf("收到=%v", msg))

	// 5) Agent 上报缩略图 -> Client 应收到 [0x01][idLen][MOCK-1][payload]
	payload := []byte("FAKE-JPEG-BYTES")
	agentFrame := append([]byte{0x01}, payload...)
	_ = agent.WriteMessage(websocket.BinaryMessage, agentFrame)
	frame, ok := readBinary(client, 3*time.Second)
	relayOK := false
	if ok && len(frame) >= 2 && frame[0] == 0x01 {
		idLen := int(frame[1])
		if len(frame) >= 2+idLen {
			gotID := string(frame[2 : 2+idLen])
			gotPayload := frame[2+idLen:]
			relayOK = gotID == deviceID && bytes.Equal(gotPayload, payload)
		}
	}
	check("缩略图中转:Client 收到带 deviceId 的帧且负载一致", relayOK, fmt.Sprintf("frame=%v", frame))

	// 6) 视频帧中转:Agent 推 [0x00] -> Client 应收到 [0x00][id][payload]
	vpayload := []byte("H264-NAL")
	_ = agent.WriteMessage(websocket.BinaryMessage, append([]byte{0x00}, vpayload...))
	vframe, ok := readBinary(client, 3*time.Second)
	videoOK := ok && len(vframe) >= 2 && vframe[0] == 0x00 &&
		string(vframe[2:2+int(vframe[1])]) == deviceID &&
		bytes.Equal(vframe[2+int(vframe[1]):], vpayload)
	check("视频帧中转:仅订阅者收到 [0x00] 帧", videoOK, fmt.Sprintf("frame=%v", vframe))

	// 7) Client 退订 -> Agent 应收到 video_stop
	_ = client.WriteJSON(map[string]any{"type": "unsubscribe", "deviceId": deviceID})
	_, ok = readUntilText(agent, 3*time.Second, func(m map[string]any) bool {
		return m["type"] == "cmd" && m["cmd"] == "video_stop"
	})
	check("退订触发 Agent 收到 video_stop", ok, "3s 内未收到 video_stop")

	fmt.Printf("\n结果: %d 通过, %d 失败\n", pass, fail)
	if fail > 0 {
		os.Exit(1)
	}
}
