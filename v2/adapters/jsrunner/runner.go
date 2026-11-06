package jsrunner

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

//go:embed bootstrap.mjs
var bootstrap []byte

type Options struct {
	NodePath               string
	MaxProcesses, MemoryMB int
}
type Call struct {
	Capability string
	Input      json.RawMessage
	Sequence   int
}
type Invoke func(context.Context, Call) (json.RawMessage, error)
type RunInput struct {
	DeviceID string
	Params   json.RawMessage
	Log      func(string)
}

type Runner struct {
	node   string
	memory int
	sem    chan struct{}
	mu     sync.Mutex
	closed bool
	active sync.WaitGroup
	ctx    context.Context
	cancel context.CancelFunc
}

func New(options Options) (*Runner, error) {
	if options.NodePath == "" {
		options.NodePath = "node"
	}
	node, err := exec.LookPath(options.NodePath)
	if err != nil {
		return nil, fmt.Errorf("JS 插件需要预先安装 Node.js")
	}
	node, err = filepath.Abs(node)
	if err != nil {
		return nil, err
	}
	if options.MaxProcesses == 0 {
		options.MaxProcesses = 4
	}
	if options.MemoryMB == 0 {
		options.MemoryMB = 128
	}
	if options.MaxProcesses < 1 || options.MaxProcesses > 32 || options.MemoryMB < 64 || options.MemoryMB > 1024 {
		return nil, fmt.Errorf("JS 并发或堆内存配置超出范围")
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Runner{node: node, memory: options.MemoryMB, sem: make(chan struct{}, options.MaxProcesses), ctx: ctx, cancel: cancel}, nil
}

// Run 每次启动独立进程；成功、失败、取消、超时、协议错误都经同一回收路径。
// 这是受信模板运行器，不是供陌生用户提交代码的安全沙箱。
func (r *Runner) Run(parent context.Context, template Template, input RunInput, invoke Invoke) (json.RawMessage, error) {
	if err := template.Validate(input.Params); err != nil {
		return nil, err
	}
	if input.DeviceID == "" || invoke == nil {
		return nil, fmt.Errorf("模板缺少设备或受控工具入口")
	}
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, operation.ErrUnavailable
	}
	r.active.Add(1)
	r.mu.Unlock()
	defer r.active.Done()
	ctx, cancel := context.WithTimeout(parent, time.Duration(template.manifest.TimeoutSec)*time.Second)
	defer cancel()
	stop := context.AfterFunc(r.ctx, cancel)
	defer stop()
	if len(r.sem) == cap(r.sem) && input.Log != nil {
		input.Log("等待脚本进程名额")
	}
	select {
	case r.sem <- struct{}{}:
		defer func() { <-r.sem }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "autogo-js-")
	if err != nil {
		return nil, fmt.Errorf("无法准备模板临时目录")
	}
	defer os.RemoveAll(dir)
	for name, body := range map[string][]byte{"bootstrap.mjs": bootstrap, "main.mjs": template.source} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0600); err != nil {
			return nil, fmt.Errorf("无法准备模板运行文件")
		}
	}
	cmd := exec.CommandContext(ctx, r.node, "--max-old-space-size="+strconv.Itoa(r.memory), "--unhandled-rejections=strict", filepath.Join(dir, "bootstrap.mjs"), filepath.Join(dir, "main.mjs"))
	cmd.Dir = dir
	// 不继承服务端环境，尤其不继承访问令牌、数据库密码和 NODE_OPTIONS。
	cmd.Env = []string{"PATH=" + filepath.Dir(r.node), "HOME=" + dir, "TMPDIR=" + dir, "TEMP=" + dir, "TMP=" + dir, "LANG=C.UTF-8"}
	if runtime.GOOS == "windows" {
		for _, key := range []string{"SystemRoot", "WINDIR"} {
			if value := os.Getenv(key); value != "" {
				cmd.Env = append(cmd.Env, key+"="+value)
			}
		}
	}
	group, err := prepareProcess(cmd)
	if err != nil {
		return nil, fmt.Errorf("无法准备进程树管理")
	}
	defer group.Close()
	var killOnce sync.Once
	kill := func() error { killOnce.Do(func() { _ = group.Kill() }); return nil }
	cmd.Cancel = kill
	cmd.WaitDelay = 2 * time.Second
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	defer stdin.Close()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	defer stdout.Close()
	// stderr 始终排空并丢弃；错误摘要走协议，避免堆栈泄漏源码和宿主机路径。
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("Node 进程启动失败")
	}
	defer func() {
		_ = kill()
		_ = stdin.Close()
		_ = stdout.Close()
		_ = cmd.Wait()
		if input.Log != nil {
			input.Log("脚本进程已回收")
		}
	}()
	// 取消时主动关闭读取端，不能让子进程遗留的管道句柄拖住扫描器。
	stopReader := context.AfterFunc(ctx, func() { _ = stdout.Close() })
	defer stopReader()
	// bootstrap 在收到 init 前不导入业务脚本，Windows 先加入 Job Object 再准许运行。
	if err := group.Attach(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("Node 进程未能加入受管进程组")
	}
	if input.Log != nil {
		input.Log("脚本进程已启动")
	}
	encoder := json.NewEncoder(stdin)
	if err := encoder.Encode(map[string]any{"type": "init", "deviceId": input.DeviceID, "params": input.Params}); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("模板初始化失败")
	}
	scanner := bufio.NewScanner(io.LimitReader(stdout, (8<<20)+1))
	scanner.Buffer(make([]byte, 4096), (1<<20)+4096)
	calls, logs, total := 0, 0, 0
	for scanner.Scan() {
		line := scanner.Bytes()
		total += len(line) + 1
		if total > 8<<20 {
			return nil, fmt.Errorf("模板协议输出超过限制")
		}
		var message struct {
			Type       string          `json:"type"`
			ID         int             `json:"id"`
			Capability string          `json:"capability"`
			Input      json.RawMessage `json:"input"`
			Output     json.RawMessage `json:"output"`
			Message    string          `json:"message"`
		}
		if json.Unmarshal(line, &message) != nil {
			return nil, fmt.Errorf("模板返回无效协议")
		}
		switch message.Type {
		case "call":
			calls++
			if message.ID != calls || calls > template.manifest.MaxCalls {
				return nil, fmt.Errorf("模板调用序号或预算无效")
			}
			allowed := false
			for _, tool := range template.manifest.Tools {
				if tool.Capability == message.Capability {
					allowed = true
					break
				}
			}
			if !allowed {
				return nil, operation.ErrDenied
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			output, err := invoke(ctx, Call{Capability: message.Capability, Input: message.Input, Sequence: calls})
			// 在途未知不可由 JS catch 后继续写手机，更不能因杀掉 Node 就自动解锁。
			if errors.Is(err, operation.ErrUncertain) || errors.Is(err, devices.ErrExecutionUnknown) || errors.Is(err, execution.ErrDispatchLeaseLost) {
				return nil, err
			}
			if len(output) > 2<<20 || (len(output) > 0 && !json.Valid(output)) {
				return nil, fmt.Errorf("工具结果无效或过大")
			}
			reply := map[string]any{"type": "reply", "id": message.ID, "ok": err == nil, "output": output}
			if err != nil {
				reply["error"] = "工具调用失败，请查看操作记录"
			}
			if err := encoder.Encode(reply); err != nil {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				return nil, fmt.Errorf("模板工具回执发送失败")
			}
		case "log":
			logs++
			if logs > 100 || len(message.Message) > 8192 {
				return nil, fmt.Errorf("模板日志超过限制")
			}
			if input.Log != nil {
				input.Log(message.Message)
			}
		case "done":
			if len(message.Output) == 0 || len(message.Output) > 16<<10 || !json.Valid(message.Output) {
				return nil, fmt.Errorf("模板结果无效或过大")
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return append(json.RawMessage(nil), message.Output...), nil
		case "failed":
			// 【模板自己的错误摘要只进日志，不回给调用方】
			//
			// 设计上模板异常不向普通用户暴露（runner_test 有用例守着：错误里不能出现
			// 脚本内部信息）。但只回一句"执行失败"又让排查退化成猜 —— 线上真发生过：
			// 闲鱼模板卡在返回首页，日志完全看不出原因。
			//
			// 折中：摘要经 sanitizeTemplateError 清洗后写进设备日志（[JS] 行），
			// 运维看得到，调用方拿到的仍是通用错误。
			if input.Log != nil {
				input.Log("模板失败原因: " + sanitizeTemplateError(message.Message))
			}
			return nil, fmt.Errorf("模板执行失败，请检查模板逻辑与工具记录")
		default:
			return nil, fmt.Errorf("模板协议类型无效")
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if scanner.Err() != nil {
		return nil, fmt.Errorf("模板协议读取失败")
	}
	return nil, fmt.Errorf("Node 异常退出，未返回模板结果")
}

// sanitizeTemplateError 把模板给出的错误摘要变成可以展示给用户的文本。
//
// 模板是我们自己的固定脚本（随服务端发布、用户改不了），摘要里就是
// "等待闲鱼首页超时，停止操作"这类业务描述，本身可以展示。
// 但要先抹掉两类东西，避免把宿主机信息漏给普通用户：
//
//	· 临时目录/绝对路径（Node 的异常有时会带文件路径）
//	· 任意 URL（防止模板把请求地址打进错误）
var (
	templatePathPattern = regexp.MustCompile(`(?:/[A-Za-z0-9._-]+){2,}`)
	templateURLPattern  = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s"'<>]+`)
)

func sanitizeTemplateError(message string) string {
	text := strings.TrimSpace(message)
	if text == "" {
		return "模板未给出原因（请查看设备日志与工具记录）"
	}
	text = templateURLPattern.ReplaceAllString(text, "<地址已隐藏>")
	text = templatePathPattern.ReplaceAllString(text, "<路径已隐藏>")
	text = strings.Join(strings.Fields(text), " ")
	if runes := []rune(text); len(runes) > 200 {
		text = string(runes[:200]) + "…"
	}
	return text
}

// Shutdown 拒绝新运行，取消全部等待项和在途进程，并等待 Wait/临时目录清理完成。
func (r *Runner) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	r.closed = true
	r.cancel()
	r.mu.Unlock()
	done := make(chan struct{})
	go func() { r.active.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// NodeVersion 仅用于启动诊断，不把宿主机路径暴露给控制台。
func (r *Runner) NodeVersion(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, r.node, "--version")
	cmd.Env = []string{}
	body, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("无法检测 Node 版本")
	}
	value := strings.TrimSpace(string(body))
	major, _ := strconv.Atoi(strings.Split(strings.TrimPrefix(value, "v"), ".")[0])
	if major < 22 {
		return "", fmt.Errorf("内置模板需要 Node.js 22 或以上")
	}
	return value, nil
}
