// 一次性命令发送器:连 /client,给指定设备发一条 cmd(可带坐标/按键)。
package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	server := flag.String("server", "127.0.0.1:9091", "host:port")
	dev := flag.String("dev", "", "deviceId")
	cmd := flag.String("cmd", "wake", "命令名: tap|touch|swipe|key|text|wake|sleep|video_start|...")
	x := flag.Float64("x", 0, "归一化 x")
	y := flag.Float64("y", 0, "归一化 y")
	action := flag.Int("action", 0, "touch: 0=down 1=up 2=move")
	key := flag.Int("key", 0, "keyevent 键码")
	flag.Parse()

	c, _, err := websocket.DefaultDialer.Dial("ws://"+*server+"/client", nil)
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}
	defer c.Close()
	time.Sleep(300 * time.Millisecond)
	payload := map[string]any{"cmd": *cmd, "x": *x, "y": *y, "action": *action, "key": *key}
	_ = c.WriteJSON(map[string]any{"type": "cmd", "deviceId": *dev, "cmd": payload})
	fmt.Printf("已发送 %+v 给 %s\n", payload, *dev)
	time.Sleep(600 * time.Millisecond)
}
