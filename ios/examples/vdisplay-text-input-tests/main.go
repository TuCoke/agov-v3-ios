package main

/*
#include <stdlib.h>
int AGOpenKeyboard(int display);
char *AGKeyboardStatus(int display);
int AGSendComposer(void);
*/
import "C"
import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/ime"
	"gomaton.dev/sdk/system"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
	"image/png"
	"os"
	"time"
	"unsafe"
)

func main() {
	if err := run(); err != nil {
		fmt.Println("[FAIL]", err)
		os.Exit(1)
	}
	fmt.Println("[PASS] external display text")
}
func shot(id int) {
	if frame := images.CaptureScreen(0, 0, 0, 0, id); frame != nil {
		var b bytes.Buffer
		png.Encode(&b, frame)
		fmt.Printf("[PNG external-%d] %s\n", id, base64.StdEncoding.EncodeToString(b.Bytes()))
	}
}

const allowRestartDouyin = false // Set true only after authorizing this test to restart Douyin.
func run() error {
	if !allowRestartDouyin {
		return fmt.Errorf("enable allowRestartDouyin explicitly before this destructive test")
	}
	device.WakeUp()
	device.KeepScreenOn()
	if !device.IsScreenUnlock() {
		return fmt.Errorf("phone locked")
	}
	app.ForceStop("com.ss.iphone.ugc.Aweme")
	for deadline := time.Now().Add(6 * time.Second); system.GetPid("Aweme") > 0 && time.Now().Before(deadline); {
		time.Sleep(100 * time.Millisecond)
	}
	if system.GetPid("Aweme") > 0 {
		return fmt.Errorf("target process still alive after stop")
	}
	time.Sleep(time.Second)
	w, h, _, _ := device.GetDisplayInfo()
	v := vdisplay.Create(w, h, 240)
	if v == nil {
		return fmt.Errorf("create failed")
	}
	defer v.Destroy()
	defer v.HidePreviewWindow()
	id := v.GetDisplayId()
	v.SetPreviewWindowSize(65)
	v.SetPreviewWindowPos(100, 180)
	if !v.LaunchApp("com.ss.iphone.ugc.Aweme") {
		return fmt.Errorf("launch failed")
	}
	v.ShowPreviewWindow()
	time.Sleep(3 * time.Second)
	u := uiacc.New(id)
	if u == nil {
		return fmt.Errorf("nodes unavailable")
	}
	defer u.Release()
	var search *uiacc.UiObject
	for i := 0; i < 8; i++ {
		search = u.Text("搜索").FindOnce()
		if search == nil {
			search = u.Desc("搜索").FindOnce()
		}
		if search != nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if search == nil {
		for _, n := range u.Find() {
			fmt.Printf("[node] %s %q %q editable=%v\n", n.GetClassName(), n.GetText(), n.GetDesc(), n.GetEditable())
		}
		shot(id)
		return fmt.Errorf("search AX node not found; no coordinate fallback")
	}
	if search != nil && !search.Click() {
		return fmt.Errorf("search click failed")
	}
	time.Sleep(time.Second)
	edit := u.Editable(true).WaitFor(4000)
	if edit == nil {
		shot(id)
		return fmt.Errorf("editable search field unavailable")
	}
	fmt.Printf("[editor] %s %q %q\n", edit.GetClassName(), edit.GetText(), edit.GetDesc())
	if !edit.Click() {
		return fmt.Errorf("field click failed")
	}
	time.Sleep(500 * time.Millisecond)
	ime.InputText("杭州天气", id)
	for i := 0; i < 20; i++ {
		for _, n := range u.Editable(true).Find() {
			fmt.Printf("[value] %q %q\n", n.GetText(), n.GetDesc())
			if n.GetText() == "杭州天气" || n.GetDesc() == "杭州天气" {
				if err := composer(id); err != nil {
					return err
				}
				for j := 0; j < 20; j++ {
					for _, field := range u.Editable(true).Find() {
						if field.GetDesc() == "杭州天气测试" {
							shot(id)
							shot(0)
							return nil
						}
					}
					time.Sleep(200 * time.Millisecond)
				}
				return fmt.Errorf("composer target did not confirm appended text")
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	shot(id)
	shot(0)
	return fmt.Errorf("target did not confirm query")
}
func composer(id int) error {
	if C.AGOpenKeyboard(C.int(id)) == 0 {
		return fmt.Errorf("preview keyboard button unavailable")
	}
	for n := 0; n < 40; n++ {
		p := C.AGKeyboardStatus(C.int(id))
		if p != nil {
			s := C.GoString(p)
			C.free(unsafe.Pointer(p))
			fmt.Println("[keyboard]", s)
			var value map[string]any
			json.Unmarshal([]byte(s), &value)
			if value["firstResponder"] == true && (value["keyboardVisible"] == true || value["keyboardVisible"] == float64(1)) {
				if C.AGSendComposer() == 0 {
					return fmt.Errorf("composer send failed")
				}
				time.Sleep(400 * time.Millisecond)
				return nil
			}
			if reason, _ := value["error"].(string); reason != "" {
				return fmt.Errorf("keyboard: %s", reason)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("keyboard did not appear")
}
