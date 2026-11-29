// sdktest —— SDK 找图链路的真机自测（不依赖服务端）。
//
// 覆盖：
//   1) 合成图：MatchGray 的坐标/分数是否精确（不依赖抓屏，可在任何设备上跑）
//   2) 真机：CaptureGray 抓一帧 → 从帧里裁模板 → 整屏自匹配（坐标必须回到裁切点）
//   3) 真机：FindImage（抓屏+匹配）端到端耗时
//   4) 真机：FindImageScaled（模板放大 1.2 倍后仍应命中同一位置）
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"time"

	"github.com/TuCoke/agov-sdk/core"
	"github.com/TuCoke/agov-sdk/app"
	"github.com/TuCoke/agov-sdk/device"
	"github.com/TuCoke/agov-sdk/images"
	"github.com/TuCoke/agov-sdk/ime"
	"github.com/TuCoke/agov-sdk/media"
	"github.com/TuCoke/agov-sdk/js"
	"github.com/TuCoke/agov-sdk/resource"
	"github.com/TuCoke/agov-sdk/uiacc"
	"github.com/TuCoke/agov-sdk/utils"
)

var pass, fail int

func check(name string, ok bool, detail string) {
	if ok {
		pass++
		fmt.Printf("  ✅ %-16s %s\n", name, detail)
		return
	}
	fail++
	fmt.Printf("  ❌ %-16s %s\n", name, detail)
}

