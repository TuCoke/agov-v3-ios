package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed classes.dex
var dex []byte

//go:embed script.so
var library []byte

//go:embed native/*
var native embed.FS

func run() (int, error) {
	dir, err := os.MkdirTemp("/data/local/tmp", "agov-v3-")
	if err != nil {
		return 1, err
	}
	defer os.RemoveAll(dir)
	dexPath, libPath := filepath.Join(dir, "script.dex"), filepath.Join(dir, "script.so")
	if err := os.WriteFile(dexPath, dex, 0400); err != nil {
		return 1, err
	}
	if err := os.WriteFile(libPath, library, 0500); err != nil {
		return 1, err
	}
	appRunPath := strings.TrimSuffix(libPath, ".so")
	if selfExe, err := os.Executable(); err == nil {
		if err := os.Symlink(selfExe, appRunPath); err != nil {
			_ = os.WriteFile(appRunPath, nil, 0500)
		}
	} else {
		_ = os.WriteFile(appRunPath, nil, 0500)
	}
	entries, err := native.ReadDir("native")
	if err != nil {
		return 1, err
	}
	for _, entry := range entries {
		if entry.Name() == "manifest" {
			continue
		}
		data, err := native.ReadFile("native/" + entry.Name())
		if err != nil {
			return 1, err
		}
		if err = os.WriteFile(filepath.Join(dir, entry.Name()), data, 0500); err != nil {
			return 1, err
		}
	}
	args, err := json.Marshal(os.Args)
	if err != nil {
		return 1, err
	}
	cmd := exec.Command("/system/bin/app_process64", "/system/bin", "dev.agov.server.Main", libPath)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	searchPath := dir
	if inherited := os.Getenv("LD_LIBRARY_PATH"); inherited != "" {
		searchPath += ":" + inherited
	}
	cmd.Env = append(os.Environ(), "APPRUNPATH="+strings.TrimSuffix(libPath, ".so"), "LD_LIBRARY_PATH="+searchPath, "AGOV_PREVIEW_RENDERER="+filepath.Join(dir, "libpreview.so"), "AGOV_FRAMEWORK_DEX="+dexPath, "CLASSPATH="+dexPath, "AGOV_SCRIPT_ARGS="+string(args), "AGOV_LAUNCHER_PID="+strconv.Itoa(os.Getpid()))
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGHUP, syscall.SIGTERM, os.Interrupt)
	defer signal.Stop(stop)
	if err := cmd.Start(); err != nil {
		return 1, err
	}
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-stop:
			_ = cmd.Process.Signal(syscall.SIGTERM)
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				_ = cmd.Process.Kill()
			}
		case <-done:
		}
	}()
	if err := cmd.Wait(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if st, ok := exit.Sys().(syscall.WaitStatus); ok && st.Signaled() {
				return 128 + int(st.Signal()), nil
			}
			return exit.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}
func main() {
	for {
		code, err := run()
		if err != nil {
			fmt.Fprintln(os.Stderr, "agov:", err)
		}
		if err == nil && code == 123 {
			continue
		}
		os.Exit(code)
	}
}
