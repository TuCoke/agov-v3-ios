package main

import (
	"bufio"
	"context"
	_ "embed"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
)

const (
	width       = 1920
	height      = 1080
	dpi         = 240
	previewTime = 90 * time.Second
)

// 测试控件只在指定副屏内显示，用于回报实际收到的触摸事件。
//
//go:embed testdata/input-probe.dex
var probeDEX []byte

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := testVirtualDisplay(ctx); err != nil {
		if ctx.Err() != nil {
			log.Print("测试已停止")
			return
		}
		log.Printf("[FAIL] %v", err)
		os.Exit(1)
	}
}

func testVirtualDisplay(ctx context.Context) error {
	w, h, _, _ := device.GetDisplayInfo(0)
	log.Printf("设备 %s %s，API %d，主屏 %d × %d", device.Brand, device.Model, device.SdkInt, w, h)
	screen := vdisplay.Create(width, height, dpi)
	if screen == nil {
		return fmt.Errorf("创建副屏失败")
	}
	id := screen.GetDisplayId()
	if id <= 0 {
		screen.Destroy()
		return fmt.Errorf("无效副屏 ID %d", id)
	}
	// 交互和截图都使用新创建的 id。
	err := func() error {
		defer screen.Destroy()
		log.Printf("[PASS] 创建副屏 displayId=%d，目标 %d × %d，DPI %d", id, width, height, dpi)
		if err := testInput(ctx, id); err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		game, err := landlordApp()
		if err != nil {
			return err
		}
		log.Printf("打开 %s（%s），displayId=%d", game.AppName, game.PackageName, id)
		if !screen.LaunchApp(game.PackageName) {
			return fmt.Errorf("副屏 %d 启动 %s 失败", id, game.PackageName)
		}
		screen.SetTitle(fmt.Sprintf("%s · 副屏 %d · %d × %d", game.AppName, id, width, height))
		screen.ShowPreviewWindow(h > w)
		defer screen.HidePreviewWindow()
		log.Printf("[手测] 已请求显示预览。可试旋转、全屏、还原和滑动；%v 后自动关闭。", previewTime)
		timer := time.NewTimer(previewTime)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			return nil
		}
	}()
	if err != nil {
		return err
	}
	if images.CaptureScreen(0, 0, 0, 0, id) != nil {
		return fmt.Errorf("副屏 %d 销毁后仍返回图像", id)
	}
	log.Printf("[PASS] 副屏 %d 已释放，验收结束", id)
	return nil
}

func landlordApp() (app.AppInfo, error) {
	var matches []app.AppInfo
	for _, info := range app.GetList(false) {
		if info.AppName == "欢乐斗地主" {
			return info, nil
		}
		if strings.Contains(info.AppName, "斗地主") {
			matches = append(matches, info)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	return app.AppInfo{}, fmt.Errorf("无法唯一确定已安装的斗地主应用，候选：%v", matches)
}

func testInput(parent context.Context, id int) error {
	ctx, cancel := context.WithTimeout(parent, 45*time.Second)
	defer cancel()
	dir, err := os.MkdirTemp("/data/local/tmp", ".agov-input-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	dex := filepath.Join(dir, "probe.dex")
	if err = os.WriteFile(dex, probeDEX, 0400); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "/system/bin/app_process", "-Djava.class.path="+dex, "/", "InputProbe", strconv.Itoa(id))
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	defer func() { cancel(); cmd.Wait() }()
	lines := bufio.NewScanner(out)
	expect := func(want string) error {
		for lines.Scan() {
			if lines.Text() == want {
				return nil
			}
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("等待副屏 %d 回执 %q：%w", id, want, err)
		}
		return fmt.Errorf("测试窗口在回执 %q 前退出，displayId=%d", want, id)
	}
	if err = expect("ready"); err != nil {
		return err
	}
	selector := uiacc.New(id).Desc("SDK secondary input probe")
	defer selector.Release()
	if selector.WaitFor(4000) == nil {
		return fmt.Errorf("副屏 %d 未找到测试控件", id)
	}
	log.Printf("[PASS] 在副屏 %d 找到测试节点", id)
	motion.Click(150, 180, 0, id)
	for _, s := range []string{fmt.Sprintf("0 0 1 %d", id), fmt.Sprintf("1 0 1 %d", id), "end 150 180"} {
		if err = expect(s); err != nil {
			return err
		}
	}
	log.Printf("[PASS] 副屏 %d 收到点击 (150,180)", id)
	motion.Swipe(150, 180, 150, 400, 250, 0, id)
	for _, s := range []string{fmt.Sprintf("0 0 1 %d", id), fmt.Sprintf("2 0 1 %d", id), fmt.Sprintf("1 0 1 %d", id), "end 150 400"} {
		if err = expect(s); err != nil {
			return err
		}
	}
	log.Printf("[PASS] 副屏 %d 收到滑动的按下、移动和抬起", id)
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline) && ctx.Err() == nil; {
		img := images.CaptureScreen(0, 0, 0, 0, id)
		if img != nil {
			b := img.Bounds()
			if b.Dx() != width || b.Dy() != height {
				return fmt.Errorf("副屏截图尺寸为 %v，预期 %d × %d", b, width, height)
			}
			// 测试控件绘制了两个相隔 120 像素的绿色方块；窗口可能有系统栏偏移。
			for y := 0; y < b.Dy(); y++ {
				for x := 0; x+120 < b.Dx(); x++ {
					c := img.NRGBAAt(x, y)
					if c.R == 0 && c.G == 136 && c.B == 80 && img.NRGBAAt(x+120, y) == c {
						log.Printf("[PASS] 副屏截图 %d × %d，测试色块坐标 (%d,%d)、(%d,%d)", b.Dx(), b.Dy(), x, y, x+120, y)
						return nil
					}
				}
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("未取得带测试色块的副屏 %d 截图", id)
}
