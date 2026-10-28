package functions

import (
	"autogov1/v2/capability"
	"autogov1/v2/core/operation"
	"fmt"
)

// RegisterFunction 为编译期内部函数提供同样的参数校验和执行记录。
func Register(s *operation.Service, d capability.Definition, fn operation.Executor) error {
	if d.TargetKind != "function" {
		return fmt.Errorf("内部函数目标类型必须是 function")
	}
	validate, err := capability.Validator(d.InputSchema)
	if err != nil {
		return err
	}
	return s.Register(d, validate, fn)
}
