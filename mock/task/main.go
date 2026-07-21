// task 触发一次「图片识别→点击」任务,验证自动化闭环。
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
	ins := flag.String("ins", "点击设置", "指令")
	rec := flag.String("rec", "", "识别器 stub|llm(留空默认)")
	flag.Parse()

	c, _, err := websocket.DefaultDialer.Dial("ws://"+*server+"/client", nil)
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}
	defer c.Close()
	time.Sleep(300 * time.Millisecond)

	_ = c.WriteJSON(map[string]any{
		"type": "task", "deviceId": *dev, "instruction": *ins, "recognizer": *rec, "tap": true,
	})
	fmt.Printf("已发任务: %q\n", *ins)

	deadline := time.Now().Add(12 * time.Second)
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
		if m["type"] == "task_result" {
			fmt.Printf("结果: ok=%v msg=%v x=%v y=%v\n", m["ok"], m["msg"], m["x"], m["y"])
			return
		}
	}
	fmt.Println("超时未收到 task_result")
}
