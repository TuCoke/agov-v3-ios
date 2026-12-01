package main

import "github.com/Dasongzi1366/AutoGo/webui"

func debugWebUIWindow() (func(string) error, func()) {
	var browser webui.AndroidBrowser
	return browser.Show, browser.Hide
}
