package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func cmdDebug(e env, args []string) error {
	o := parseOpts(args)
	if err := ensureDevice(e, o.serial); err != nil {
		return err
	}
	resolveSerial(e, &o)
	resolveAbi(e, &o)
	if o.abi != "arm64-v8a" {
		return fmt.Errorf("设备断点调试目前仅支持 arm64-v8a，当前 ABI: %s", o.abi)
	}
	o.debug = true
	bin, err := buildWith(e, o)
	if err != nil {
		return err
	}
	if err := deploy(e, o, bin); err != nil {
		return err
	}
	return serveDeviceDebug(e, o)
}

func serveDeviceDebug(e env, o buildOpts) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	name := filepath.Base(o.proj)
	dev := "/data/local/tmp/" + name
	cleanup := func(args ...string) {
		stopCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := backgroundCommandContext(stopCtx, e.adb, o.adbArgs(args...)...).Run(); err != nil {
			fmt.Fprintln(os.Stderr, "agov: 调试清理失败:", err)
		}
	}
	line := "cd " + shellQuote(dev) + " && LD_LIBRARY_PATH=" + shellQuote(dev+"/libs") + " AGOV_RES=" + shellQuote(dev+"/resources") + " exec " + shellQuote("./"+name)
	cmd := backgroundCommandContext(ctx, e.adb, o.adbArgs("shell", "-T", line)...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动设备端 脚本调试器: %w", err)
	}
	ready := make(chan string, 1)
	finished := make(chan error, 1)
	go func() {
		log := bufio.NewReader(stdout)
		for {
			line, err := log.ReadString('\n')
			fmt.Print(line)
			if socket := strings.TrimSpace(strings.TrimPrefix(line, "AGOV_DAP_SOCKET ")); strings.HasPrefix(line, "AGOV_DAP_SOCKET ") && debugSocket.MatchString(socket) {
				ready <- socket
				break
			}
			if err != nil {
				finished <- cmd.Wait()
				return
			}
		}
		_, _ = log.WriteTo(os.Stdout)
		finished <- cmd.Wait()
	}()
	var remoteSocket string
	select {
	case remoteSocket = <-ready:
	case err := <-finished:
		return fmt.Errorf("脚本调试器 在准备好之前退出: %v", err)
	case <-time.After(20 * time.Second):
		cancel()
		<-finished
		return fmt.Errorf("等待设备端 脚本调试器 超时")
	case <-ctx.Done():
		<-finished
		return ctx.Err()
	}
	forwardCtx, stop := context.WithTimeout(ctx, 10*time.Second)
	output, err := backgroundCommandContext(forwardCtx, e.adb, o.adbArgs("forward", "tcp:0", "localabstract:"+remoteSocket)...).CombinedOutput()
	stop()
	localPort := strings.TrimSpace(string(output))
	if err != nil || !validDebugPort(localPort) {
		cancel()
		<-finished
		return fmt.Errorf("建立 脚本调试器 ADB 转发失败: %v %s", err, localPort)
	}
	defer cleanup("forward", "--remove", "tcp:"+localPort)
	fmt.Printf("AGOV_DEBUG_SOURCE %s\n", filepath.ToSlash(o.proj))
	fmt.Printf("AGOV_DEBUG_READY 127.0.0.1:%s\n", localPort)
	if err := <-finished; err != nil {
		return fmt.Errorf("设备端 脚本调试器 结束: %w", err)
	}
	return nil
}

var debugSocket = regexp.MustCompile(`^agov-v3-[0-9]+-debug$`)

func validDebugPort(value string) bool {
	port, err := strconv.Atoi(value)
	return err == nil && port > 0 && port <= 65535
}
