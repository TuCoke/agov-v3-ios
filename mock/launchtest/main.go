package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	dev := flag.String("dev", "", "deviceId")
	app := flag.String("app", "设置", "应用名或包名")
	flag.Parse()
	c, _, err := websocket.DefaultDialer.Dial("ws://127.0.0.1:9091/client", nil)
	if err != nil { fmt.Println("连接失败:", err); return }
	defer c.Close()
	go func() {
		for {
			_, data, err := c.ReadMessage(); if err != nil { return }
			var m map[string]any
			if json.Unmarshal(data, &m) != nil { continue }
			if m["type"]=="log" {
				if e,ok:=m["log"].(map[string]any); ok && e["deviceId"]==*dev {
					fmt.Printf("  %v [%v] %v\n", e["time"], e["level"], e["text"])
				}
			}
		}
	}()
	time.Sleep(300*time.Millisecond)
	_ = c.WriteJSON(map[string]any{"type":"launch","deviceId":*dev,"app":*app})
	fmt.Printf("已发 launch: %q\n", *app)
	time.Sleep(4*time.Second)
}
