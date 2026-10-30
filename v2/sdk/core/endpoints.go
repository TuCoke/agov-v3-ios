package core

import (
	"net"
	"net/url"
	"strings"
)

// 端点分类:adb / lan / wan。控制台的「切到 ADB / 切到 WiFi / 切到公网」靠它挑端点。
//
// 【为什么单独抽出来】原来这套判定写在 main.go 里,而 switch_conn 命令处理器在
// commands 包 —— 于是命令那边【无法在断连之前先看一眼目标是否存在】,只能无脑
// 断开连接、把意向丢给重连循环。后果就是"切了个不存在的方式,连接白丢了,
// 最后落到别的端点上"(见 SwitchPossible)。
//
// 【判定口径必须和服务端一致】服务端 hub.classifyConn 是按 IP 分的:
// 回环→adb、私网/链路本地→lan、其余→wan。控制台上那个 🔌 徽标显示的就是它。
// agent 这边如果口径不同,就会出现"点了切到 WiFi、徽标显示公网"这种自相矛盾的状态。
//
// 【这里原来的 bug】老代码是:
//
//	case "lan", "wan", "ip", "wifi": return !loop
//
// 也就是把 lan 和 wan 当成了【同一件事】—— 只要不是 127.0.0.1 都算命中。
// 于是「切到 WiFi」会命中 wss://frpc.api-y.cn(公网),而端点表里公网通常排在前面,
// 结果是:点"切到 WiFi",实际连到公网。如果你正对着本地服务端的控制台,
// 设备就这么从你眼前消失了,而界面只会一直转"连接中"。
func MatchVia(ep, via string) bool {
	host := hostOf(ep)
	if host == "" {
		return false
	}
	lower := strings.ToLower(host)
	loop := lower == "localhost" || lower == "::1"
	ip := net.ParseIP(host)
	if ip != nil && ip.IsLoopback() {
		loop = true
	}
	// 域名(frpc.api-y.cn)ParseIP 失败 → 既不是回环也不是私网 → 归 wan,和服务端一致。
	priv := ip != nil && (ip.IsPrivate() || ip.IsLinkLocalUnicast())

	switch via {
	case "adb":
		return loop
	case "lan", "wifi", "ip":
		return priv
	case "wan", "public", "frp":
		return !loop && !priv
	default: // auto 等:不重排
		return false
	}
}

// hostOf 从 ws://host:port/path 里取主机名。解析不了就退回原串里的粗切,
// 免得一个畸形端点让整个重排失效。
func hostOf(ep string) string {
	if u, err := url.Parse(ep); err == nil && u.Host != "" {
		return u.Hostname()
	}
	s := ep
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?"); i >= 0 {
		s = s[:i]
	}
	if h, _, err := net.SplitHostPort(s); err == nil {
		return h
	}
	return s
}

// 这里【故意没有 ReorderPrefer】。
//
// 曾经有:切换时把"命中的端点"提到端点表最前面。它的问题是把一次性的用户意图
// 写进了一张长期存在的表,而且会累积 —— 切过 WiFi 再切公网,公网掉线就跑回 WiFi。
// 现在的做法是:kind → 一个具体地址(SwitchPossible 的返回值),
// 重连循环只连它;记住选择用一个变量、每轮临时拼到最前,不动那张表(见 main.go 的 chosen)。
// 切两次和切一次的行为因此完全一样。

// EndpointsSnapshot 由 main 注入,返回当前这一轮的端点列表(含学到的 LAN 端点)。
// switch_conn 靠它在断连之前判断"要切的那种方式到底有没有端点"。
var EndpointsSnapshot func() []string

// SwitchPossible 判断能不能切到某种连接方式:返回 (可以吗, 命中的端点)。
//
// 【为什么必须先判断再断连】switch_conn 的实现是"断开当前连接 + 留下意向,
// 由重连循环去重排"。目标不存在时,重排等于没做,而连接已经断了 ——
// 重连循环只能顺着原列表往下试,于是【落到别的端点上】:
// 你在本地控制台点"切到 WiFi",设备可能连去了公网,从你眼前消失,界面一直转圈。
// 真实场景就撞上过:手机在 192.168.10.x、电脑在 192.168.1.3,两个网段,
// LAN 根本连不通 —— 这种情况下正确的行为是【拒绝切换、保持现状】,并说清原因。
func SwitchPossible(via string) (bool, []string) {
	// 直接给了地址(切到公网会下发完整 URL)→ 一定可行,加到最前就是了。
	if strings.HasPrefix(via, "ws://") || strings.HasPrefix(via, "wss://") {
		return true, []string{via}
	}
	if via == "" || via == "auto" {
		return true, nil // auto 不重排,也就不可能失败
	}
	if EndpointsSnapshot == nil {
		return true, nil // 没注入(单测等):别拦
	}
	var hit []string
	for _, ep := range EndpointsSnapshot() {
		if MatchVia(ep, via) {
			hit = append(hit, ep)
		}
	}
	return len(hit) > 0, hit
}
