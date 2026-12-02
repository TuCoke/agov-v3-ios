package main

import (
	"bytes"
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/plugin"
	"gomaton.dev/sdk/system"
	"gomaton.dev/sdk/utils"
	"image"
	"image/png"
	"os"
)

func check[T comparable](want, got T, err error) {
	if got != want || err != nil {
		panic(fmt.Sprintf("want %v got %v error %v", want, got, err))
	}
}
func main() {
	if len(os.Args) != 2 {
		panic("expected test plugin APK path")
	}
	loader := plugin.LoadApk(os.Args[1])
	if loader == nil {
		panic("load failed")
	}
	p := loader.NewInstance("fixture.Probe", 2)
	if p == nil {
		panic("constructor failed")
	}
	loader.Release()
	defer p.Release()
	i, e := p.CallInt("add", 40)
	check(42, i, e)
	n, e := p.CallLong("echo", int64(1)<<58)
	check(int64(1)<<58, n, e)
	f, e := p.CallFloat("number", float32(1.5))
	check(float32(1.5), f, e)
	dbl, e := p.CallDouble("number", float64(2.5))
	check(2.5, dbl, e)
	ok, e := p.CallBool("truth", true)
	check(true, ok, e)
	s, e := p.CallString("text", "中文")
	check("中文", s, e)
	if err := p.CallVoid("nothing"); err != nil {
		panic(err)
	}
	i, e = p.CallInt("bytes", []byte{1, 2})
	check(2, i, e)
	ok, e = p.CallBool("context", plugin.NewContext())
	check(true, ok, e)
	s, e = p.CallString("asset", plugin.NewAssetManager())
	check("A", s, e)
	i, e = p.CallInt("width", image.NewNRGBA(image.Rect(0, 0, 9, 3)))
	check(9, i, e)
	p.Release()
	if _, err := p.CallInt("add", 1); err == nil {
		panic("released handle accepted")
	}
	if device.SdkInt < 28 || device.Model == "" || system.GetPid("") != os.Getpid() || system.GetMemoryUsage(0) <= 0 {
		panic(fmt.Sprintf("device metadata: api=%d model=%q pid=%d actual=%d rss=%d", device.SdkInt, device.Model, system.GetPid(""), os.Getpid(), system.GetMemoryUsage(0)))
	}
	if _, err := png.DecodeConfig(bytes.NewReader(app.GetIcon("com.android.settings"))); err != nil {
		panic(err)
	}
	fmt.Println("PASS plugin, device, process, icon:", utils.Shell("echo ok"))
}
