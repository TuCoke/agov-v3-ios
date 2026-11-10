// 这份文件补齐 AutoGo iOS 的 ime 公开 API（3 个函数）。
//
// 命名冲突处理：我们原有的 ime.InputText 带 context 与 error，为了与 AutoGo
// 完全同名，它被改名为 InputTextContext（见 ime.go）；这里提供 AutoGo 形状的
// InputText(text string)、GetClipText、SetClipText。
package ime

import (
	"context"
	"time"

	"autogov1/v2/sdk/ios/internal/bridge"
)

// InputText 输入一段文本（阻塞到打完为止；失败静默，与 AutoGo 一致）。
func InputText(text string) {
	if text == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_ = InputTextContext(ctx, text)
}

// GetClipText 读系统剪贴板；失败返回空串。
func GetClipText() string {
	var out struct {
		Text string `json:"text"`
	}
	if !bridge.Do("device.clipget", nil, &out) {
		return ""
	}
	return out.Text
}

// SetClipText 写系统剪贴板。
func SetClipText(text string) bool {
	return bridge.Do("device.clipset", map[string]any{"text": text}, nil)
}
