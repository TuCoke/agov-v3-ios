package main

import (
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/vdisplay"
	"strings"
	"time"
)

const (
	screenWidth  = 720
	screenHeight = 1280
	screenDPI    = 320
	keepAlive    = 120 * time.Second
)

type target struct {
	pkg  string
	name string
}

func main() {
	fmt.Printf("设备: %s %s，Android %s (API %d)\n",
		device.Brand, device.Model, device.Release, device.SdkInt)

	targets := findDouyin()
	for _, extra := range []target{
		{"com.miui.calculator", "计算器"},
		{"com.android.calendar", "日历"},
		{"com.android.deskclock", "时钟"},
		{"com.android.settings", "设置"},
	} {
		if app.IsInstalled(extra.pkg) {
			targets = append(targets, extra)
		} else {
			fmt.Printf("跳过未安装的 %s（%s）\n", extra.name, extra.pkg)
		}
	}
	if len(targets) == 0 {
		fmt.Println("没有可测试的应用")
		return
	}

	// 给状态栏、预览标题栏和底部导航留出空间。
	w, h, _, _ := device.GetDisplayInfo(0)
	if w <= 0 || h <= 0 {
		w, h = 1080, 2400
	}
	const gap, top, bottom, titleHeight = 12, 100, 100, 64
	cols := min(3, len(targets))
	rows := (len(targets) + cols - 1) / cols
	cellW := max(1, (w-gap)/cols)
	cellH := max(1, (h-top-bottom)/rows)
	previewWidth := max(1, min(300, cellW-gap, (cellH-gap-titleHeight)*screenWidth/screenHeight))
	percent := max(10, min(99, previewWidth*100/screenWidth))
	previewHeight := screenHeight * percent / 100
	var screens []*vdisplay.Vdisplay
	defer func() {
		for _, v := range screens {
			v.HidePreviewWindow()
			v.Destroy()
		}
	}()

	for i, t := range targets {
		v := vdisplay.Create(screenWidth, screenHeight, screenDPI)
		if v == nil {
			fmt.Printf("[%d] %s 创建虚拟屏失败，跳过\n", i+1, t.name)
			continue
		}
		id := v.GetDisplayId()
		if !v.LaunchApp(t.pkg) {
			fmt.Printf("[%d] %s (%s) 启动失败，释放 displayId=%d\n", i+1, t.name, t.pkg, id)
			v.Destroy()
			continue
		}
		slot := len(screens)
		screens = append(screens, v)
		x := gap + (slot%cols)*cellW
		y := top + (slot/cols)*(previewHeight+titleHeight+gap)
		v.SetTitle(fmt.Sprintf("%s - display %d", t.name, id))
		v.SetPreviewWindowSize(percent)
		v.SetPreviewWindowPos(x, y)
		name := t.name
		v.SetTouchCallback(func(x, y, action, displayId int) {
			fmt.Printf("[%s] 触控 (%d,%d) action=%d displayId=%d\n", name, x, y, action, displayId)
		})
		v.ShowPreviewWindow()
		fmt.Printf("[%d] %s (%s) 已启动，displayId=%d，副屏 %d×%d，预览位置 (%d,%d)\n",
			i+1, t.name, t.pkg, id, screenWidth, screenHeight, x, y)
	}

	if len(screens) == 0 {
		fmt.Println("没有成功启动应用的副屏")
		return
	}

	fmt.Printf("%d 块虚拟屏运行中（各自一个预览窗），保持 %d 秒…\n",
		len(screens), int(keepAlive.Seconds()))
	time.Sleep(keepAlive)
	fmt.Println("结束")
}

// findDouyin 返回设备上已安装的抖音类应用。
func findDouyin() []target {
	known := []target{
		{"com.ss.android.ugc.aweme", "抖音"},
		{"com.ss.android.ugc.aweme.lite", "抖音极速版"},
		{"com.ss.android.ugc.live", "抖音火山版"},
	}
	var result []target
	seen := map[string]bool{}

	add := func(t target) {
		if seen[t.pkg] || !app.IsInstalled(t.pkg) {
			return
		}
		seen[t.pkg] = true
		result = append(result, t)
	}

	for _, t := range known {
		add(t)
	}
	for _, info := range app.GetList(false) {
		pkg := strings.ToLower(info.PackageName)
		if strings.Contains(pkg, "aweme") || strings.Contains(info.AppName, "抖音") {
			name := info.AppName
			if name == "" {
				name = info.PackageName
			}
			add(target{info.PackageName, name})
		}
	}
	return result
}
