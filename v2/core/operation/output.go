package operation

import (
	"context"
	"encoding/json"
)

// ResultStore 将成功结果与终态、事件和目标释放原子提交，幂等重放可继续参数绑定。
type ResultStore interface {
	ChangeOperationResult(context.Context, string, string, State, State, string, json.RawMessage) (Record, error)
	OperationOutput(context.Context, string, string) (json.RawMessage, error)
}
