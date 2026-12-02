package main

import (
	"bufio"
	"context"
	"fmt"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/opencv"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
	"image"
	"image/draw"
	"os"
	"os/exec"
	"strconv"
	"time"
)

func testSecondaryDisplay(dex string) {
	d := vdisplay.Create(640, 640, 160)
	if d == nil {
		panic("无法创建测试副屏")
	}
	defer d.Destroy()
	id := d.GetDisplayId()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/system/bin/app_process", "-Djava.class.path="+dex, "/", "InputProbe", strconv.Itoa(id))
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		panic(err)
	}
	if err = cmd.Start(); err != nil {
		panic(err)
	}
	defer func() { cancel(); cmd.Wait() }()
	lines := bufio.NewScanner(out)
	expect := func(want string) {
		for lines.Scan() {
			line := lines.Text()
			if line == want {
				return
			}
			fmt.Println("event", line)
		}
		cancel()
		waitErr := cmd.Wait()
		panic(fmt.Sprintf("missing receiver event %s (process: %v, reader: %v)", want, waitErr, lines.Err()))
	}
	event := func(action, finger, count int) { expect(fmt.Sprintf("%d %d %d %d", action, finger, count, id)) }
	expect("ready")
	motion.Click(150, 180, 0, id)
	event(0, 0, 1)
	event(1, 0, 1)
	expect("end 150 180")
	motion.LongClick(130, 140, 650, 4, id)
	event(0, 4, 1)
	event(1, 4, 1)
	expect("end 130 140")
	expect("held")
	motion.TouchDown(150, 180, 2, id)
	event(0, 2, 1)
	motion.TouchDown(250, 180, 5, id)
	event(5, 5, 2)
	motion.TouchMove(280, 200, 5, id)
	event(2, 2, 2)
	motion.TouchUp(280, 200, 5, id)
	event(6, 5, 2)
	motion.TouchUp(150, 180, 2, id)
	event(1, 2, 1)
	motion.Swipe(150, 180, 150, 400, 160, 3, id)
	event(0, 3, 1)
	event(2, 3, 1)
	event(1, 3, 1)
	expect("end 150 400")
	motion.Swipe2(110, 120, 250, 260, 160, 1, id)
	event(0, 1, 1)
	event(2, 1, 1)
	event(1, 1, 1)
	expect("end 250 260")
	motion.KeyAction(62, id)
	expect("key 62 0")
	expect("key 62 1")
	fmt.Println("PASS receiver verified click, long press, two fingers, straight and eased drags, and key on display", id)
	selector := uiacc.New(id).Desc("SDK secondary input probe")
	node := selector.WaitFor(4000)
	if node == nil {
		panic("missing live probe node")
	}
	for _, step := range []struct {
		action func() bool
		event  string
	}{
		{node.Copy, "copy text=virtual selected=false"},
		{node.Cut, "cut text= selected=false"},
		{node.Paste, "paste text=virtual selected=false"},
		{node.Select, "select text=virtual selected=true"},
		{node.ClearSelect, "clear text=virtual selected=false"},
		{node.Show, "show text=virtual selected=false"},
	} {
		if !step.action() {
			panic("node action rejected: " + step.event)
		}
		expect(fmt.Sprintf("node %s display=%d", step.event, id))
	}
	fmt.Println("PASS six accessibility actions confirmed by target view")
	selector.Release()

	frame := images.CaptureScreen(0, 0, 0, 0, id)
	for deadline := time.Now().Add(3 * time.Second); frame == nil && time.Now().Before(deadline); {
		time.Sleep(50 * time.Millisecond)
		frame = images.CaptureScreen(0, 0, 0, 0, id)
	}
	if frame == nil {
		panic("no frame received from test display within 3 seconds")
	}
	x0, y0 := -1, -1
	for y := 0; y < frame.Bounds().Dy() && x0 < 0; y++ {
		for x := 0; x < frame.Bounds().Dx(); x++ {
			c := frame.NRGBAAt(x, y)
			if c.R == 0 && c.G == 136 && c.B == 80 {
				x0, y0 = x, y
				break
			}
		}
	}
	if x0 < 0 {
		panic("missing test pattern")
	}
	// 两个相同图形分别在两个区域中，使用独立区域验证两个坐标。
	toMat := func(rect image.Rectangle) opencv.Mat {
		if !rect.In(frame.Bounds()) {
			panic("测试模板超出截图范围")
		}
		crop := image.NewNRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
		draw.Draw(crop, crop.Bounds(), frame, rect.Min, draw.Src)
		mat, err := opencv.ImageToMatRGB(crop)
		if err != nil {
			panic(err)
		}
		return mat
	}
	tpl := toMat(image.Rect(x0, y0, x0+16, y0+16))
	defer tpl.Close()
	mask := opencv.NewMat()
	defer mask.Close()
	for _, x := range []int{x0, x0 + 120} {
		roi := toMat(image.Rect(x-4, y0-4, x+20, y0+20))
		result := opencv.NewMat()
		opencv.MatchTemplate(roi, tpl, &result, opencv.TmCcoeffNormed, mask)
		_, score, _, at := opencv.MinMaxLoc(result)
		result.Close()
		roi.Close()
		if !(score >= 0.998) || at != image.Pt(4, 4) {
			panic(fmt.Sprintf("找图偏移=%v，相似度=%f", at, score))
		}
		fmt.Printf("副屏 %d 找图 (%d,%d)，相似度 %.3f\n", id, x, y0, score)
	}
	d.Destroy()
	if images.CaptureScreen(0, 0, 0, 0, id) != nil {
		panic("destroyed display returned frame")
	}
	fmt.Println("PASS destroyed display absent and no stale frame")

}
