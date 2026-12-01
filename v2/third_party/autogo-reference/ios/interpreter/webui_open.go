package main

import (
	"fmt"
	"time"

	"github.com/Dasongzi1366/AutoGo/core"
)

func debugWebUIWindow() (func(string) error, func()) {
	return func(string) error {
		bundleID := core.AppSelfBundleID()
		if bundleID == "" || !core.AppLaunch(bundleID) {
			return fmt.Errorf("无法打开 AutoGo 应用")
		}
		time.Sleep(100 * time.Millisecond)
		core.NotifyPost("com.autogo.webview.show")
		return nil
	}, func() { core.NotifyPost("com.autogo.webview.close") }
}
