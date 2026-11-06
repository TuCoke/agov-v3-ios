package jsrunner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

// withInputMethodCleanup 只托管脚本已经确认开启的输入法会话。
// JS正常路径可以主动关闭；异常、进程退出或取消后，由宿主在交接设备前收尾。
// 这属于JS插件生命周期，不改变设备队列、Session或现有工具协议。
func withInputMethodCleanup(ctx context.Context, template Template, invoke Invoke, run func(Invoke) (json.RawMessage, error)) (output json.RawMessage, err error) {
	canRestore := false
	for _, tool := range template.manifest.Tools {
		canRestore = canRestore || tool.Capability == "device.ime_off"
	}
	active, uncertain := false, false
	sequence := 0
	defer func() {
		// 未知命令或丢失租约时不能猜测现场再下发写命令，保留原有接管保护。
		if !active || uncertain || inputSessionUncertain(err) {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second)
		defer cancel()
		_, cleanupErr := invoke(cleanupCtx, Call{Capability: "device.ime_off", Input: json.RawMessage(`{}`), Sequence: sequence + 1})
		if cleanupErr != nil {
			output = nil
			err = fmt.Errorf("%w: 脚本输入法收尾未确认: %v", operation.ErrUncertain, cleanupErr)
		}
	}()
	return run(func(callCtx context.Context, call Call) (json.RawMessage, error) {
		sequence = call.Sequence
		if uncertain {
			return nil, operation.ErrUncertain
		}
		if call.Capability == "device.ime_on" && !canRestore {
			return nil, fmt.Errorf("%w: 输入法会话必须同时声明关闭工具", operation.ErrDenied)
		}
		result, callErr := invoke(callCtx, call)
		uncertain = inputSessionUncertain(callErr)
		if callErr == nil {
			switch call.Capability {
			case "device.ime_on":
				active = true
			case "device.ime_off":
				active = false
			}
		}
		return result, callErr
	})
}

func inputSessionUncertain(err error) bool {
	return errors.Is(err, operation.ErrUncertain) || errors.Is(err, devices.ErrExecutionUnknown) || errors.Is(err, execution.ErrDispatchLeaseLost)
}
