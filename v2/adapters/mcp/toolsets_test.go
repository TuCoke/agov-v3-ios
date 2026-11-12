package mcp

import (
	"encoding/json"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"testing"
)

// 分组错了不会报错,只会让工具悄悄消失 —— ui_dump 就这么静默失踪过一阵子
// (它在 ui 组,而 brain 用的 agent 预设没带 ui,每步取控件树都在无声失败)。
// 所以这里把 brain 实际拿到的那一份钉死。
func TestAgentPresetContents(t *testing.T) {
	want := wantedGroups("agent")

	// 编排器每步自己调的感知工具,少一个就是一处静默失效
	for _, n := range []string{"screenshot", "ui_dump", "observe", "current_app"} {
		if !allowTool(n, want) {
			t.Errorf("agent 预设缺少感知工具 %q —— 编排器调它会静默失败", n)
		}
	}
	// 文本动作协议会映射到的执行工具,缺一个就是一类动作彻底做不了
	for _, n := range []string{
		"launch_app", "tap_element", "long_press_element", "input_text",
		"press_key", "swipe", "find_text", "open_url",
	} {
		if !allowTool(n, want) {
			t.Errorf("agent 预设缺少动作工具 %q", n)
		}
	}
	// 低频工具必须挡在外面,否则又回到工具过载
	for _, n := range []string{"reboot_device", "kv_put", "http_post", "write_file", "yolo", "install_app"} {
		if allowTool(n, want) {
			t.Errorf("agent 预设不该包含低频工具 %q —— 它会稀释决策时的注意力", n)
		}
	}

	// act 组 = 编排器执行动作时会用到的工具全集。
	// 注意模型【看不到】这些:决策走文本动作协议,模型给的是动作名(Tap/Launch/…),
	// 由 brain 的 actproto 映射过来。这里守的是"映射目标一个都不能缺"。
	// 12 = 人类粒度的 10 个动作 + ime_on/ime_off。
	// 后两个不是模型选的,是编排器在任务首尾自己调的会话开关,但【必须在组里】——
	// 不在的话 brain 走 ?tools=agent 调它会 tool not found,输入就退回粘贴,
	// 而自绘/WebView 输入框根本不接受粘贴(闲鱼描述框实测被 refused)。
	if got := len(toolGroups["act"]); got != 12 {
		t.Errorf("act 组有 %d 个工具,期望 12 个 —— 动作协议的映射目标变了就要同步这里", got)
	}
	// 两套协议的点击落点都必须在组里:通用模型点编号(tap_element),
	// autoglm-phone 点坐标(tap)。少任何一个,对应模型跑到第一次点击就死。
	for _, n := range []string{"tap", "tap_element", "long_press", "long_press_element"} {
		if !allowTool(n, want) {
			t.Errorf("agent 预设缺少 %q —— 动作协议映射得到它,缺了会报 tool not found", n)
		}
	}
}

// 一个工具可以同时属于多个组;按单组反查 + map 随机遍历顺序,启用集会随进程启动漂移。
func TestAllowToolMultiGroup(t *testing.T) {
	// observe 同时在 core 和 sense,两边单独选中都必须能取到
	for _, g := range []string{"core", "sense"} {
		if !allowTool("observe", map[string]bool{g: true}) {
			t.Errorf("只选 %q 时 observe 应被启用", g)
		}
	}
	if allowTool("observe", map[string]bool{"device": true}) {
		t.Error("只选 device 时不该启用 observe")
	}
	// 没登记的工具兜底进 device,不会凭空消失
	if !allowTool("brand_new_unlisted_tool", map[string]bool{"device": true}) {
		t.Error("未登记工具应兜底归入 device")
	}
	if allowTool("brand_new_unlisted_tool", map[string]bool{"act": true}) {
		t.Error("未登记工具不该混进精简集")
	}
}

// full 必须真的是全量 —— 新增分组时忘了加进 full,外部宿主就会突然少工具。
func TestFullPresetCoversEveryGroup(t *testing.T) {
	want := wantedGroups("full")
	for g := range toolGroups {
		if !want[g] {
			t.Errorf("full 预设漏了分组 %q", g)
		}
	}
}

// 列工具是外部客户端接入的第一步，任一 schema 无法编码都会让整个列表失败。
func TestAllRegisteredToolSchemasSerialize(t *testing.T) {
	count := 0
	registerTools(func(tool mcp.Tool, _ mcpserver.ToolHandlerFunc) {
		count++
		if _, err := json.Marshal(tool); err != nil {
			t.Errorf("工具 %s 无法发布: %v", tool.Name, err)
		}
	}, nil, wantedGroups("full"))
	if count == 0 {
		t.Fatal("全量工具意外为空")
	}
}
