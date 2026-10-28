// Package discovery agent 端 UDP 自动发现:局域网广播"服务端在哪?",
// 服务端应答自己的 WS 端口;agent 用【回复的来源 IP】+【端口】拼出 ws 地址。
// 这样 IP 不用配、换网也能自己找到——前提:与服务端同一局域网。
package discovery

import (
	"net"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	magic       = "AUTOGO_V2_DISCOVER"
	replyPrefix = "AUTOGO_V2_SERVER "
)

// Discover 向局域网广播发现请求,等待服务端应答。
// 成功返回 ws://<服务端IP>:<端口>/agent。timeout 内没应答返回 ok=false。
func Discover(port int, timeout time.Duration) (string, bool) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return "", false
	}
	defer conn.Close()

	// 允许发送广播(SO_BROADCAST);android/linux 需显式设置。
	if rc, e := conn.SyscallConn(); e == nil {
		_ = rc.Control(func(fd uintptr) {
			_ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1)
		})
	}

	bcast := &net.UDPAddr{IP: net.IPv4bcast, Port: port}
	if _, err := conn.WriteToUDP([]byte(magic), bcast); err != nil {
		return "", false
	}

	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	buf := make([]byte, 256)
	n, src, err := conn.ReadFromUDP(buf)
	if err != nil {
		return "", false
	}
	msg := string(buf[:n])
	if !strings.HasPrefix(msg, replyPrefix) {
		return "", false
	}
	wsPort := strings.TrimSpace(strings.TrimPrefix(msg, replyPrefix))
	if _, e := strconv.Atoi(wsPort); e != nil {
		return "", false
	}
	return "ws://" + src.IP.String() + ":" + wsPort + "/agent", true
}
