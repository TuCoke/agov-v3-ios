// Package discovery 服务端 UDP 自动发现应答:agent 广播"服务端在哪?",
// 这里回复自己的 WS 端口;agent 用回复来源 IP + 该端口连 WS。零 IP 配置。
package discovery

import (
	"log"
	"net"
	"strconv"
)

const (
	magic       = "AUTOGO_V2_DISCOVER"
	replyPrefix = "AUTOGO_V2_SERVER "
)

// Serve 在 UDP discoveryPort 上监听发现请求,收到就回复 WS 端口。阻塞运行,建议 go 起。
func Serve(discoveryPort, wsPort int) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: discoveryPort})
	if err != nil {
		log.Printf("[discovery] UDP 监听 :%d 失败: %v", discoveryPort, err)
		return
	}
	log.Printf("[discovery] UDP 自动发现服务: :%d(回复 WS 端口 %d)", discoveryPort, wsPort)
	reply := []byte(replyPrefix + strconv.Itoa(wsPort))
	buf := make([]byte, 256)
	for {
		n, src, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		if string(buf[:n]) == magic {
			_, _ = conn.WriteToUDP(reply, src)
		}
	}
}
