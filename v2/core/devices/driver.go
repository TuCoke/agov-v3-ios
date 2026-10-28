package devices

import (
	"autogov1/v2/protocol"
	"context"
	"encoding/json"
	"errors"
	"time"
)

var ErrExecutionUnknown = errors.New("执行结果未知")
var ErrAcknowledgmentUnsupported = errors.New("设备未声明动作回执能力，请升级 Agent 后再自动执行")

type Reply struct {
	State string
	OK    bool
	Msg   string
	Data  json.RawMessage
}

// Driver 是流程与运行内核消费的设备端口，不能依赖 WebSocket 或数据库实现。
type Driver interface {
	Controller() *Controller
	IsOnline(string) bool
	HoldDevice(context.Context, string) error
	Logf(string, string, string, ...any)
	CommandContext(context.Context, string, *protocol.Cmd, time.Duration) (Reply, error)
	Query(string, *protocol.Cmd, time.Duration) (Reply, error)
	CaptureUITree(string, time.Duration) (json.RawMessage, error)
}
