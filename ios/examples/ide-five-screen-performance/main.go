package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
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
	screenDPI = 240
)

type target struct {
	name, bundle string
	process      string
	installPath  string
}

type slot struct{ x, y, percent int }
type screen struct {
	v      *vdisplay.Vdisplay
	target target
}

func main() {
	if err := runVirtualDisplayPerformance(); err != nil {
		fmt.Println("[FAIL]", err)
		os.Exit(1)
	}
}

func runVirtualDisplayPerformance() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	width, height, scale, _ := device.GetDisplayInfo()
	if width <= 0 || height <= 0 || scale <= 0 {
		return fmt.Errorf("无效的主屏尺寸：%d×%d scale=%d", width, height, scale)
	}
	if !device.IsScreenUnlock() {
		return fmt.Errorf("请正常解锁后再运行；脚本不会自动解锁")
	}
	device.KeepScreenOn()
	fmt.Printf("[设备] %s / iOS %s，主屏 %d×%d，scale=%d\n", device.Model, device.Release, width, height, scale)
	fmt.Println("[源码] v4 bcad904；实现来自 agent-cgo-v4/ios/sdk，项目 sdk 仅供补全")
	// 本轮只测副屏和性能。整体 SDK 检查保留在 sdk_checks.go，暂不调用。
	//runSDKChecks(ctx, &acceptance{})
	perf, err := newPerformanceMonitor()
	if err != nil {
		return fmt.Errorf("性能报告初始化失败：%w", err)
	}
	defer perf.close()
	fmt.Println("[基线] 先记录15秒尚未创建本次副屏时的脚本开销，随后按 targets.go 启动")
	if !perf.measureFor(ctx, "baseline", nil, 15*time.Second) {
		return nil
	}

	// 对齐AutoGo：由SDK统一执行首次冷启动，不再在脚本层提前ForceStop。
	fmt.Println("[启动模式] 首次启动由SDK结束目标旧进程后创建副屏；已成功的同屏会话复用，不自动反复重启")
	targets := resolveTargets()
	fmt.Printf("[目标数量] 本次启用 %d 个，以 targets.go 中未注释项为准\n", len(targets))
	if len(targets) == 0 {
		return fmt.Errorf("targets.go 没有启用任何目标")
	}
	// 源分辨率不变，五个预览分两列三行，避免一列放不下而相互覆盖。
	screenWidth, screenHeight := width, height
	slots, err := layout(width, height, scale, screenWidth, screenHeight, len(targets))
	if err != nil {
		return err
	}
	var screens []screen
	defer func() {
		for i := len(screens) - 1; i >= 0; i-- {
			screens[i].v.HidePreviewWindow()
			screens[i].v.Destroy()
		}
		fmt.Println("[结束] 仅清理本次创建的副屏，不强停目标 App")
	}()

	for i, t := range targets {
		if ctx.Err() != nil {
			return nil
		}
		if t.bundle == "" || !app.IsInstalled(t.bundle) {
			fmt.Printf("[跳过] %s 未安装或安装信息不可读：%s\n", t.name, t.bundle)
			continue
		}
		v := vdisplay.Create(screenWidth, screenHeight, screenDPI)
		if v == nil {
			fmt.Printf("[失败] %s 副屏创建失败\n", t.name)
			continue
		}
		id := v.GetDisplayId()
		fmt.Printf("[启动] %s → displayId=%d\n", t.name, id)
		if !v.LaunchApp(t.bundle) {
			v.HidePreviewWindow()
			v.Destroy()
			fmt.Printf("[失败] %s 冷启动没有有效渲染来源，已释放 displayId=%d；详见前面的启动阶段错误，不自动再次重启\n", t.name, id)
			continue
		}
		frame := images.CaptureScreen(0, 0, 0, 0, id)
		if frame == nil || frame.Bounds().Empty() {
			v.HidePreviewWindow()
			v.Destroy()
			fmt.Printf("[失败] %s 已收到启动回执，但没有有效像素；已释放 displayId=%d\n", t.name, id)
			continue
		}
		fmt.Printf("[取帧信息] %s displayId=%d，实际像素=%v，PID=%d；内容和触摸仍需人工确认\n", t.name, id, frame.Bounds().Size(), targetPID(t))
		// 成功后按实际已打开数量安排布局；第一个 App 失败时，第二个不留空位。
		p := slots[len(screens)]
		v.SetTitle(fmt.Sprintf("%s#%d %d×%d", t.name, id, screenWidth, screenHeight))
		v.SetPreviewWindowSize(p.percent)
		v.SetPreviewWindowPos(p.x, p.y)
		label := t.name
		v.SetTouchCallback(func(x, y, action, displayID int) {
			// 只观察，不在回调里重复注入，否则一次触摸可能点击两次。
			// 原生远程视图未必产生宿主回调，事件数不能作为目标执行回执。
			if action != vdisplay.ActionMove {
				fmt.Printf("[回调] %s displayId=%d action=%d (%d,%d)\n", label, displayID, action, x, y)
			}
		})
		v.ShowPreviewWindow()
		screens = append(screens, screen{v: v, target: t})
		// 暂不调用 screenshotCheck、nodeCheck 或 calculatorClicks，避免干扰性能负载。
		perf.sample(fmt.Sprintf("opening-%d", len(screens)), screens, false)
		fmt.Printf("[窗口 %d] %s displayId=%d，源 %d×%d，缩放 %d%%，位置 (%d,%d)\n", i+1, t.name, id, screenWidth, screenHeight, p.percent, p.x, p.y)
		if !pause(ctx, time.Second) {
			return nil
		}
	}
	if len(screens) == 0 {
		return fmt.Errorf("没有成功打开副屏，不能开始性能验收")
	}
	fmt.Println("[测试范围] 仅虚拟屏幕与性能统计；不自动查节点、识别、点击或滑动")
	fmt.Printf("[就绪] 成功打开 %d/%d 个副屏；可手动点击、滑动、放大/还原\n", len(screens), len(targets))
	perf.recordSetup(len(targets), screens)
	fmt.Println("[性能] 前30秒为预热，之后每5秒采样；每30秒额外检查各屏64×64区域，每60秒输出阶段汇总。建议保持相同页面15分钟")
	fmt.Println("[保持运行] 不自动退出；需要结束时点击 IDE 停止按钮")
	if !perf.measureFor(ctx, "warmup", screens, 30*time.Second) {
		return nil
	}
	perf.beginSteady()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			perf.sample("steady", screens, perf.steadySamples%6 == 0)
		}
	}
}

