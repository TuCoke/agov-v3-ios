// Package events 定义持久事件续传契约，事件序号属于指定资源，不使用全局租户共享游标。
package events

import (
	"context"
	"encoding/json"
)

type Event struct {
	Sequence int64           `json:"sequence"`
	Kind     string          `json:"kind"`
	Data     json.RawMessage `json:"data"`
}
type Read func(context.Context, string, string, int64) ([]Event, error)
type Authorize func(context.Context, string, string) bool
