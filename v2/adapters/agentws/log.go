package hub

import (
	"crypto/rand"
	"fmt"
	"log"
	"strings"
	"time"

	"autogov1/v2/core/identity/access"
	"autogov1/v2/protocol/compat"
)

const logBufMax = 300 // 后台事件日志环形缓冲最多保留多少条

// Logf 记一条事件:进环形缓冲 + 实时广播控制台 + 写 stdout。level: info|ok|warn|err。
func (h *Hub) Logf(deviceID, level, format string, args ...any) {
	tenant := ""
	if deviceID != "" && TenantResolver != nil {
		tenant = TenantResolver(deviceID)
	}
	h.appendLog(tenant, "", deviceID, level, format, args...)
}

// LogForIdentity 把无设备关联的事件记录给发起用户。
// 租户身份必须来自认证上下文，不能来自请求参数。
func (h *Hub) LogForIdentity(actor perm.Identity, level, format string, args ...any) {
	h.appendLog(actor.TenantID, actor.UserID, "", level, format, args...)
}

func (h *Hub) appendLog(tenantID, actorID, deviceID, level, format string, args ...any) {
	switch level {
	case "info", "ok", "warn", "err":
	default:
		level = "info"
	}
	e := proto.LogEntry{
		ID:       "lg" + rand.Text(),
		At:       time.Now().UnixMilli(),
		TenantID: tenantID,
		ActorID:  actorID,
		Time:     time.Now().Format("15:04:05"),
		Level:    level,
		DeviceID: deviceID,
		Text:     fmt.Sprintf(format, args...),
	}
	// 限制单条诊断文本大小，避免设备持续灌入超大日志。
	if len(e.Text) > 8192 {
		e.Text = strings.ToValidUTF8(e.Text[:8180], "") + "…"
	}
	if h.OnLog != nil && e.TenantID != "" {
		h.OnLog(e)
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

// visibleLog 由实时投递和历史补发共用。
// 保存事件发生时的租户归属，防止设备转租暴露原租户历史。
func (c *Client) visibleLog(e proto.LogEntry) bool {
	if e.TenantID == "" || e.TenantID != c.tenantID || !c.identity.Can(perm.DeviceView) {
		return false
	}
	if e.DeviceID != "" {
		return c.visibleTo(e.DeviceID)
	}
	if e.ActorID != "" {
		return e.ActorID == c.identity.UserID && c.identity.UserID != ""
	}
	return c.identity.Scope == perm.ScopeAll
}

func (h *Hub) logsFor(c *Client) []proto.LogEntry {
	h.logMu.Lock()
	cp := append([]proto.LogEntry(nil), h.logBuf...)
	h.logMu.Unlock()
	visible := make([]proto.LogEntry, 0, len(cp))
	for _, e := range cp {
		if c.visibleLog(e) {
			visible = append(visible, e)
		}
	}
	return visible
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
	cp := h.logsFor(c)
	if len(cp) == 0 {
		return
	}
	// 补发历史日志(最多 300 条),慢客户端同样不该拖住注册
	if err := c.conn.WriteJSONTimeout(proto.ServerMsg{Type: "logs", Logs: cp}, broadcastWriteTimeout); err != nil {
		c.conn.Close()
	}
}

// LogFromDevice 使用连接认证时的租户，不能把旧连接日志记到设备的新主人名下。
func (h *Hub) LogFromDevice(d *Device, level, text string) {
	if !h.CurrentDevice(d) {
		return
	}
	switch level {
	case "info", "ok", "warn", "err":
	default:
		level = "info"
	}
	h.appendLog(d.AuthTenant, "", d.ID, level, "%s", text)
}
