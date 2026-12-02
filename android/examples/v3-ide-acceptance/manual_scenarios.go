package main

import (
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/uiacc"
	"log"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"gomaton.dev/sdk/vdisplay"
)

func runLandlordOnly() error {
	var games []app.AppInfo
	for _, game := range app.GetList(false) {
		if !strings.Contains(game.AppName, "斗地主") {
			continue
		}
		if game.AppName == "欢乐斗地主" {
			games = []app.AppInfo{game}
			break
		}
		games = append(games, game)
	}
	if len(games) != 1 {
		return fmt.Errorf("未能唯一确定手机上的斗地主应用，匹配到 %d 个", len(games))
	}
	game := games[0]
	log.Printf("打开 %s（%s）", game.AppName, game.PackageName)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	// 游戏以横屏输出。让采集缓冲区与游戏同向，避免 Android 先把横屏画面缩入竖屏缓冲区。
	screen := vdisplay.Create(1920, 1080, 240)
	if screen == nil {
		return fmt.Errorf("创建游戏副屏失败")
	}
	defer screen.Destroy()
	if err := openOnDisplay(screen, game.PackageName); err != nil {
		return err
	}
	screen.SetTitle(fmt.Sprintf("%s · ID %d", game.AppName, screen.GetDisplayId()))
	screen.SetPreviewWindowSize(540, 960)
	// 竖持手机时旋转预览；游戏内部仍按 1920 × 1080 绘制。
	primaryWidth, primaryHeight, _, _ := device.GetDisplayInfo(0)
	if primaryWidth > primaryHeight {
		screen.SetPreviewWindowSize(960, 540)
	}
	screen.ShowPreviewWindow(primaryHeight >= primaryWidth)
	<-stop
	return nil
}

// 保留此前的浏览器、日历和抖音联测，当前入口不调用。
func run() error {
	const width, height, dpi = 1080, 1920, 240
	const browser = "com.android.browser"

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	// 本机 MIUI 限制 shell 注入，使用已获 Magisk 授权的副屏输入进程。
	// if err := os.Setenv("AGOV_PREVIEW_ROOT_INPUT", "1"); err != nil {
	// 	return err
	// }
	screen := vdisplay.Create(width, height, dpi)
	if screen == nil {
		return fmt.Errorf("创建浏览器副屏失败")
	}
	defer screen.Destroy()
	id := screen.GetDisplayId()
	if id <= 0 {
		return fmt.Errorf("副屏 ID 无效: %d", id)
	}
	log.Printf("已创建副屏 displayId=%d，%d × %d，DPI=%d", id, width, height, dpi)
	// 在预览开始连续取帧前申请两块屏幕，分别保留创建回执。
	douyin := vdisplay.Create(width, height, dpi)
	if douyin == nil {
		log.Printf("创建抖音副屏失败 (%dx%d @ %d DPI)", width, height, dpi)
	} else {
		defer douyin.Destroy()
	}
	if err := openOnDisplay(screen, browser); err != nil {
		return err
	}
	screen.SetTitle(fmt.Sprintf("浏览器 · %d × %d · ID %d", width, height, id))
	screen.SetPreviewWindowSize(540, 960)
	screen.ShowPreviewWindow(false)
	log.Print("已请求显示预览，可在手机预览内点击、滑动和旋转")
	if out, err := exec.Command("/system/bin/am", "start", "-W", "--display", "0", "-a", "android.intent.action.MAIN", "-c", "android.intent.category.LAUNCHER", "-p", "com.android.calendar").CombinedOutput(); err != nil {
		return fmt.Errorf("打开主屏日历: %v %s", err, out)
	}
	if err := browse(id, browser); err != nil {
		log.Printf("浏览流程停止: %v", err)
	}
	// 第二块副屏独立启动，失败时仍保留浏览器供测试。
	if douyin != nil {
		douyinID := douyin.GetDisplayId()
		const pkg = "com.ss.android.ugc.aweme"
		if launchErr := openOnDisplay(douyin, pkg); launchErr != nil {
			log.Printf("抖音启动失败：displayId=%d，包名=%s: %v", douyinID, pkg, launchErr)

		} else {

			douyin.SetTitle(fmt.Sprintf("抖音 · ID %d", douyinID))
			douyin.SetPreviewWindowSize(480, 854)
			douyin.SetPreviewWindowPos(50, 1200)
			douyin.ShowPreviewWindow(false)
			log.Printf("已请求显示两个预览：浏览器 displayId=%d，抖音 displayId=%d", id, douyinID)
		}
	}
	<-stop
	return nil
}

// 两块副屏共用这个入口。传包名，让 SDK 优先把已有任务移动到目标屏。
// 找不到可迁移任务时才按启动页打开。跨屏配置变化仍可能让 Android 重建 Activity。
func openOnDisplay(screen *vdisplay.Vdisplay, pkg string) error {
	id := screen.GetDisplayId()
	log.Printf("在副屏 %d 打开 %s（优先迁移已有任务）", id, pkg)
	if !screen.LaunchApp(pkg) {
		return fmt.Errorf("副屏 %d 打开 %s 失败", id, pkg)
	}
	return nil
}
func browse(id int, browser string) error {
	for _, labels := range [][]string{{"我的"}, {"主页", "首页"}} {
		deadline := time.Now().Add(10 * time.Second)
		clicked := false
		for time.Now().Before(deadline) && !clicked {
			nodes := uiacc.New(id).PackageName(browser).Find()
			for _, n := range nodes {
				for _, label := range labels {
					if n.GetText() != label && n.GetDesc() != label {
						continue
					}
					if !n.Click() {
						log.Printf("节点未接受点击 %s id=%s bounds=%v", label, n.GetId(), n.GetBounds())
						continue
					}
					log.Printf("副屏 %d 已点击 %s", id, label)
					clicked = true
					break
				}
				if clicked {
					break
				}
			}
			time.Sleep(350 * time.Millisecond)
		}
		if !clicked {
			return fmt.Errorf("副屏 %d 未找到 %v", id, labels)
		}
	}
	query := "https://www.baidu.com/s?wd=" + url.QueryEscape("杭州天气")
	output, err := exec.Command("/system/bin/am", "start", "--display", strconv.Itoa(id), "-a", "android.intent.action.VIEW", "-d", query, "-p", browser).CombinedOutput()
	if err != nil {
		return fmt.Errorf("打开搜索结果: %w (%s)", err, output)
	}
	log.Printf("副屏 %d 已请求打开杭州天气搜索结果: %s", id, output)
	until := time.Now().Add(15 * time.Second)
	for time.Now().Before(until) {
		for _, n := range uiacc.New(id).PackageName(browser).Find() {
			if strings.Contains(n.GetText()+n.GetDesc(), "杭州天气") {
				log.Print("浏览器节点已显示杭州天气")
				return nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("搜索已提交，但页面尚未确认显示杭州天气")
}
