// aitask 触发一次大模型多步执行,并实时打印过程日志 + 最终结果。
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
	goal := flag.String("goal", "打开浏览器搜索今天天气", "自然语言目标")
	wait := flag.Int("wait", 100, "最多等待秒数")
	flag.Parse()

	c, _, err := websocket.DefaultDialer.Dial("ws://"+*server+"/client", nil)
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}
	defer c.Close()
	time.Sleep(300 * time.Millisecond)
	_ = c.WriteJSON(map[string]any{"type": "agent", "deviceId": *dev, "instruction": *goal})
	fmt.Printf("已下发 AI 目标: %q\n", *goal)

	deadline := time.Now().Add(time.Duration(*wait) * time.Second)
	for time.Now().Before(deadline) {
		_ = c.SetReadDeadline(deadline)
		_, data, err := c.ReadMessage()
		if err != nil {
			break
		}
		var m map[string]any
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		switch m["type"] {
		case "log":
			if e, ok := m["log"].(map[string]any); ok && e["deviceId"] == *dev {
				fmt.Printf("  %v [%v] %v\n", e["time"], e["level"], e["text"])
			}
		case "agent_result":
			fmt.Printf(">>> 结果: ok=%v %v\n", m["ok"], m["msg"])
			return
		}
	}
	fmt.Println("(超时结束)")
}
