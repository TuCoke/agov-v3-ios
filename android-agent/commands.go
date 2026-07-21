package main

import (
	"log"

	"github.com/Dasongzi1366/AutoGo/ime"
	"github.com/Dasongzi1366/AutoGo/motion"
)

// handleCmd 执行一条下行命令。坐标为归一化 0..1,乘以真实分辨率。
// 输入用 AutoGo motion/ime —— 经 com.auto.go 活化器运行时,注入有系统权限,
// 可绕过小米 adb input 的 INJECT_EVENTS 限制。
func (a *Agent) handleCmd(c *Cmd) {
	px := int(c.X * float64(a.width))
	py := int(c.Y * float64(a.height))

	switch c.Cmd {
	case "video_start":
		a.startVideo()
	case "video_stop":
		a.stopVideo()

	case "touch":
		switch c.Action {
		case 0:
			motion.TouchDown(px, py, 0, a.displayId)
		case 1:
			motion.TouchUp(px, py, 0, a.displayId)
		case 2:
			motion.TouchMove(px, py, 0, a.displayId)
		}
	case "tap":
		motion.Click(px, py, 0, a.displayId)
	case "swipe":
		motion.Swipe(px, py, int(c.X2*float64(a.width)), int(c.Y2*float64(a.height)), c.Dur, 0, a.displayId)
	case "key":
		motion.KeyAction(c.Key, a.displayId)
	case "text":
		ime.InputText(c.Text)

	case "script":
		// 骨架阶段:预留端上任务触发入口(后续接 YOLO/OCR 本地循环)
		log.Printf("收到脚本指令: %s (未实现)", c.Script)

	default:
		log.Printf("未知命令: %s", c.Cmd)
	}

	if c.ID != "" {
		_ = a.writeJSON(resultMsg{Type: "result", ID: c.ID, OK: true})
	}
}
