package main

import (
	"bytes"
	"fmt"
	"github.com/Dasongzi1366/AutoGo/app"
	"github.com/Dasongzi1366/AutoGo/device"
	"github.com/Dasongzi1366/AutoGo/dotocr"
	"github.com/Dasongzi1366/AutoGo/files"
	"github.com/Dasongzi1366/AutoGo/images"
	"github.com/Dasongzi1366/AutoGo/motion"
	"github.com/Dasongzi1366/AutoGo/uiacc"
	"image"
	"image/color"
	"os"
	"time"
)

var failures, total int

func check(name string, ok bool, detail any) {
	total++
	status := "PASS"
	if !ok {
		failures++
		status = "FAIL"
	}
	fmt.Println(status, name, detail)
}
func wait() { time.Sleep(1500 * time.Millisecond) }
func main() {
	scratch, err := os.MkdirTemp("/data/local/tmp", "sdk-methods-")
	if err != nil {
		panic(err)
	}
	fmt.Println("output", scratch, "uid", os.Getuid())
	path := scratch + "/sample.txt"
	files.Write(path, "SDK 真机")
	check("file", files.Exists(path) && files.IsFile(path) && files.IsDir(scratch) && files.Read(path) == "SDK 真机" && !files.Exists(path+".missing"), path)
	w, h, dpi, rot := device.GetDisplayInfo(0)
	check("display", w > 0 && h > 0 && dpi > 0, fmt.Sprint(w, "x", h, " dpi=", dpi, " rotation=", rot))
	dict := dotocr.SetDict("X$FFFF$1$1$4")
	check("dictionary", dict > 0 && dotocr.SetDict("invalid") == -1, dict)
	img := image.NewNRGBA(image.Rect(0, 0, 24, 20))
	for y := 6; y < 10; y++ {
		for x := 4; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
		}
	}
	x, y := dotocr.FindStrFromImage(img, "X", "FFFFFF", 1, dict)
	check("dotocr-find", x == 4 && y == 6, fmt.Sprint(x, ",", y))
	const pkg = "com.android.settings"
	launched := app.Launch(pkg, 0)
	wait()
	home := app.CurrentActivity()
	check("launch", launched && app.CurrentPackage() == pkg, home)
	acc := uiacc.New(0)
	if acc == nil {
		panic("no node connection")
	}
	tree := func() map[string]int {
		m := map[string]int{}
		for _, n := range acc.ClassName("android.widget.TextView").Find() {
			if n == nil {
				continue
			}
			label := n.GetText()
			if label != "" {
				m[label] = n.GetBounds().CenterY
			}
		}
		return m
	}
	before := tree()
	check("text-nodes", len(before) >= 2, len(before))
	frame := images.CaptureScreen(0, 0, 0, 0, 0)
	check("capture", frame != nil && frame.Bounds().Dy() == h, fmt.Sprint(frame.Bounds()))
	crop := images.CaptureScreen(20, 100, 52, 124, 0)
	check("crop", crop != nil && crop.Bounds().Size() == image.Pt(32, 24), fmt.Sprint(crop.Bounds()))
	if crop != nil {
		p := scratch + "/crop.png"
		saved := images.Save(crop, p, 100)
		decoded := images.ReadFromPath(p)
		check("png-roundtrip", saved && decoded != nil && decoded.Bounds().Size() == image.Pt(32, 24) && decoded.NRGBAAt(5, 5) == crop.NRGBAAt(5, 5), p)
	}
	if frame != nil {
		c := frame.NRGBAAt(15, h/2)
		want := fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B)
		got := images.Pixel(15, h/2, 0)
		check("pixel-compare", got == want && images.CmpColor(15, h/2, got, 1, 0), fmt.Sprint(got, " expected=", want))
	}
	prevRegion := images.CaptureScreen(w/8, h/4, 7*w/8, 3*h/4, 0)
	prevPixels := append([]byte{}, prevRegion.Pix...)
	motion.Swipe(w/2, h*3/4, w/2, h/3, 480, 0, 0)
	wait()
	after := tree()
	nextRegion := images.CaptureScreen(w/8, h/4, 7*w/8, 3*h/4, 0)
	fmt.Printf("swipe evidence: identical middle region=%v, nodes before=%d after=%d\n", bytes.Equal(prevPixels, nextRegion.Pix), len(before), len(after))
	moved := 0
	for label, old := range before {
		if now, ok := after[label]; ok && old-now > 50 {
			moved++
		}
	}
	check("swipe", moved > 0, fmt.Sprintf("upward shifted labels=%d", moved))
	motion.Swipe(w/2, h/3, w/2, h*3/4, 480, 0, 0)
	wait()
	var node *uiacc.UiObject
	for _, label := range []string{"显示与亮度", "显示", "声音与触感", "我的设备", "WLAN"} {
		node = acc.Text(label).FindOnce()
		if node != nil {
			break
		}
	}
	check("target", node != nil, "settings entry")
	if node != nil {
		b := node.GetBounds()
		check("node-properties", node.GetPackageName() == pkg && node.GetClassName() != "" && b.Width > 0 && b.Height > 0 && node.GetText() != "", node.GetText())
		parent := node.GetParent()
		check("parent", parent != nil && parent.GetChildCount() > 0 && parent.GetChild(0) != nil, "parent and first child")
		motion.Click(b.CenterX, b.CenterY, 0, 0)
		wait()
		next := app.CurrentActivity()
		check("click", app.CurrentPackage() == pkg && next != home, next)
		motion.Back(0)
		wait()
		check("back", app.CurrentActivity() == home, app.CurrentActivity())
	}
	motion.Home(0)
	wait()
	front := app.CurrentPackage()
	check("home", front == "com.miui.home", front)
	fmt.Printf("TOTAL=%d FAIL=%d\n", total, failures)
	if failures > 0 {
		os.Exit(1)
	}
}
