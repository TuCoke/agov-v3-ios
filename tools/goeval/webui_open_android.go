package main

import (
	"gomaton.dev/sdk/core"
	webui "autogov.dev/goeval/webui/runtime"
)

func debugWebUIWindow() (func(string) error, func()) {
	browser := webui.NewAndroidBrowser(core.Shell)
	return browser.Show, browser.Hide
}
