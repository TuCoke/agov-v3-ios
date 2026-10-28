package mcp

import (
	"context"
	"testing"
	"time"

	"autogov1/v2/adapters/agentws"
	"github.com/mark3labs/mcp-go/mcp"
)

func TestWriteToolCannotInterleaveWithFlowButObservationCan(t *testing.T) {
	h := hub.New()
	defer h.Close()
	_, release, err := h.Controls.Acquire(context.Background(), "phone", "a", "flow", "flow")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	calls := 0
	next := controlMiddleware(h)(func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		calls++
		return mcp.NewToolResultText("ok"), nil
	})
	var request mcp.CallToolRequest
	request.Params.Name = "tap"
	request.Params.Arguments = map[string]any{"device_id": "phone"}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	result, err := next(ctx, request)
	if err != nil || !result.IsError || calls != 0 {
		t.Fatal("设备写工具绕过控制会话", result, err)
	}
	request.Params.Name = "screenshot"
	result, err = next(context.Background(), request)
	if err != nil || result.IsError || calls != 1 {
		t.Fatal("观察工具被控制权阻塞", result, err)
	}
}
