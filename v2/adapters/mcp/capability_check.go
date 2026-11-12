package mcp

import (
	"autogov1/v2/adapters/agentws"
	proto "autogov1/v2/protocol"
	"context"
	"fmt"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"slices"
)

// 工具语义共享，支持范围按目标设备清单判断；不更改安卓既有调用路径。
var iosToolCommands = map[string]string{
	"list_apps": "app_list", "launch_app": "open_app", "stop_app": "app_stop", "ui_tap": "ui_click", "tap_element": "tap", "long_press_element": "long_press", "read_file": "file_read", "write_file": "file_write", "append_file": "file_append", "list_dir": "file_list", "delete_file": "file_delete", "copy_file": "file_copy", "move_file": "file_move", "download_file": "download", "reboot_device": "reboot",
}

func toolCommand(name string) string {
	if c, ok := iosToolCommands[name]; ok {
		return c
	}
	return name
}
func deviceSummary(ctx context.Context, h *hub.Hub, id string) (proto.DeviceInfo, bool) {
	if h == nil {
		return proto.DeviceInfo{}, false
	}
	for _, d := range h.Snapshot(tenantFromCtx(ctx)) {
		if d.ID == id {
			return d, true
		}
	}
	return proto.DeviceInfo{}, false
}
func iosCapabilityError(d proto.DeviceInfo, tool string, key int) error {
	if d.Platform != "ios" {
		return nil
	}
	if tool == "press_key" && key == 4 {
		return fmt.Errorf("iOS 没有全局返回键，请点击页面返回按钮或使用应用支持的返回手势")
	}
	command := toolCommand(tool)
	if tool == "press_key" {
		command = "key"
	}
	if tool == "input_text" {
		command = "text"
	}
	if !slices.Contains(d.Commands, command) {
		return fmt.Errorf("当前 iOS Agent 不支持工具 %s（需要命令 %s），未执行；请核对设备能力或升级 Agent", tool, command)
	}
	return nil
}

// 必须在授权之后、取得控制权之前检查：不能泄露别人的设备，也不为空操作抢锁。
func capabilityMiddleware(h *hub.Hub) mcpserver.ToolHandlerMiddleware {
	return func(next mcpserver.ToolHandlerFunc) mcpserver.ToolHandlerFunc {
		return func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := r.GetString("device_id", "")
			if id != "" {
				if d, ok := deviceSummary(ctx, h, id); ok {
					if e := iosCapabilityError(d, r.Params.Name, r.GetInt("key", 0)); e != nil {
						return mcp.NewToolResultError(e.Error()), nil
					}
				}
			}
			return next(ctx, r)
		}
	}
}
