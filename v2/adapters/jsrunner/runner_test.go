package jsrunner

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"autogov1/v2/core/operation"
)

func testTemplate(t *testing.T, code string) Template {
	t.Helper()
	c, err := Load(fstest.MapFS{
		"templates/test/manifest.json": &fstest.MapFile{Data: []byte(`{"id":"test","version":"1","name":"测试","description":"","timeoutSec":3,"maxCalls":3,"inputSchema":{"type":"object","additionalProperties":false,"properties":{}},"tools":[{"capability":"test.echo","version":"1"}]}`)},
		"templates/test/main.mjs":      &fstest.MapFile{Data: []byte(code)},
	})
	if err != nil {
		t.Fatal(err)
	}
	result, _ := c.Lookup("test", "1")
	return result
}

func testRunner(t *testing.T) *Runner {
	t.Helper()
	r, err := New(Options{MaxProcesses: 1})
	if err != nil {
		t.Fatal("这些测试需要安装 Node.js 22 或以上", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := r.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	})
	return r
}

func echo(_ context.Context, c Call) (json.RawMessage, error) { return c.Input, nil }
func runInput() RunInput                                      { return RunInput{DeviceID: "phone", Params: json.RawMessage(`{}`)} }

// 完成时即使脚本遗留定时器也必须回收；同一执行器继续接下一任务不能积攒进程。
func TestRunnerReclaimsSuccessfulAndFailedProcesses(t *testing.T) {
	r := testRunner(t)
	for _, code := range []string{
		`export default async ({tools})=>{setInterval(()=>{},100);return await tools.call('test.echo',{value:42})}`,
		`export default async ()=>{setInterval(()=>{},100);throw new Error('secret-path')}`,
		`export default async ()=>{process.exit(8)}`,
	} {
		result, err := r.Run(context.Background(), testTemplate(t, code), runInput(), echo)
		if strings.Contains(code, "value:42") && (err != nil || string(result) != `{"value":42}`) {
			t.Fatal(string(result), err)
		}
		if !strings.Contains(code, "value:42") && err == nil {
			t.Fatal("失败任务返回了成功")
		}
		if err != nil && strings.Contains(err.Error(), "secret-path") {
			t.Fatal("泄漏脚本内部错误")
		}
		if len(r.sem) != 0 {
			t.Fatal("进程额度没有释放")
		}
	}
}

func TestRunnerTimeoutCancellationAndShutdown(t *testing.T) {
	r := testRunner(t)
	var seen atomic.Bool
	code := testTemplate(t, `export default async ({tools})=>{await tools.call('test.echo',{});await new Promise(()=>{})}`)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := r.Run(ctx, code, runInput(), func(context.Context, Call) (json.RawMessage, error) { seen.Store(true); return []byte(`{}`), nil })
		done <- err
	}()
	deadline := time.After(5 * time.Second)
	for !seen.Load() {
		select {
		case <-deadline:
			t.Fatal("进程没有开始")
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("取消后进程未回收")
	}
	short := code
	short.manifest.TimeoutSec = 1
	if _, err := r.Run(context.Background(), short, runInput(), echo); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("超时未生效", err)
	}
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if err := r.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Run(context.Background(), code, runInput(), echo); !errors.Is(err, operation.ErrUnavailable) {
		t.Fatal("关闭后仍能创建进程", err)
	}
}

