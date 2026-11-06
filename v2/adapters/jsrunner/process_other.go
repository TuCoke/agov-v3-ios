//go:build !windows && !linux && !darwin

package jsrunner

import (
	"fmt"
	"os/exec"
)

type processGroup struct{}

func prepareProcess(*exec.Cmd) (*processGroup, error) {
	return nil, fmt.Errorf("当前系统尚未支持 JS 进程树管理")
}
func (*processGroup) Attach() error { return nil }
func (*processGroup) Kill() error   { return nil }
func (*processGroup) Close()        {}
