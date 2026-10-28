package commands

import (
	"log"
	"strings"

	"autogov1/v2/agent/core"
)

// server_endpoints:服务端注册后下发它自己的局域网可达地址(逗号分隔的 ws:// URL)。
// agent 记下并持久化,拔 USB / 重启后重连循环会用它们连 LAN —— 免在 APK 写死服务端 IP(B 方案)。
func init() {
	core.Register("server_endpoints", func(ctx *core.Ctx, c core.Cmd) {
		var eps []string
		for _, e := range strings.Split(c.Text, ",") {
			if e = strings.TrimSpace(e); e != "" {
				eps = append(eps, e)
			}
		}
		if len(eps) == 0 {
			return
		}
		log.Printf("[conn] 服务端上报可达端点: %v", eps)
		core.AddLearnedEndpoints(eps)
	})
}
