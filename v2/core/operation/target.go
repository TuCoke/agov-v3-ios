package operation

import "context"

type executionRecordKey struct{}

// WithRecord 仅供可信装配层关联本次已预约的操作，不能从请求 JSON 构造。
func WithRecord(ctx context.Context, record Record) context.Context {
	return context.WithValue(ctx, executionRecordKey{}, record)
}

// RecordFromContext 只由服务端执行器装配，不接受用户输入覆盖目标或运行标识。
func RecordFromContext(ctx context.Context) (Record, bool) {
	record, ok := ctx.Value(executionRecordKey{}).(Record)
	return record, ok
}
