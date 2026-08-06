package main

// dev.go —— 给业务作者用的"人话遥控器"。
// 目的:小白只写 d.打开App("小红书") / d.点文字("发布"),不用碰 ctx、工具名字符串、参数 map。
// 所有 MCP 细节(device_id 自动补、工具名、参数拼装、结果解析)都藏在本文件的 do() 里。
// 注意:底层仍只经 MCP 调框架通用能力 —— 依然不污染框架。这层"糖"住在业务侧。

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

type args = map[string]any

// Dev 是一台设备的遥控器。一行 Connect 拿到它,之后全是"人话"方法。
type Dev struct {
	ctx context.Context
	cli *client.Client
	id  string
	流程  *[]动作 // 非 nil = 正在录制;每个人话方法执行时把自己记进来(见 flow.go)
}

// 记 录制中则把动作追加进流程缓冲;没在录制则什么都不做(回放/普通调用零开销)。
func (d *Dev) 记(a 动作) {
	if d.流程 != nil {
		*d.流程 = append(*d.流程, a)
	}
}

// Connect 连上框架(默认本机 MCP)并选定一台设备。出错直接退出(小白不用处理错误)。
func Connect(deviceID string) *Dev {
	const url = "http://127.0.0.1:9091/mcp"
	ctx := context.Background()
	cli, err := client.NewStreamableHttpClient(url)
	if err != nil {
		log.Fatal("连 MCP 失败:", err)
	}
	if err := cli.Start(ctx); err != nil {
		log.Fatal("启动 MCP 客户端失败:", err)
	}
	req := mcp.InitializeRequest{}
	req.Params.ProtocolVersion = "2024-11-05"
	req.Params.ClientInfo = mcp.Implementation{Name: "biz", Version: "0.1"}
	if _, err := cli.Initialize(ctx, req); err != nil {
		log.Fatal("MCP 握手失败:", err)
	}
	log.Printf("✓ 已连接设备 %s", deviceID)
	return &Dev{ctx: ctx, cli: cli, id: deviceID}
}

// ========== 业务作者只需要看下面这些"人话"方法(全中文,IDE 里 d. 一点就出) ==========

func (d *Dev) 打开App(名字 string) {
	d.记(动作{Do: "打开App", Val: 名字})
	d.do("launch_app", args{"name": 名字}, "打开 "+名字)
}
func (d *Dev) 点文字(文字 string) {
	d.记(动作{Do: "点文字", Val: 文字})
	d.do("ui_tap", args{"by": "text", "val": 文字}, "点【"+文字+"】")
}
func (d *Dev) 输入(文本 string) {
	d.记(动作{Do: "输入", Val: 文本})
	d.do("input_text", args{"text": 文本}, "输入:"+文本)
}

// 输入中文 中文/emoji 走"设剪贴板→ACTION_PASTE 粘贴到焦点框"(input text 只认 ASCII,打不了中文)。
// 录成单个动作;内部 set_clipboard/ui_paste 不单独记。调用前需先聚焦目标输入框。
func (d *Dev) 输入中文(文本 string) {
	d.记(动作{Do: "输入中文", Val: 文本})
	d.do("set_clipboard", args{"text": 文本}, "设剪贴板")
	time.Sleep(400 * time.Millisecond)
	d.do("ui_paste", args{}, "粘贴")
}

// 设剪贴板/粘贴:未录制的低层工具(需要单独用时)。
func (d *Dev) 设剪贴板(文本 string) { d.do("set_clipboard", args{"text": 文本}, "设剪贴板") }
func (d *Dev) 粘贴()             { d.do("ui_paste", args{}, "粘贴") }
func (d *Dev) 点坐标(x, y float64) {
	d.记(动作{Do: "点坐标", X: x, Y: y})
	d.do("tap", args{"x": x, "y": y}, fmt.Sprintf("点(%.2f,%.2f)", x, y))
}
func (d *Dev) 滑动(x1, y1, x2, y2 float64) {
	d.记(动作{Do: "滑动坐标", X: x1, Y: y1, X2: x2, Y2: y2})
	d.do("swipe", args{"x": x1, "y": y1, "x2": x2, "y2": y2}, "滑动")
}
func (d *Dev) 返回() {
	d.记(动作{Do: "按键", Val: "back"})
	d.do("press_key", args{"key": 4}, "返回")
}
func (d *Dev) 主页() {
	d.记(动作{Do: "按键", Val: "home"})
	d.do("press_key", args{"key": 3}, "主页")
}
func (d *Dev) 等(秒 float64) {
	d.记(动作{Do: "等", Sec: 秒})
	time.Sleep(time.Duration(秒*1000) * time.Millisecond)
}

// 随机下滑 模拟真人:起止点抖动 + 随机时长 + 滑完随机停顿(看内容)。防机器识别、更像人手。
// 短视频(快手/抖音)向下滑 = 看下一条。
func (d *Dev) 随机下滑() {
	d.记(动作{Do: "随机下滑"}) // 录语义:回放时重新随机(每次手势都不同,更像真人)
	jit := func(base, amp float64) float64 { return base + (rand.Float64()*2-1)*amp }
	x1, y1 := jit(0.5, 0.08), jit(0.76, 0.05) // 起点靠下、横向轻微抖
	x2, y2 := jit(0.5, 0.08), jit(0.26, 0.05) // 终点靠上
	dur := 220 + rand.Intn(320)               // 220~540ms,快慢不一
	d.do("swipe", args{"x": x1, "y": y1, "x2": x2, "y2": y2, "dur": dur}, fmt.Sprintf("随机下滑(%dms)", dur))
	time.Sleep(time.Duration(700+rand.Intn(1600)) * time.Millisecond) // 停 0.7~2.3s
}

