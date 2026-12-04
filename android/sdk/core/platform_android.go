package core

import (
	"strconv"
	"strings"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/ime"
	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/rhino"
	"gomaton.dev/sdk/utils"
	"gomaton.dev/sdk/vdisplay"
)

var SdkInt = device.SdkInt

type VdisplayInfo struct {
	DisplayId  int
	TopPackage string
}
type AppInfo struct {
	PackageName, AppName, VersionName, VersionCode string
	IsSystemApp, Enabled                           bool
}
type Notification struct{ PackageName, ID, Tag, Title, Text string }

func AppGetList(includeSystemApps bool) []AppInfo {
	var list []AppInfo
	for _, a := range app.GetList(includeSystemApps) {
		list = append(list, AppInfo{a.PackageName, a.AppName, a.VersionName, a.VersionCode, a.IsSystemApp, a.Enabled})
	}
	return list
}
func GetNotification() []Notification {
	var list []Notification
	for _, n := range device.GetNotification() {
		list = append(list, Notification{n.PackageName, n.Id, n.Tag, n.Title, n.Text})
	}
	return list
}
func VdisplayCreate(width, height, dpi int) int {
	return vdisplay.Create(width, height, dpi).GetDisplayId()
}
func VdisplayDestroy(displayId int) {
	if v := vdisplay.Lookup(displayId); v != nil {
		if err := v.DestroyWithError(); err == nil {
			bitmaps.Lock()
			delete(Capimg, displayId)
			bitmaps.Unlock()
		}
	}
}
func VdisplayGetList() []VdisplayInfo {
	var list []VdisplayInfo
	for _, info := range vdisplay.GetList() {
		list = append(list, VdisplayInfo(info))
	}
	return list
}
func I2s(i int) string { return strconv.Itoa(i) }
func S2i(s string) int { i, _ := strconv.Atoi(strings.TrimSpace(s)); return i }
func RhingEval(contextId, script string) string {
	if script == "" {
		return ""
	}
	engine.RLock()
	defer engine.RUnlock()
	if engine.generation != 0 {
		return externalEval(contextId, script, engine.generation)
	}
	return rhino.Eval(contextId, script)
}
func LogI(label, message string) { utils.LogI(label, message) }
func LogE(label, message string) { utils.LogE(label, message) }
func Alert(title, content, btn1Text, btn2Text string) int {
	return utils.Alert(title, content, btn1Text, btn2Text)
}
func Toast(message string, x, y, duration int) { utils.Toast(message, x, y, duration) }
func Random(min, max int) int {
	if min > max {
		min, max = max, min
	}
	if max-min+1 <= 0 {
		return min
	}
	return utils.Random(min, max)
}
func AppLaunch(packageName string, displayId int) bool {
	if displayId == 0 {
		return app.Launch(packageName)
	}
	v := vdisplay.Lookup(displayId)
	return v != nil && v.LaunchApp(packageName)
}
func AppGetIcon(packageName string) []byte { return app.GetIcon(packageName) }
func DeviceGetDisplayInfo(displayId int) (int, int, int, int) {
	return bridge.DisplayInfo(displayId)
}
func DeviceSetDisplayPower(on bool)                 { device.SetDisplayPower(on) }
func ImeGetClipText() string                        { return ime.GetClipText() }
func ImeSetClipText(text string) bool               { return ime.SetClipText(text) }
func MotionTouchDown(x, y, fingerID, displayId int) { motion.TouchDown(x, y, fingerID, displayId) }
func MotionTouchMove(x, y, fingerID, displayId int) { motion.TouchMove(x, y, fingerID, displayId) }
func MotionTouchUp(x, y, fingerID, displayId int)   { motion.TouchUp(x, y, fingerID, displayId) }
func MotionSwipe(x1, y1, x2, y2, duration, fingerID, displayId int) {
	motion.Swipe(x1, y1, x2, y2, duration, fingerID, displayId)
}
func MotionSwipe2(x1, y1, x2, y2, duration, fingerID, displayId int) {
	motion.Swipe2(x1, y1, x2, y2, duration, fingerID, displayId)
}
func MotionKeyAction(code, displayId int)     { motion.KeyAction(code, displayId) }
func MotionKeyActionDown(code, displayId int) { motion.KeyActionDown(code, displayId) }
func MotionKeyActionUp(code, displayId int)   { motion.KeyActionUp(code, displayId) }
