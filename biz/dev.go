package main

// dev.go —— 给业务作者用的"人话遥控器"。
// 目的:小白只写 d.打开App("小红书") / d.点文字("发布"),不用碰 ctx、工具名字符串、参数 map。
// 所有 MCP 细节(device_id 自动补、工具名、参数拼装、结果解析)都藏在本文件的 do() 里。
// 注意:底层仍只经 MCP 调框架通用能力 —— 依然不污染框架。这层"糖"住在业务侧。

import (
	"context"
	"fmt"
	"log"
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

func (d *Dev) 打开App(名字 string) { d.do("launch_app", args{"name": 名字}, "打开 "+名字) }
func (d *Dev) 点文字(文字 string)  { d.do("ui_tap", args{"by": "text", "val": 文字}, "点【"+文字+"】") }
func (d *Dev) 输入(文本 string)    { d.do("input_text", args{"text": 文本}, "输入:"+文本) }
func (d *Dev) 点坐标(x, y float64) { d.do("tap", args{"x": x, "y": y}, fmt.Sprintf("点(%.2f,%.2f)", x, y)) }
func (d *Dev) 滑动(x1, y1, x2, y2 float64) {
	d.do("swipe", args{"x": x1, "y": y1, "x2": x2, "y2": y2}, "滑动")
}
func (d *Dev) 返回()       { d.do("press_key", args{"key": 4}, "返回") }
func (d *Dev) 主页()       { d.do("press_key", args{"key": 3}, "主页") }
func (d *Dev) 等(秒 float64) { time.Sleep(time.Duration(秒*1000) * time.Millisecond) }

// 截图/找字/识别等"要拿结果"的,返回字符串:
func (d *Dev) 找字并点(文字 string) string {
	return d.do("find_text", args{"val": 文字, "tap": true}, "找字点【"+文字+"】")
}
func (d *Dev) 找字(文字 string) string { return d.do("find_text", args{"val": 文字, "tap": false}, "找字【"+文字+"】") }
func (d *Dev) 整屏识字() string        { return d.do("ocr", args{}, "整屏OCR") }
func (d *Dev) 目标检测() string        { return d.do("yolo", args{}, "YOLO检测") }
func (d *Dev) 找图(模板Base64 string) string {
	return d.do("find_image", args{"template": 模板Base64, "tap": false}, "找图")
}

// ========== 下面是"脏活",作者不用管:唯一碰 MCP 细节的地方 ==========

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