// 随机上滑 同理(回上一条/上翻)。
func (d *Dev) 随机上滑() {
	d.记(动作{Do: "随机上滑"})
	jit := func(base, amp float64) float64 { return base + (rand.Float64()*2-1)*amp }
	x1, y1 := jit(0.5, 0.08), jit(0.26, 0.05)
	x2, y2 := jit(0.5, 0.08), jit(0.76, 0.05)
	dur := 220 + rand.Intn(320)
	d.do("swipe", args{"x": x1, "y": y1, "x2": x2, "y2": y2, "dur": dur}, fmt.Sprintf("随机上滑(%dms)", dur))
	time.Sleep(time.Duration(700+rand.Intn(1600)) * time.Millisecond)
}

// 截图/找字/识别等"要拿结果"的,返回字符串:
func (d *Dev) 找字并点(文字 string) string {
	d.记(动作{Do: "找字点", Val: 文字})
	return d.do("find_text", args{"val": 文字, "tap": true}, "找字点【"+文字+"】")
}
func (d *Dev) 找字(文字 string) string { return d.do("find_text", args{"val": 文字, "tap": false}, "找字【"+文字+"】") }
func (d *Dev) 整屏识字() string        { return d.do("ocr", args{}, "整屏OCR") }
func (d *Dev) 目标检测() string        { return d.do("yolo", args{}, "YOLO检测") }
func (d *Dev) 找图(模板Base64 string) string {
	return d.do("find_image", args{"template": 模板Base64, "tap": false}, "找图")
}

// 文字块:OCR 一段文字 + 归一化中心坐标。
// ⚠️ 文字在 label 字段(服务端 OCR 复用 YOLO 框格式 {label,score,cx,cy,...}),不是 text!
type 文字块 struct {
	Text string  `json:"label"`
	CX   float64 `json:"cx"`
	CY   float64 `json:"cy"`
}

// 扫屏:整屏 OCR,返回所有文字块(静默,不打日志,给守卫循环用)。
func (d *Dev) 扫屏() []文字块 {
	out := d.rawCall("ocr", args{})
	var blks []文字块
	_ = json.Unmarshal([]byte(out), &blks)
	return blks
}

// 关弹窗:扫一次屏,见到关闭类按钮就点掉,返回是否点了。一次性(主流程某步前后可调)。
func (d *Dev) 关弹窗() bool {
	// ⚠️ 只收"明确是关闭插屏/广告/升级提示"的安全词;权限框(拒绝/允许)不碰,由业务显式决定。
	关闭词 := []string{"跳过", "我知道了", "知道了", "以后再说", "暂不升级", "暂不", "稍后再说", "稍后", "下次再说", "残忍拒绝"}
	for _, b := range d.扫屏() {
		for _, w := range 关闭词 {
			if strings.Contains(b.Text, w) {
				d.点坐标(b.CX, b.CY)
				log.Printf("🛡 关弹窗:点【%s】@(%.3f,%.3f)", b.Text, b.CX, b.CY)
				return true
			}
		}
	}
	return false
}

// 开弹窗守卫:后台常驻协程,每隔 interval 扫屏关弹窗(随时冒的广告/升级/活动都能兜)。返回停止函数。
// ⚠️ 只点安全关闭词;✕ 图标类(无文字)本版兜不住(需 find_image 模板或角点启发,后续);权限框不碰。
func (d *Dev) 开弹窗守卫(interval time.Duration) (停止 func()) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	done := make(chan struct{})
	go func() {
		log.Println("🛡 弹窗守卫已开启(后台)")
		for {
			select {
			case <-done:
				log.Println("🛡 弹窗守卫已停止")
				return
			default:
			}
			d.关弹窗()
			time.Sleep(interval)
		}
	}()
	return func() { close(done) }
}

// ========== 下面是"脏活",作者不用管:唯一碰 MCP 细节的地方 ==========

// rawCall 同 do 但不打日志(守卫循环高频调用,避免刷屏)。
func (d *Dev) rawCall(工具 string, a args) string {
	a["device_id"] = d.id
	req := mcp.CallToolRequest{}
	req.Params.Name = 工具
	req.Params.Arguments = a
	res, err := d.cli.CallTool(d.ctx, req)
	if err != nil {
		return ""
	}
	out := ""
	for _, c := range res.Content {
		if t, ok := c.(mcp.TextContent); ok {
			out += t.Text
		}
	}
	return out
}

func (d *Dev) do(工具 string, a args, 说明 string) string {
	a["device_id"] = d.id // 自动补设备,作者不用每次传
	req := mcp.CallToolRequest{}
	req.Params.Name = 工具
	req.Params.Arguments = a
	res, err := d.cli.CallTool(d.ctx, req)
	if err != nil {
		log.Printf("✗ %s 失败: %v", 说明, err)
		return ""
	}
	out := ""
	for _, c := range res.Content {
		if t, ok := c.(mcp.TextContent); ok {
			out += t.Text
		}
	}
	log.Printf("✓ %s → %s", 说明, out)
	return out
}
