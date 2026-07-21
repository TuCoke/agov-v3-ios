// thumb 从 /client 接收一张缩略图([0x01])并保存,验证截图管道。
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	server := flag.String("server", "127.0.0.1:9091", "host:port")
	outFile := flag.String("out", "shot.jpg", "保存路径")
	flag.Parse()

	c, _, err := websocket.DefaultDialer.Dial("ws://"+*server+"/client", nil)
	if err != nil {
		fmt.Println("连接失败:", err)
		os.Exit(1)
	}
	defer c.Close()

	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		_ = c.SetReadDeadline(deadline)
		mt, data, err := c.ReadMessage()
		if err != nil {
			break
		}
		if mt != websocket.BinaryMessage || len(data) < 2 || data[0] != 0x01 {
			continue
		}
		idLen := int(data[1])
		id := string(data[2 : 2+idLen])
		payload := data[2+idLen:]
		if err := os.WriteFile(*outFile, payload, 0644); err != nil {
			fmt.Println("保存失败:", err)
			os.Exit(1)
		}
		fmt.Printf("✅ 收到 %s 的截图,%d 字节,已存 %s\n", id, len(payload), *outFile)
		return
	}
	fmt.Println("⚠️ 8秒内没收到缩略图(可能有客户端在看视频,agent 暂停了缩略图)")
}
