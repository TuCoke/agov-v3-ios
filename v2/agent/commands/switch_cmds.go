package commands

import (
	"strings"

	"autogov1/v2/agent/core"
)

// switch_conn 命令:切换连接方式(控制台"切到 ADB/WiFi/公网")。
// c.Text = adb|lan|wan|auto,或直接一个 ws(s):// 地址(切到公网:把该地址下发过来)。
// 处理器只记下意向并断开当前连接,真正的端点重排/新增由 main 重连循环完成
// (见 main.go reorderPrefer / prependEndpoint)。URL 不转小写以免破坏大小写敏感的路径。
func init() {
	core.Register("switch_conn", func(ctx *core.Ctx, c core.Cmd) {
		via := strings.TrimSpace(c.Text)
		if via == "" {
			via = "auto"
		}
		// 【先看有没有可切的端点,再决定断不断】。
		//
		// switch_conn 的机制是"断开当前连接 + 留下意向,由重连循环重排端点"。
		// 目标方式没有对应端点时,重排等于没做,而连接【已经断了】—— 重连循环
		// 只能顺着原列表往下试,于是设备落到别的端点上:你在本地控制台点"切到 WiFi",
		// 它可能连去了公网,从你眼前消失,而界面只会一直转"连接中"。
		//
		// 真实场景撞过:手机在 192.168.10.x、电脑在 192.168.1.3,两个网段,
		// LAN 压根不通。这种情况下正确的行为是【保持现状 + 说清原因】,
		// 而不是先把好好的连接弄断。
		ok, hits := core.SwitchPossible(strings.ToLower(via))
		if !ok {
			opResult(ctx, c.ID, false, "切不过去:没有可用的"+viaName(via)+
				"端点(手机和服务端不在同一网段?公网地址没配?)—— 连接保持不变", nil)
			return
		}
		// 【kind → 具体地址在这里定死】。往下只传一个地址,重连循环"只连它"——
		// 而不是传一种偏好、让重连循环去重排那张长期端点表(那种做法会累积:
		// 切过 WiFi 再切公网,公网掉线会跑回 WiFi。见 core.switchCh 的注释)。
		target := via
		if len(hits) > 0 {
			target = hits[0]
		}
		// 【回执必须在断连之前发】RequestSwitch 会关掉当前连接,之后这条回执就发不出去了 ——
		// 控制台会看到"命令发了但没有任何回音",而那恰恰是最让人怀疑"是不是没生效"的状态。
		opResult(ctx, c.ID, true, "正在切到 "+viaName(via)+":"+target, nil)
		core.RequestSwitch(ctx, target)
	})
}

// viaName 把 adb/lan/wan 翻成控制台上那三个按钮的说法,回执里要让人对得上。
func viaName(via string) string {
	switch strings.ToLower(via) {
	case "adb":
		return "ADB(USB)"
	case "lan", "wifi", "ip":
		return "局域网(WiFi)"
	case "wan", "public", "frp":
		return "公网"
	}
	return via
}
