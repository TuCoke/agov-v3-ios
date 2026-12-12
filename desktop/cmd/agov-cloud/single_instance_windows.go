//go:build windows

package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	modKernel32          = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutexW     = modKernel32.NewProc("CreateMutexW")
	procCloseHandle      = modKernel32.NewProc("CloseHandle")
	modUser32            = syscall.NewLazyDLL("user32.dll")
	procEnumWindows      = modUser32.NewProc("EnumWindows")
	procGetWindowTextW   = modUser32.NewProc("GetWindowTextW")
	procIsWindowVisible  = modUser32.NewProc("IsWindowVisible")
	procShowWindow       = modUser32.NewProc("ShowWindow")
	procSetForegroundWin = modUser32.NewProc("SetForegroundWindow")
)

const (
	errAlreadyExists = 183
	swRestore        = 9
)

// SingleInstanceGuard holds the OS-level named mutex so only one AGOV Cloud process runs at a time.
// SingleInstanceGuard 持有系统级命名互斥锁，确保同一用户会话内仅运行一个 AGOV Cloud 实例。
type SingleInstanceGuard struct {
	handle  uintptr
	urlFile string
}

// acquireSingleInstance tries to acquire the named Windows mutex before opening SQLite.
// If another instance is already running, it returns (nil, existingURL, true, nil).
// acquireSingleInstance 在打开 SQLite 前尝试获取 Windows 命名互斥锁；
// 若已有实例运行，返回 (nil, existingURL, true, nil) 供调用方唤起旧窗口并退出。
func acquireSingleInstance(dataDir, mutexName string) (*SingleInstanceGuard, string, bool, error) {
	urlFile := filepath.Join(dataDir, "instance.url")
	namePtr, err := syscall.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, "", false, err
	}
	h, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(namePtr)))
	if h == 0 {
		return nil, "", false, callErr
	}
	if callErr == syscall.Errno(errAlreadyExists) {
		_, _, _ = procCloseHandle.Call(h)
		existingURL := strings.TrimSpace(readFileString(urlFile))
		return nil, existingURL, true, nil
	}
	return &SingleInstanceGuard{handle: h, urlFile: urlFile}, "", false, nil
}

// WriteURL persists the active HTTP URL so a second launch can focus or reopen the UI.
// WriteURL 持久化当前实例监听地址，便于重复启动时直接唤起或重新打开界面。
func (g *SingleInstanceGuard) WriteURL(url string) {
	if g == nil || g.urlFile == "" {
		return
	}
	_ = os.WriteFile(g.urlFile, []byte(url), 0o600)
}

// Close releases the OS mutex and removes the temporary URL file.
// Close 释放系统互斥锁并清理临时地址文件。
func (g *SingleInstanceGuard) Close() {
	if g == nil {
		return
	}
	if g.urlFile != "" {
		_ = os.Remove(g.urlFile)
	}
	if g.handle != 0 {
		_, _, _ = procCloseHandle.Call(g.handle)
		g.handle = 0
	}
}

func readFileString(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

// focusExistingInstance brings an existing AGOV Cloud window to the foreground,
// or opens a new browser/app window pointing to existingURL if the window was closed.
// focusExistingInstance 尝试将已运行的 AGOV Cloud 窗口置顶唤起；若窗口已关闭但服务存活，则重新打开界面。
func focusExistingInstance(existingURL string) {
	if bringWindowToFront("AGOV Cloud") {
		return
	}
	if existingURL == "" {
		existingURL = "http://127.0.0.1:18820"
	}
	cli := &http.Client{Timeout: 1500 * time.Millisecond}
	if resp, err := cli.Get(strings.TrimRight(existingURL, "/") + "/api/health"); err == nil {
		resp.Body.Close()
		openDesktopWindow(existingURL)
	}
}

func bringWindowToFront(titleSubstr string) bool {
	found := false
	buf := make([]uint16, 256)
	cb := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n > 0 {
			title := syscall.UTF16ToString(buf[:n])
			if strings.Contains(title, titleSubstr) {
				_, _, _ = procShowWindow.Call(hwnd, swRestore)
				_, _, _ = procSetForegroundWin.Call(hwnd)
				found = true
				return 0 // stop enumeration
			}
		}
		return 1
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	return found
}

// closeStaleAppWindows 关闭标题包含 titleSubstr 的残留应用窗口。
// 场景：上次进程异常退出/更新重启后，Edge --app 窗口仍残留在桌面（页面已连不上后端，
// 用户看到的就是"卡死"的旧界面）。新实例启动时先关掉它们，保证始终只有一个 UI 窗口。
func closeStaleAppWindows(titleSubstr string) int {
	if titleSubstr == "" {
		return 0
	}
	procPostMessageW := modUser32.NewProc("PostMessageW")
	const wmClose = 0x0010
	closed := 0
	buf := make([]uint16, 256)
	cb := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n > 0 {
			title := syscall.UTF16ToString(buf[:n])
			if strings.Contains(title, titleSubstr) {
				_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
				closed++
			}
		}
		return 1
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	return closed
}
