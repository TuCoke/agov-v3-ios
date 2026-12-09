package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/Dasongzi1366/AutoGo/core"
)

//go:embed webui/ui.html all:webui/static
var _webuiAssets embed.FS

func _showUi() {
	assets, err := fs.Sub(_webuiAssets, "webui")
	if err == nil {
		err = _runAutoGoWebUI(assets, func(string) error {
			bundleID := core.AppSelfBundleID()
			if bundleID == "" || !core.AppLaunch(bundleID) {
				return fmt.Errorf("无法打开 AutoGo 应用")
			}
			time.Sleep(100 * time.Millisecond)
			core.NotifyPost("com.autogo.webview.show")
			return nil
		}, func() { core.NotifyPost("com.autogo.webview.close") })
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "AutoGo WebUI:", err)
	}
}
