//go:build linux || darwin

package jsrunner

import (
	"os/exec"
	"syscall"
)

type processGroup struct{ cmd *exec.Cmd }

func prepareProcess(cmd *exec.Cmd) (*processGroup, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return &processGroup{cmd: cmd}, nil
}
func (p *processGroup) Attach() error { return nil }

// 进程组包含模板创建的子进程；即使主进程已退出也一起回收。
func (p *processGroup) Kill() error {
	if p.cmd.Process == nil {
		return nil
	}
	return syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
}
func (p *processGroup) Close() {}
