// findtap 测试器:上传模板 PNG,发 findtap,等 findtap_result。
package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	server := flag.String("server", "127.0.0.1:9091", "host:port")
	dev := flag.String("dev", "", "deviceId")
	tpl := flag.String("tpl", "", "模板 PNG 路径")
	thresh := flag.Float64("thresh", 0.75, "阈值")
	flag.Parse()

	data, err := os.ReadFile(*tpl)
	if err != nil {
		fmt.Println("读模板失败:", err)
		return
	}
	b64 := base64.StdEncoding.EncodeToString(data)

	c, _, err := websocket.DefaultDialer.Dial("ws://"+*server+"/client", nil)
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}
	defer c.Close()
	time.Sleep(300 * time.Millisecond)
	_ = c.WriteJSON(map[string]any{"type": "findtap", "deviceId": *dev, "tpl": b64, "thresh": *thresh, "tap": true})
	fmt.Printf("已下发 findtap(模板 %d 字节)给 %s\n", len(data), *dev)

	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		_ = c.SetReadDeadline(deadline)
		_, msg, err := c.ReadMessage()
		if err != nil {
			break
		}
		var m map[string]any
		if json.Unmarshal(msg, &m) != nil {
			continue
		}
		if m["type"] == "findtap_result" {
			fmt.Printf("结果: ok=%v msg=%v score=%v\n", m["ok"], m["msg"], m["score"])
			return
		}
	}
	fmt.Println("超时未收到 findtap_result")
}
