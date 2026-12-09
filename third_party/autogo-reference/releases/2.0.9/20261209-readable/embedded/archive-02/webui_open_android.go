package main

import (
	"github.com/Dasongzi1366/AutoGo/core"
	webui "app/webui/runtime"
)

func debugWebUIWindow() (func(string) error, func()) {
	browser := webui.NewAndroidBrowser(core.Shell)
	return browser.Show, browser.Hide
}
