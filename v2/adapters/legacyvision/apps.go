package automation

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/business/profiles"
	"autogov1/v2/protocol/compat"
)

// ResolvePackage 保留旧调用接口；静态应用映射由业务层管理。
func ResolvePackage(input string) (string, bool) { return profiles.ResolvePackage(input) }

// ResolveOnDevice 兼容没有请求上下文的旧入口。
func ResolveOnDevice(h *hub.Hub, deviceID, input string) (string, bool) {
	return ResolveOnDeviceContext(context.Background(), h, deviceID, input)
}

// ResolveOnDeviceContext 优先采用实际安装列表；成功查询后的歧义不得回退静态猜测。
func ResolveOnDeviceContext(ctx context.Context, h *hub.Hub, deviceID, input string) (string, bool) {
	value := strings.TrimSpace(input)
	if value == "" || ctx.Err() != nil {
		return "", false
	}
	isIOS := h != nil && h.DevicePlatform(deviceID) == "ios"
	if (isIOS && profiles.ValidIOSBundleID(value)) || (!isIOS && profiles.ValidPackage(value)) {
		return value, true
	}
	if h != nil && deviceID != "" {
		rep, err := h.QueryContext(ctx, deviceID, &proto.Cmd{Cmd: "app_list"}, 12*time.Second)
		if ctx.Err() != nil {
			return "", false
		}
		if err == nil && rep.OK {
			var apps []profiles.InstalledApp
			if json.Unmarshal(rep.Data, &apps) != nil {
				return "", false
			}
			if isIOS {
				return profiles.MatchIOSInstalled(value, apps)
			}
			return profiles.MatchInstalled(value, apps)
		}
	}
	if isIOS {
		return "", false
	}
	return profiles.ResolvePackage(value)
}
