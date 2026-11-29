// 无障碍开关（对标 AutoGo app.EnableAccessibility / DisableAccessibility）。
package app

import (
	"gomaton.dev/sdk/internal/dev"
)

const accService = "com.autogov.launcher/com.autogov.launcher.AutomationService"

// EnableAccessibility 启用本 SDK 的无障碍服务（需要 shell/WRITE_SECURE_SETTINGS）。
func EnableAccessibility() bool {
	if _, err := dev.Shell("settings put secure enabled_accessibility_services " + accService); err != nil {
		return false
	}
	_, err := dev.Shell("settings put secure accessibility_enabled 1")
	return err == nil
}

// DisableAccessibility 关闭无障碍服务。
func DisableAccessibility() bool {
	_, err := dev.Shell("settings put secure enabled_accessibility_services ''")
	if err != nil {
		return false
	}
	_, err = dev.Shell("settings put secure accessibility_enabled 0")
	return err == nil
}