// SDK 位置单位是主屏像素，大小单位是源画面的百分比。
// 原生标题栏为 32 UIKit points，计算时换成像素，避免上下窗口相互遮挡。
func layout(width, height, scale, sourceW, sourceH, count int) ([]slot, error) {
	if count < 1 || width <= 0 || height <= 0 || scale <= 0 || sourceW <= 0 || sourceH <= 0 {
		return nil, fmt.Errorf("无效的预览布局参数")
	}
	// 右侧留 4 points 边距，窗口之间留 8 points；上下避开刘海和 Home 指示条。
	margin, gap := 4*scale, 8*scale
	top, bottom, bar := 60*scale, 44*scale, 32*scale
	usableW := width - 2*margin
	cols := 1
	if count > 3 {
		cols = 2
	}
	rows := (count + cols - 1) / cols
	cellH := (height - top - bottom - (rows-1)*gap) / rows
	cellW := (usableW - (cols-1)*gap) / cols
	// 原生预览最小宽度为 96 points，标题栏高度也计入每一行。
	if cellW < 96*scale || cellH <= bar {
		return nil, fmt.Errorf("主屏 %d×%d 无法容纳 %d 个预览", width, height, count)
	}
	percent := min(90, min(cellW*100/sourceW, (cellH-bar)*100/sourceH))
	if percent < 10 {
		return nil, fmt.Errorf("主屏 %d×%d 无法容纳 %d 个最小预览", width, height, count)
	}
	// 向上取整留足像素，防止小数宽度使预览右边缘溢出。
	previewW := max(96*scale, (sourceW*percent+99)/100)
	previewH := bar + (sourceH*percent+99)/100
	x := width - margin - previewW
	result := make([]slot, count)
	for i := range result {
		y := top + (i/cols)*(cellH+gap) + (cellH-previewH)/2
		result[i] = slot{x: x - (i%cols)*(cellW+gap), y: y, percent: percent}
	}
	return result, nil
}

// 只使用目标 displayId 的节点坐标。不会向 displayId=0 注入。
// 代码操作需要预览可见且未被另一个窗口遮挡。
func calculatorClicks(ctx context.Context, v *vdisplay.Vdisplay) error {
	id := v.GetDisplayId()
	if id <= 0 {
		return fmt.Errorf("无效副屏 ID")
	}
	u := uiacc.New(id)
	if u == nil {
		return fmt.Errorf("无法创建计算器节点采集器")
	}
	defer u.Release()
	clear := u.Text("全部清除").FindOnce()
	if clear == nil {
		clear = u.Text("清除").FindOnce()
	}
	if clear == nil || !clear.Click() {
		return fmt.Errorf("未找到清除节点或点击失败（当前示例使用中文计算器）")
	}
	for _, digit := range []string{"7", "8"} {
		n := u.Text(digit).WaitFor(3000)
		if n == nil {
			return fmt.Errorf("未找到数字 %s", digit)
		}
		b := n.GetBounds()
		motion.Click(b.CenterX, b.CenterY, 0, id)
		if !pause(ctx, 300*time.Millisecond) {
			return ctx.Err()
		}
	}
	if !waitValue(ctx, u, "78") {
		return fmt.Errorf("点击后结果不是 78")
	}
	result := u.Text("结果").FindOnce()
	if result == nil {
		return fmt.Errorf("缺少结果节点")
	}
	b := result.GetBounds()
	motion.Swipe(b.Right-30, b.CenterY, b.Left+30, b.CenterY, 500, 0, id)
	if !waitValue(ctx, u, "7") {
		return fmt.Errorf("滑动后结果不是 7")
	}
	fmt.Printf("[代码点击通过] displayId=%d，计算器结果 78 → 7\n", id)
	return nil
}

func waitValue(ctx context.Context, u *uiacc.Uiacc, want string) bool {
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		if n := u.Text("结果").FindOnce(); n != nil && n.GetDesc() == want {
			return true
		}
		if !pause(ctx, 100*time.Millisecond) {
			return false
		}
	}
	return false
}
func pause(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