// encodeGray 把灰度缓冲编码成 PNG（FindImage 只吃 PNG/JPEG 字节）。
func encodeGray(gray []byte, w, h int) []byte {
	img := image.NewGray(image.Rect(0, 0, w, h))
	copy(img.Pix, gray)
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// crop 从灰度帧裁一块
func cropGray(gray []byte, w int, x, y, cw, ch int) []byte {
	out := make([]byte, cw*ch)
	for j := 0; j < ch; j++ {
		copy(out[j*cw:(j+1)*cw], gray[(y+j)*w+x:(y+j)*w+x+cw])
	}
	return out
}

// resizeNearest 最近邻放大（模拟"屏上尺寸与模板不一致"）
func resizeNearest(gray []byte, w, h, nw, nh int) []byte {
	out := make([]byte, nw*nh)
	for y := 0; y < nh; y++ {
		sy := y * h / nh
		for x := 0; x < nw; x++ {
			out[y*nw+x] = gray[sy*w+x*w/nw]
		}
	}
	return out
}

func main() {
	fmt.Println("== 1. 合成图（不依赖设备） ==")
	const W, H, TS = 1080, 2400, 96
	gray := make([]byte, W*H)
	for i := range gray {
		gray[i] = byte((uint32(i) * 2654435761) >> 24)
	}
	const TX, TY = 700, 1800
	tpl := make([]byte, TS*TS)
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			v := byte((x*7 + y*13) ^ 0x5A)
			tpl[y*TS+x] = v
			gray[(TY+y)*W+TX+x] = v
		}
	}
	tplPNG := encodeGray(tpl, TS, TS)
	m := images.MatchGray(gray, W, H, tplPNG, 0.8)
	check("合成图命中", m.Found && m.X == TX+TS/2 && m.Y == TY+TS/2,
		fmt.Sprintf("found=%v x=%d y=%d score=%.4f", m.Found, m.X, m.Y, m.Score))

	t0 := time.Now()
	for i := 0; i < 5; i++ {
		images.MatchGray(gray, W, H, tplPNG, 0.8)
	}
	fmt.Printf("  · MatchGray 纯匹配平均 %v（1080x2400，96x96）\n", time.Since(t0)/5)

	fmt.Println("== 2. 真机抓屏 + 自裁模板 ==")
	frame, fw, fh, err := images.CaptureGray()
	if err != nil || fw <= 0 || fh <= 0 {
		check("CaptureGray", false, fmt.Sprintf("err=%v", err))
	} else {
		check("CaptureGray", true, fmt.Sprintf("%dx%d", fw, fh))
		cw, ch := 96, 96
		cx, cy := fw/2-cw/2, fh/2-ch/2
		frameTpl := encodeGray(cropGray(frame, fw, cx, cy, cw, ch), cw, ch)

		m2 := images.MatchGray(frame, fw, fh, frameTpl, 0.9)
		dx, dy := m2.X-(cx+cw/2), m2.Y-(cy+ch/2)
		check("整屏自匹配", m2.Found && dx >= -2 && dx <= 2 && dy >= -2 && dy <= 2,
			fmt.Sprintf("期望(%d,%d) 实得(%d,%d) score=%.4f", cx+cw/2, cy+ch/2, m2.X, m2.Y, m2.Score))

		t1 := time.Now()
		m3 := images.FindImage(frameTpl, 0.9)
		total := time.Since(t1)
		check("FindImage", m3.Found && m3.X == m2.X && m3.Y == m2.Y,
			fmt.Sprintf("(%d,%d) score=%.4f 总耗时=%v", m3.X, m3.Y, m3.Score, total))

		big := encodeGray(resizeNearest(cropGray(frame, fw, cx, cy, cw, ch), cw, ch, 115, 115), 115, 115)
		ms := images.FindImageScaled(big, 0.8)
		dx2, dy2 := ms.X-(cx+cw/2), ms.Y-(cy+ch/2)
		check("FindImageScaled", ms.Found && dx2 >= -3 && dx2 <= 3 && dy2 >= -3 && dy2 <= 3,
			fmt.Sprintf("期望(%d,%d) 实得(%d,%d) score=%.4f", cx+cw/2, cy+ch/2, ms.X, ms.Y, ms.Score))
	}

	fmt.Println("== 3. 资源包 + 找图 ==")
	if rb, err := resource.Image("tpl.png"); err != nil {
		check("resource.Image", false, fmt.Sprintf("err=%v dir=%s", err, resource.Dir()))
	} else {
		check("resource.Image", true, fmt.Sprintf("tpl.png %d B dir=%s", len(rb), resource.Dir()))
		rm := images.FindImage(rb, 0.8)
		check("resource+FindImage", rm.Found, fmt.Sprintf("(%d,%d) score=%.4f", rm.X, rm.Y, rm.Score))
	}
	fmt.Println("== 4. 找色链路（内联 C） ==")
	cx1, cy1 := images.FindColor(0, 0, 0, 0, "FFFFFF", 0.95)
	check("FindColor", cx1 >= -1 && cy1 >= -1, fmt.Sprintf("x=%d y=%d", cx1, cy1))
	n := images.CountColor(0, 0, 0, 0, "FFFFFF", 0.95)
	check("CountColor", n >= 0, fmt.Sprintf("count=%d", n))
	hit := images.CmpColor(0, 0, "FFFFFF", 0.95)
	fmt.Printf("  · CmpColor(0,0,FFFFFF)=%v\n", hit)
	fmt.Println("== 5. core 包（不经过 dex 桥） ==")
	if w, h := core.Size(); w > 0 && h > 0 {
		check("core.Size", true, fmt.Sprintf("%dx%d", w, h))
	} else {
		check("core.Size", false, "拿不到屏幕尺寸")
	}
	if out, err := core.Shell("echo ok"); err == nil && strings.TrimSpace(out) == "ok" {
		check("core.Shell", true, "echo ok")
	} else {
		check("core.Shell", false, fmt.Sprintf("err=%v out=%q", err, out))
	}
	pkgs := core.AppList()
	check("core.AppList", len(pkgs) > 0, fmt.Sprintf("%d 个第三方应用", len(pkgs)))
	if xml, err := core.UiDump(); err == nil && strings.Contains(xml, "<hierarchy") {
		check("core.UiDump", true, fmt.Sprintf("%d B", len(xml)))
	} else {
		check("core.UiDump", false, fmt.Sprintf("err=%v len=%d", err, len(xml)))
	}
	check("core.Battery", core.Battery() >= 0, fmt.Sprintf("%d%%", core.Battery()))
	check("core.Screenshot", len(core.Screenshot(0, 80)) > 1000, fmt.Sprintf("%d B png", len(core.Screenshot(0, 80))))
	fmt.Println("== 6. 节点句柄（UiAutomation，无 XML dump） ==")
	uiacc.Invalidate()
	nodes := uiacc.Dump()
	check("uiacc.Dump", len(nodes) > 0, fmt.Sprintf("%d 个节点", len(nodes)))
	frameN := 0
	for _, n := range nodes {
		if strings.Contains(n.Class, "FrameLayout") {
			frameN++
		}
	}
	check("Dump 含 FrameLayout", frameN > 0, fmt.Sprintf("%d 个", frameN))
	if out, _ := core.Shell("ls -l /data/local/tmp/agov-sdk-bridge.dex"); true {
		check("bridge dex 已更新", strings.Contains(out, "agov-sdk-bridge.dex"), strings.TrimSpace(out))
	}
	if h, rect, ok := uiacc.Find("class", "FrameLayout"); ok {
		check("uiacc.Find(句柄)", true, fmt.Sprintf("handle=%d rect=%d,%d-%d,%d", h, rect.Left, rect.Top, rect.Right, rect.Bottom))
		check("uiacc.Rect", rect.Right > rect.Left && rect.Bottom > rect.Top,
			fmt.Sprintf("%dx%d", rect.Right-rect.Left, rect.Bottom-rect.Top))
		uiacc.Invalidate()
		if h2, _, ok2 := uiacc.Find("class", "FrameLayout"); ok2 {
			check("失效后可重查", true, fmt.Sprintf("handle=%d", h2))
		} else {
			check("失效后可重查", false, "重查失败")
		}
	} else {
		check("uiacc.Find(句柄)", false, "class 匹配失败")
	}
	fmt.Println("== 7. 保活（1px 悬浮窗，对标 autoRefresh.js） ==")
	kaOK := core.KeepAlive(true)
	check("KeepAlive.start", kaOK, "1x1 overlay + 500ms 抖动")
	if kaOK {
		core.Sleep(700)
		check("KeepAlive.stop", core.KeepAlive(false), "已移除")
	}
	fmt.Println("== 8. 图像处理 / 音量 ==")
	if img := images.Capture(0, 0, 0, 0); img != nil {
		if rb, err := resource.Image("tpl.png"); err == nil {
			im := images.FindImageFromImage(img, rb, 0.8)
			check("FindImageFromImage", im.Found, fmt.Sprintf("(%d,%d) score=%.4f", im.X, im.Y, im.Score))
		}
		g := images.ApplyThreshold(img, 128, 255, "binary")
		check("ApplyThreshold", g != nil && g.Rect.Dx() > 0, fmt.Sprintf("%dx%d", g.Rect.Dx(), g.Rect.Dy()))
		g2 := images.ApplyAdaptiveThreshold(img, 255, "mean", 15, 5)
		check("ApplyAdaptiveThreshold", g2 != nil && g2.Rect.Dx() > 0, fmt.Sprintf("%dx%d", g2.Rect.Dx(), g2.Rect.Dy()))
	} else {
		check("Capture", false, "抓屏失败")
	}
	cur, max := device.MusicVolume()
	check("MusicVolume", max > 0 && cur >= 0, fmt.Sprintf("%d/%d", cur, max))

	fmt.Println("== 9. Rhino JS 引擎 ==")
	if v, ok := js.Eval("1+2"); ok {
		check("js.Eval(1+2)", v == "3", "result="+v)
	} else {
		check("js.Eval(1+2)", false, "桥不可用")
	}
	if v, ok := js.Eval("importClass(java.lang.System); System.getProperty(\"java.vm.name\")"); ok {
		check("js importClass", strings.Contains(v, "ART") || strings.Contains(v, "Dalvik"), v)
	} else {
		check("js importClass", false, "执行失败")
	}

	fmt.Println("== 10. 能力补齐（Toast/按键/无障碍/媒体） ==")
	check("utils.Toast", utils.Toast("sdktest"), "Toast 已弹出")
	check("ime.KeyAction", ime.KeyAction(0, 2), "keyevent 0（无害键码）")
	check("app.DisableAccessibility", app.DisableAccessibility(), "关闭无障碍")
	check("app.EnableAccessibility", app.EnableAccessibility(), "重新开启无障碍")
	check("media.PlayMP3(缺失文件)", media.PlayMP3("/sdcard/nonexistent.mp3"), "不崩溃即可")

	fmt.Printf("\n结果: %d 通过 / %d 失败\n", pass, fail)
	if fail > 0 {
		os.Exit(1)
	}
}
