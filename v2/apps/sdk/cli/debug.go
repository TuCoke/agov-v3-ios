package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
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
	dlv := os.Getenv("AGOV_DLV")
	if dlv == "" {
		dlv = filepath.Join(e.home, "debug", o.abi, "dlv")
	}
	if !fileExists(dlv) {
		return fmt.Errorf("缺少设备端 Delve，请设置 AGOV_DLV 指向 ARM64 的 dlv：%s", dlv)
	}
	o.debug = true
	bin, err := buildWith(e, o)
	if err != nil {
		return err
	}
	if err := deploy(e, o, bin); err != nil {
		return err
	}
	return serveDeviceDebug(e, o, dlv)
}

func serveDeviceDebug(e env, o buildOpts, dlv string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	name := filepath.Base(o.proj)
	dev := "/data/local/tmp/" + name
	remote := fmt.Sprintf("%s/.agov-dlv-%d-%d", dev, os.Getpid(), time.Now().UnixNano())
	cleanup := func(args ...string) {
		stopCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := backgroundCommandContext(stopCtx, e.adb, o.adbArgs(args...)...).Run(); err != nil {
			fmt.Fprintln(os.Stderr, "agov: 调试清理失败:", err)
		}
	}
	defer cleanup("shell", "rm -f "+shellQuote(remote))
	if err := stream(backgroundCommandContext(ctx, e.adb, o.adbArgs("push", dlv, remote)...)); err != nil {
		return fmt.Errorf("推送设备端 Delve: %w", err)
	}
	line := "chmod 755 " + shellQuote(remote) + " && cd " + shellQuote(dev) +
		" && LD_LIBRARY_PATH=" + shellQuote(dev+"/libs") + " AGOV_RES=" + shellQuote(dev+"/resources") +
		" exec " + shellQuote(remote) + " exec --headless --listen=127.0.0.1:0 --only-same-user=false " + shellQuote("./"+name)
	cmd := backgroundCommandContext(ctx, e.adb, o.adbArgs("shell", "-T", line)...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动设备端 Delve: %w", err)
	}
	ready := make(chan string, 1)
	finished := make(chan error, 1)
	go func() {
		log := bufio.NewReader(stdout)
		for {
			line, err := log.ReadString('\n')
			fmt.Print(line)
			if port := delveDevicePort(line); port != "" {
				ready <- port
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
	var remotePort string
	select {
	case remotePort = <-ready:
	case err := <-finished:
		return fmt.Errorf("Delve 在准备好之前退出: %v", err)
	case <-time.After(20 * time.Second):
		cancel()
		<-finished
		return fmt.Errorf("等待设备端 Delve 超时")
	case <-ctx.Done():
		<-finished
		return ctx.Err()
	}
	forwardCtx, stop := context.WithTimeout(ctx, 10*time.Second)
	output, err := backgroundCommandContext(forwardCtx, e.adb, o.adbArgs("forward", "tcp:0", "tcp:"+remotePort)...).CombinedOutput()
	stop()
	localPort := strings.TrimSpace(string(output))
	if err != nil || !validDebugPort(localPort) {
		cancel()
		<-finished
		return fmt.Errorf("建立 Delve ADB 转发失败: %v %s", err, localPort)
	}
	defer cleanup("forward", "--remove", "tcp:"+localPort)
	fmt.Printf("AGOV_DEBUG_SOURCE %s\n", filepath.ToSlash(o.proj))
	fmt.Printf("AGOV_DEBUG_READY 127.0.0.1:%s\n", localPort)
	if err := <-finished; err != nil {
		return fmt.Errorf("设备端 Delve 结束: %w", err)
	}
	return nil
}

func delveDevicePort(line string) string {
	address, ok := strings.CutPrefix(strings.TrimSpace(line), "API server listening at: ")
	if !ok {
		return ""
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil || host != "127.0.0.1" || !validDebugPort(port) {
		return ""
	}
	return port
}

func validDebugPort(value string) bool {
	port, err := strconv.Atoi(value)
	return err == nil && port > 0 && port <= 65535
}
