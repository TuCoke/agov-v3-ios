package dispatch

import (
	"context"
	"encoding/json"
	"fmt"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow/engine"
)

// RecoverableWork 只引用编译期注册的处理器版本，客户端不能提交 Go 函数或表达式代码。
type RecoverableWork struct {
	Type    string          `json:"type"`
	Version string          `json:"version"`
	Input   json.RawMessage `json:"input"`
}

type WorkHandler func(context.Context, operation.Principal, json.RawMessage, flows.Gate) (execution.Outcome, error)

type savedWork struct {
	DeviceID   string          `json:"deviceId"`
	MaterialID string          `json:"materialId"`
	Title      string          `json:"title"`
	Steps      int             `json:"steps"`
	Descriptor RecoverableWork `json:"descriptor"`
}

// RegisterWork 在服务启动时调用；升级处理器须保留旧版本，不能悄悄改变已排队任务语义。
func (q *Queue) RegisterWork(name, version string, handler WorkHandler) error {
	if name == "" || version == "" || len(name) > 96 || len(version) > 32 || handler == nil {
		return fmt.Errorf("恢复处理器定义无效")
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return fmt.Errorf("派发队列正在关闭")
	}
	if q.handlers == nil {
		q.handlers = map[string]WorkHandler{}
	}
	key := name + "\x00" + version
	if q.handlers[key] != nil {
		return fmt.Errorf("恢复处理器版本已注册")
	}
	q.handlers[key] = handler
	return nil
}

func (q *Queue) bindRegisteredWork(input WorkJob) (WorkJob, error) {
	if input.Recovery == nil {
		return input, nil
	}
	copy := *input.Recovery
	if !json.Valid(copy.Input) || len(copy.Input) > 128<<10 {
		return input, fmt.Errorf("恢复处理器参数无效或过大")
	}
	copy.Input = append(json.RawMessage(nil), copy.Input...)
	q.mu.RLock()
	handler := q.handlers[copy.Type+"\x00"+copy.Version]
	q.mu.RUnlock()
	if handler == nil {
		return input, fmt.Errorf("恢复处理器版本未安装")
	}
	input.Recovery = &copy
	input.Run = func(ctx context.Context, gate flows.Gate) (execution.Outcome, error) {
		principal, ok := operation.PrincipalFromContext(ctx)
		if !ok {
			return execution.Outcome{}, operation.ErrDenied
		}
		return handler(ctx, principal, append(json.RawMessage(nil), copy.Input...), gate)
	}
	return input, nil
}
