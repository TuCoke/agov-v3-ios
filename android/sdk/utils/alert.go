package utils

import (
	"os"

	"gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/internal/dev"
	"gomaton.dev/sdk/internal/scriptalert"
)

func Alert(title, content, btn1Text, btn2Text string) int {
	return scriptalert.Alert(title, content, btn1Text, btn2Text)
}
func InputAlert(title, content, placeholder, defaultText, btn1Text, btn2Text string) (string, bool) {
	if os.Getenv("APPPID") == "" {
		return "", false
	}
	return apkctl.InputAlert(title, content, placeholder, defaultText, btn1Text, btn2Text)
}
func Shell(cmd string) string { out, _ := dev.Shell(cmd); return out }
