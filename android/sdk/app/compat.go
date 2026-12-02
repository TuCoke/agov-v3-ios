//go:build android

package app

import (
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"

	"gomaton.dev/sdk/internal/bridge"
)

func GetName(packageName string) string {
	if packageName == "" || strings.ContainsAny(packageName, " \t\r\n") {
		return ""
	}
	reply, ok := bridge.Exec("pkg.label " + packageName)
	if !ok {
		return ""
	}
	label, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(reply, "ok "))
	if err != nil {
		return ""
	}
	return string(label)
}

func GetVersion(packageName string) string { return Version(packageName) }
func GetList(includeSystemApps bool) []AppInfo {
	reply, ok := bridge.Exec("pkg.list " + strconv.FormatBool(includeSystemApps))
	if !ok || !strings.HasPrefix(reply, "ok ") {
		return nil
	}
	var apps []AppInfo
	if json.Unmarshal([]byte(reply[3:]), &apps) != nil {
		return nil
	}
	for i := range apps {
		apps[i].Label = apps[i].AppName
	}
	return apps
}
func IsInstalled(packageName string) bool { return Installed(packageName) }
