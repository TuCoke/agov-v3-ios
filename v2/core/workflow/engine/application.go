package flows

import (
	"context"
	"strings"
)

// ResolveApplication 由入口装配设备应用解析器，核心不导入旧视觉服务。
var ResolveApplication func(context.Context, string, string) (string, bool)

func resolveApplication(ctx context.Context, device, input string) (string, bool) {
	if ResolveApplication != nil {
		return ResolveApplication(ctx, device, input)
	}
	if strings.Contains(input, ".") {
		return input, true
	}
	return "", false
}
