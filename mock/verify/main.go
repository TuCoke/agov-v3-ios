// verify 连到 /client,对真实设备订阅视频并发一个安全按键,验证整条链路。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	server := flag.String("server", "127.0.0.1:9091", "服务端 host:port")
	dev := flag.String("dev", "", "目标设备ID(留空取第一台)")
	flag.Parse()

	c, _, err := websocket.DefaultDialer.Dial("ws://"+*server+"/client", nil)
	if err != nil {
		fmt.Println("连接 /client 失败:", err)
		os.Exit(1)
	}
	defer c.Close()

	// 1) 读设备列表
	deadline := time.Now().Add(4 * time.Second)
	target := *dev
	for time.Now().Before(deadline) {
		_ = c.SetReadDeadline(deadline)
		mt, data, err := c.ReadMessage()
		if err != nil {
			break
		}
		if mt != websocket.TextMessage {
			continue
		}
		var m map[string]any
		if json.Unmarshal(data, &m) != nil || m["type"] != "devices" {
			continue
		}
		devs, _ := m["devices"].([]any)
		fmt.Printf("设备列表: %d 台\n", len(devs))
		for _, d := range devs {
			dm := d.(map[string]any)
			fmt.Printf("  - %v  %vx%v  battery=%v\n", dm["id"], dm["w"], dm["h"], dm["battery"])
			if target == "" {
				target = fmt.Sprint(dm["id"])
			}
		}
		if len(devs) > 0 {
			break
		}
	}
	if target == "" {
		fmt.Println("❌ 没有在线设备")
		os.Exit(1)
	}
	fmt.Println("目标设备:", target)

	// 2) 订阅视频
	_ = c.WriteJSON(map[string]any{"type": "subscribe", "deviceId": target})
	fmt.Println("已订阅,采集 6 秒视频帧…")

	var videoMsgs, videoBytes, thumbs int
	var sawSPS, sawIDR bool
	end := time.Now().Add(6 * time.Second)
	for time.Now().Before(end) {
		_ = c.SetReadDeadline(end)
		mt, data, err := c.ReadMessage()
		if err != nil {
			break
		}
		if mt != websocket.BinaryMessage || len(data) < 2 {
			continue
		}
		typ := data[0]
		idLen := int(data[1])
		payload := data[2+idLen:]
		if typ == 0x00 {
			videoMsgs++
			videoBytes += len(payload)
			for _, nal := range splitNAL(payload) {
				switch nal & 0x1f {
				case 7:
					sawSPS = true
				case 5:
					sawIDR = true
				}
			}
		} else if typ == 0x01 {
			thumbs++
		}
	}

	// 3) 发一个安全按键 HOME(keyevent 3),验证注入链路
	_ = c.WriteJSON(map[string]any{"type": "cmd", "deviceId": target,
		"cmd": map[string]any{"cmd": "key", "key": 3}})
	fmt.Println("已发送 HOME 键(keyevent 3)")

	time.Sleep(500 * time.Millisecond)
	_ = c.WriteJSON(map[string]any{"type": "unsubscribe", "deviceId": target})

	fmt.Println("\n===== 结果 =====")
	fmt.Printf("视频消息: %d 条, 合计 %.1f KB\n", videoMsgs, float64(videoBytes)/1024)
	fmt.Printf("含 SPS: %v, 含关键帧 IDR: %v\n", sawSPS, sawIDR)
	fmt.Printf("缩略图消息: %d 条\n", thumbs)
	if videoMsgs > 0 && sawSPS && sawIDR {
		fmt.Println("✅ 投屏链路 OK(H.264 帧+SPS+关键帧已到达)")
	} else {
		fmt.Println("⚠️ 未收到完整视频帧,检查 adbagent 日志")
	}
}

// splitNAL 返回每个 NAL 的首字节(类型判断用)。
func splitNAL(d []byte) []byte {
	var heads []byte
	i := 0
	for i+3 < len(d) {
		sc := 0
		if d[i] == 0 && d[i+1] == 0 && d[i+2] == 1 {
			sc = 3
		} else if i+4 < len(d) && d[i] == 0 && d[i+1] == 0 && d[i+2] == 0 && d[i+3] == 1 {
			sc = 4
		}
		if sc == 0 {
			i++
			continue
		}
		if i+sc < len(d) {
			heads = append(heads, d[i+sc])
		}
		i += sc
	}
	return heads
}
