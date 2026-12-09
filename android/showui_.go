package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"

	"gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/core"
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
		err = _runAutoGoWebUI(assets, func(url string) error {
			apkctl.ShowUI(url)
			return nil
		}, apkctl.CloseUI)
	} else {
		browser := _newAutoGoWebUIBrowser(core.Shell)
		err = _runAutoGoWebUI(assets, browser.Show, browser.Hide)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "AutoGo WebUI:", err)
	}
}