// 不给 JS 注入服务端环境；正常结束还要删除临时目录和模板创建的子进程。
func TestRunnerEnvironmentWorkspaceAndChildCleanup(t *testing.T) {
	r := testRunner(t)
	t.Setenv("AUTOGO_TEST_CREDENTIAL", "must-not-leak")
	marker := filepath.Join(t.TempDir(), "child-heartbeat")
	markerJSON, _ := json.Marshal(marker)
	code := `import {spawn} from 'node:child_process';
export default async ({sleep})=>{
 const child=spawn(process.execPath,['-e',` + "`" + `const fs=require('node:fs');setInterval(()=>fs.appendFileSync(process.argv[1],'x'),20)` + "`" + `,` + string(markerJSON) + `],{stdio:'ignore'});
 await sleep(250);
 return {cwd:process.cwd(),credential:process.env.AUTOGO_TEST_CREDENTIAL??null,pid:child.pid};
}`
	output, err := r.Run(context.Background(), testTemplate(t, code), runInput(), echo)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Cwd        string
		Credential *string
		PID        int
	}
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatal(err)
	}
	if result.Credential != nil {
		t.Fatal("服务端凭据进入子进程")
	}
	if _, err := os.Stat(result.Cwd); !os.IsNotExist(err) {
		t.Fatal("临时目录未清理", err)
	}
	before, err := os.ReadFile(marker)
	if err != nil || len(before) == 0 {
		t.Fatal("测试子进程没有启动", err)
	}
	time.Sleep(200 * time.Millisecond)
	after, err := os.ReadFile(marker)
	if err != nil || len(before) != len(after) {
		t.Fatal("结束后子进程仍在运行", err)
	}
}

func TestRunnerUnknownToolResultCannotBeCaughtAndIgnored(t *testing.T) {
	r := testRunner(t)
	var calls atomic.Int32
	code := testTemplate(t, `export default async ({tools})=>{try{await tools.call('test.echo',{})}catch{};return await tools.call('test.echo',{})}`)
	_, err := r.Run(context.Background(), code, runInput(), func(context.Context, Call) (json.RawMessage, error) { calls.Add(1); return nil, operation.ErrUncertain })
	if !errors.Is(err, operation.ErrUncertain) || calls.Load() != 1 {
		t.Fatal("未知结果后继续调用工具", calls.Load(), err)
	}
}

func TestRunnerLimitsProtocolAndCalls(t *testing.T) {
	r := testRunner(t)
	for _, code := range []string{
		`export default async ({tools})=>await tools.call('forbidden',{})`,
		`export default async ({tools})=>{for(let i=0;i<4;i++)await tools.call('test.echo',{});return {}}`,
		`export default async ()=>{process.stdout.write('x'.repeat(200000));return {}}`,
		`export default async ()=>({tooLarge:'x'.repeat(17000)})`,
	} {
		if _, err := r.Run(context.Background(), testTemplate(t, code), runInput(), echo); err == nil {
			t.Fatal("超额任务被接受")
		}
	}
}

func TestShutdownReapsRunningAndWaitingTasks(t *testing.T) {
	r := testRunner(t)
	started := make(chan struct{}, 1)
	code := testTemplate(t, `export default async({tools})=>{await tools.call('test.echo',{});await new Promise(()=>{})}`)
	done := make(chan error, 2)
	invoke := func(context.Context, Call) (json.RawMessage, error) { started <- struct{}{}; return []byte(`{}`), nil }
	go func() { _, err := r.Run(context.Background(), code, runInput(), invoke); done <- err }()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("任务没有开始")
	}
	go func() { _, err := r.Run(context.Background(), code, runInput(), invoke); done <- err }()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := r.Shutdown(ctx); err != nil {
		t.Fatal("关闭没有回收进程", err)
	}
	for i := 0; i < 2; i++ {
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("关闭任务错误返回成功")
			}
		case <-ctx.Done():
			t.Fatal("仍有任务挂起")
		}
	}
	if len(r.sem) != 0 {
		t.Fatal("关闭后还有进程名额被占用")
	}
}

// 同步死循环不会响应 JS 层取消，必须由宿主进程管理强制结束。
func TestRunnerStopsSynchronousInfiniteLoop(t *testing.T) {
	r := testRunner(t)
	code := testTemplate(t, `export default ({log})=>{log('loop-start');while(true){}}`)
	code.manifest.TimeoutSec = 10
	started, done := make(chan struct{}, 1), make(chan error, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	input := runInput()
	input.Log = func(message string) {
		if message == "loop-start" {
			started <- struct{}{}
		}
	}
	go func() { _, err := r.Run(ctx, code, input, echo); done <- err }()
	select {
	case <-started:
	case err := <-done:
		t.Fatal("没有进入死循环", err)
	case <-time.After(8 * time.Second):
		t.Fatal("没有进入死循环")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) || len(r.sem) != 0 {
			t.Fatal("同步死循环未回收", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("同步死循环没有响应宿主终止")
	}
}
