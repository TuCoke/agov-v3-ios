package hub

import (
	"fmt"
	"log"
	"time"

	"autogov1/server/proto"
)

const logBufMax = 300 // 后台事件日志环形缓冲最多保留多少条

// Logf 记一条事件:进环形缓冲 + 实时广播控制台 + 写 stdout。level: info|ok|warn|err。
func (h *Hub) Logf(deviceID, level, format string, args ...any) {
	e := proto.LogEntry{
		Time:     time.Now().Format("15:04:05"),
		Level:    level,
		DeviceID: deviceID,
		Text:     fmt.Sprintf(format, args...),
	}
	h.logMu.Lock()
	h.logBuf = append(h.logBuf, e)
	if len(h.logBuf) > logBufMax {
		h.logBuf = h.logBuf[len(h.logBuf)-logBufMax:]
	}
	h.logMu.Unlock()

	if deviceID != "" {
		log.Printf("[%s] %s %s", level, deviceID, e.Text)
	} else {
		log.Printf("[%s] %s", level, e.Text)
	}
	h.broadcast(proto.ServerMsg{Type: "log", Log: &e})
}

// Deny 把一条"你不能这么干"回执【只发给当事人】。
//
// 为什么不用 Logf:Logf 是按设备频道广播的,
//   - 批量命令的 DeviceID 为空,那条日志谁都收不到 —— 操作者按下按钮之后
//     界面上毫无反应,分不清是"没权限"还是"服务端挂了";
//   - 就算有设备 id,拒绝这件事也没必要抄送给同租户的其他人。
//
// 拒绝必须让当事人看见,否则前端隐藏按钮就成了唯一的提示手段,
// 而那层一绕过(F12)就什么都不剩了。
func (c *Client) Deny(deviceID, format string, args ...any) {
	e := proto.LogEntry{
		Time:     time.Now().Format("15:04:05"),
		Level:    "err",
		DeviceID: deviceID,
		Text:     fmt.Sprintf(format, args...),
	}
	_ = c.Send(proto.ServerMsg{Type: "log", Log: &e})
}

// sendLogsTo 给新连上的客户端补发最近历史日志。
func (h *Hub) sendLogsTo(c *Client) {
	h.logMu.Lock()
	if len(h.logBuf) == 0 {
		h.logMu.Unlock()
		return
	}
	cp := make([]proto.LogEntry, len(h.logBuf))
	copy(cp, h.logBuf)
	h.logMu.Unlock()
	// 补发历史日志(最多 300 条),慢客户端同样不该拖住注册
	if err := c.conn.WriteJSONTimeout(proto.ServerMsg{Type: "logs", Logs: cp}, broadcastWriteTimeout); err != nil {
		c.conn.Close()
	}
}
