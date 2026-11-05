package operation

import "fmt"

// ExecutionError 用持久状态判断执行结果，不能将所有非成功状态当成未知。
// 排队或执行中记录也不能视为已经失败，调用方不得据此重复执行。
func (r Result) ExecutionError() error {
	switch r.Operation.State {
	case Succeeded:
		return nil
	case Failed:
		return fmt.Errorf("%w: %s", ErrExecutionFailed, r.Operation.ErrorCode)
	default:
		return fmt.Errorf("%w: %s", ErrUncertain, r.Operation.ErrorCode)
	}
}
