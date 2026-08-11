// Package shell 统一执行设备端 shell 命令。
// 注意:/system/bin 下的 input/svc/wm/am/pm 其实是 shell 脚本,Go 直接 exec 会
// 报 "exec format error",必须走 sh -c。二进制(screencap/screenrecord)两种都行。
package shell

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Out 执行命令并返回标准输出(文本)。
func Out(cmdline string) (string, error) {
	b, err := exec.Command("sh", "-c", cmdline).Output()
	return string(b), err
}

// OutCtx 带超时执行命令:超时则杀掉子进程并返回错误。用于易挂死的系统调用
// (如 `service call iphonesubinfo` 在部分 ROM 会永久卡住),避免拖垮聚合查询(device_info)
// 或看护线程。普通命令仍用 Out(不设超时,兼容 screencap/am start 等慢但正常的命令)。
func OutCtx(cmdline string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	b, err := exec.CommandContext(ctx, "sh", "-c", cmdline).Output()
	return string(b), err
}

// Run 执行命令,忽略输出,只关心是否出错。
func Run(cmdline string) error {
	return exec.Command("sh", "-c", cmdline).Run()
}

// OutFields 执行命令并按行去空白返回。
func OutFields(cmdline string) []string {
	s, _ := Out(cmdline)
	var out []string
	for _, line := range strings.Split(s, "\n") {
		out = append(out, strings.TrimSpace(line))
	}
	return out
}

// Script 执行一段【多行脚本】,合并返回 stdout+stderr。
//
// 和 Out 的区别:Out 走 `sh -c <单行>`,而运维要贴的往往是几十行带引号、
// 变量、循环的脚本 —— 塞进 -c 参数要处理各层转义,极易出错。
// 这里落成临时文件再 `sh 文件`,脚本内容原样执行,不经任何转义。
//
// 也合并 stderr:命令出错时有用的信息几乎都在 stderr,只回 stdout
// 会得到一个"执行失败但没说为什么"的空结果。
func Script(body string, timeout time.Duration) (string, error) {
	f, err := os.CreateTemp("", "autogo-*.sh")
	if err != nil {
		return "", err
	}
	path := f.Name()
	defer os.Remove(path)
	if _, err := f.WriteString(body); err != nil {
		_ = f.Close()
		return "", err
	}
	_ = f.Close()

	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "sh", path).CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		// 超时要说清楚,否则只看到被截断的输出,会以为脚本正常结束了
		return string(out), fmt.Errorf("脚本超时(%s)被中止", timeout)
	}
	return string(out), err
}
