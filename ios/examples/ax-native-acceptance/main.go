//go:build ios && cgo

package main

import (
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/uiacc"
	"os"
	"time"
)

func main() {
	device.WakeUp()
	device.KeepScreenOn()
	time.Sleep(time.Second)
	if !device.IsScreenUnlock() {
		motion.Home()
		time.Sleep(time.Second)
		motion.Swipe(414, 1600, 414, 400, 600, 0)
		time.Sleep(time.Second)
	}
	if !device.IsScreenUnlock() {
		fmt.Println("[BLOCKED] screen locked")
		return
	}
	if !app.Launch("com.apple.calculator") {
		fmt.Println("[FAIL] launch calculator")
		return
	}
	time.Sleep(2 * time.Second)
	failures := 0
	for round := 0; round < 3; round++ {
		u := uiacc.New()
		for i := 0; i < 3; i++ {
			nodes := u.Find()
			fmt.Printf("[AX] round=%d sample=%d nodes=%d\n", round, i, len(nodes))
			if len(nodes) == 0 {
				failures++
			}
			time.Sleep(200 * time.Millisecond)
		}
		u.Release()
	}
	u := uiacc.New()
	other := uiacc.New()
	u.Release()
	if len(other.Find()) == 0 {
		fmt.Println("[FAIL] shared collector")
		failures++
	} else {
		fmt.Println("[PASS] release one lease keeps other collector alive")
	}
	clear := other.Text("清除").FindOnce()
	if clear == nil {
		clear = other.Text("全部清除").FindOnce()
	}
	if clear != nil {
		fmt.Println("[clear]", clear.Click())
		time.Sleep(300 * time.Millisecond)
	}
	n := other.Text("7").FindOnce()
	if n == nil {
		fmt.Println("[FAIL] missing digit 7")
		failures++
	} else {
		ok := n.Click()
		time.Sleep(time.Second)
		result := other.Text("结果").FindOnce()
		value := ""
		if result != nil {
			value = result.GetDesc()
		}
		fmt.Printf("[native press] accepted=%v result=%q\n", ok, value)
		if !ok || value != "7" {
			failures++
		}
		other.Release()
		valid, clicked := n.IsValid(), n.Click()
		fmt.Printf("[released node] valid=%v accepted=%v\n", valid, clicked)
		if valid || clicked {
			failures++
		}
	}
	other.Release()
	fmt.Printf("[SUMMARY] failures=%d\n", failures)
	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("[PASS] native AX acceptance; keeping inspector active")
	for {
		time.Sleep(30 * time.Second)
	}
}
