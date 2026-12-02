package main

import (
	"bufio"
	"context"
	"fmt"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
	"image"
	"os"
	"os/exec"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		panic("expected probe dex path")
	}
	d, err := vdisplay.CreateWithError(640, 640, 160)
	if err != nil {
		panic(err)
	}
	defer d.Destroy()
	id := d.GetDisplayId()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/system/bin/app_process", "-Djava.class.path="+os.Args[1], "/", "InputProbe", strconv.Itoa(id))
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
	if motion.ClickWithError(100, 100, 1, 2147483647) == nil {
		panic("accepted absent display")
	}
	motion.KeyAction(62, id)
	expect("key 62 0")
	expect("key 62 1")
	fmt.Println("PASS receiver verified click, long press, two fingers, straight and eased drags, rejected absent display, and key on display", id)
	selector := uiacc.New(id).Desc("SDK secondary input probe")
	node := selector.WaitFor(4000)
	if node == nil || !node.IsValid() {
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
	fmt.Println("SetVisibleToUser(false) on a live accessibility snapshot:", node.SetVisibleToUser(false))
	selector.Release()
	if node.IsValid() {
		panic("released node remained valid")
	}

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
	sample := frame.SubImage(image.Rect(x0, y0, x0+16, y0+16)).(*image.NRGBA)
	data := images.EncodeToBytes(sample, "png", 100)
	for _, gray := range []bool{false, true} {
		for _, key := range []bool{false, true} {
			pts := images.FindImageAll(x0-2, y0-2, x0+140, y0+20, &data, gray, key, 0.998, id)
			found := map[images.Point]bool{}
			for _, p := range pts {
				found[p] = true
			}
			if len(pts) != 2 || !found[images.Point{X: x0, Y: y0}] || !found[images.Point{X: x0 + 120, Y: y0}] {
				panic(fmt.Sprintf("matching gray=%v key=%v got %v", gray, key, pts))
			}
		}
	}
	fmt.Println("PASS two screen templates, color/gray and transparency")
	if err := d.DestroyWithError(); err != nil {
		panic(err)
	}
	for _, item := range vdisplay.GetList() {
		if item.DisplayId == id {
			panic("destroyed display still listed")
		}
	}
	if images.CaptureScreen(0, 0, 0, 0, id) != nil {
		panic("destroyed display returned frame")
	}
	fmt.Println("PASS destroyed display absent and no stale frame")

}
