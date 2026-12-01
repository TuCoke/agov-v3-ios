package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"

	"github.com/Dasongzi1366/AutoGo/apkctl"
	"github.com/Dasongzi1366/AutoGo/webui"
)

//go:embed webui/ui.html all:webui/static
var _webuiAssets embed.FS

func _showUi() {
	assets, err := fs.Sub(_webuiAssets, "webui")
	if err != nil {
		fmt.Fprintln(os.Stderr, "AutoGo WebUI:", err)
		return
	}
	if os.Getenv("APPPID") != "" {
		err = webui.Run(assets, _bindAutoGoWebUI, func(url string) error {
			apkctl.ShowUI(url)
			return nil
		}, apkctl.CloseUI)
	} else {
		var browser webui.AndroidBrowser
		err = webui.Run(assets, _bindAutoGoWebUI, browser.Show, browser.Hide)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "AutoGo WebUI:", err)
	}
}
