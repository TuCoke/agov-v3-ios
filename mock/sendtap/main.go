// sendtap 经服务端给设备发一条命令(tap/swipe/key),验证注入。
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
	cmd := flag.String("cmd", "tap", "tap|swipe|key")
	x := flag.Float64("x", 0.5, "x 归一化")
	y := flag.Float64("y", 0.5, "y 归一化")
	x2 := flag.Float64("x2", 0.5, "swipe 终点 x")
	y2 := flag.Float64("y2", 0.2, "swipe 终点 y")
	dur := flag.Int("dur", 300, "swipe 时长 ms")
	key := flag.Int("key", 3, "keyevent")
	flag.Parse()

	c, _, err := websocket.DefaultDialer.Dial("ws://"+*server+"/client", nil)
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}
	defer c.Close()
	time.Sleep(300 * time.Millisecond) // 等设备列表

	payload := map[string]any{"cmd": *cmd, "x": *x, "y": *y, "x2": *x2, "y2": *y2, "dur": *dur, "key": *key}
	msg := map[string]any{"type": "cmd", "deviceId": *dev, "cmd": payload}
	if err := c.WriteJSON(msg); err != nil {
		fmt.Println("发送失败:", err)
		return
	}
	fmt.Printf("已发送 %s %+v\n", *cmd, payload)
	time.Sleep(500 * time.Millisecond)
}
