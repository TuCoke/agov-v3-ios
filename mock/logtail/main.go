// logtail 连上控制台通道,触发几个动作,打印服务端广播的后台日志(验证日志面板数据源)。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	server := flag.String("server", "127.0.0.1:9091", "host:port")
	dev := flag.String("dev", "", "deviceId")
	flag.Parse()

	c, _, err := websocket.DefaultDialer.Dial("ws://"+*server+"/client", nil)
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}
	defer c.Close()

	// 后台读并打印所有 log / logs
	go func() {
		for {
			_, data, err := c.ReadMessage()
			if err != nil {
				return
			}
			var m map[string]any
			if json.Unmarshal(data, &m) != nil {
				continue
			}
			switch m["type"] {
			case "logs":
				arr, _ := m["logs"].([]any)
				fmt.Printf("[补发历史] %d 条\n", len(arr))
			case "log":
				if e, ok := m["log"].(map[string]any); ok {
					fmt.Printf("  %v [%v] %v %v\n", e["time"], e["level"], e["deviceId"], e["text"])
				}
			}
		}
	}()

	time.Sleep(400 * time.Millisecond)
	// 触发:一个导航键(多任务)+ 一个 LLM 识别任务
	_ = c.WriteJSON(map[string]any{"type": "cmd", "deviceId": *dev, "cmd": map[string]any{"cmd": "key", "key": 187}})
	time.Sleep(600 * time.Millisecond)
	_ = c.WriteJSON(map[string]any{"type": "cmd", "deviceId": *dev, "cmd": map[string]any{"cmd": "key", "key": 3}})
	time.Sleep(600 * time.Millisecond)
	_ = c.WriteJSON(map[string]any{"type": "task", "deviceId": *dev, "instruction": "打开设置", "recognizer": "llm", "tap": true})

	time.Sleep(10 * time.Second)
	fmt.Println("== 结束 ==")
}
