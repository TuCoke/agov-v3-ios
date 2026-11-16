package brain

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
	"testing"
)

type textOnlyProbe struct{ calls []string }

func (p *textOnlyProbe) Call(_ context.Context, name string, _ map[string]any) (*mcp.CallToolResult, error) {
	p.calls = append(p.calls, name)
	return mcp.NewToolResultText("页面"), nil
}
func TestDeviceInferencePerceptionNeverRequestsScreenshot(t *testing.T) {
	p := &textOnlyProbe{}
	b := NewTextOnlyLocalBridge(context.Background(), p)
	obs, err := b.Perceive(context.Background(), "phone")
	if err != nil || len(obs.JPEG) > 0 {
		t.Fatal("后端获得了 AI 图片")
	}
	for _, name := range p.calls {
		if name == "screenshot" {
			t.Fatal("调用了截图工具")
		}
	}
	if len(p.calls) != 3 {
		t.Fatalf("文字观察丢失: %v", p.calls)
	}
}
