package stdlib

import (
	"os/exec"
	"reflect"
)

// AutoGo scripts execute on the device; keep all other restricted symbols unchanged.
func init() {
	Symbols["os/exec/exec"] = map[string]reflect.Value{
		"Command":        reflect.ValueOf(exec.Command),
		"CommandContext": reflect.ValueOf(exec.CommandContext),
		"LookPath":       reflect.ValueOf(exec.LookPath),
		"ErrNotFound":    reflect.ValueOf(&exec.ErrNotFound).Elem(),
		"ErrDot":         reflect.ValueOf(&exec.ErrDot).Elem(),
		"ErrWaitDelay":   reflect.ValueOf(&exec.ErrWaitDelay).Elem(),
		"Cmd":            reflect.ValueOf((*exec.Cmd)(nil)),
		"Error":          reflect.ValueOf((*exec.Error)(nil)),
		"ExitError":      reflect.ValueOf((*exec.ExitError)(nil)),
	}
}
