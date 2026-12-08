package main

/*
#cgo CFLAGS: -fobjc-arc
#include <stdlib.h>
char *AGRunAXStructureProbe(void);
char *AGRunTextProbe(void);
void AGCloseTextProbe(void);
int AGTextProbeKeyPoint(int *x,int *y);
char *AGTextProbeComposerValue(void);
*/
import "C"

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/motion"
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
	fmt.Println("[PASS] text routing and native keyboard probe")
}
func truth(v any) bool {
	switch n := v.(type) {
	case bool:
		return n
	case float64:
		return n != 0
	}
	return false
}
func run() error {
	fixture := C.AGRunAXStructureProbe()
	if fixture == nil {
		return fmt.Errorf("no AX parser fixture result")
	}
	fixtureText := C.GoString(fixture)
	C.free(unsafe.Pointer(fixture))
	fmt.Println("[AX parser]", fixtureText)
	var structure map[string]any
	if err := json.Unmarshal([]byte(fixtureText), &structure); err != nil {
		return err
	}
	if failures, ok := structure["failures"].(float64); !ok || failures != 0 {
		return fmt.Errorf("AX parser discarded descendants")
	}
	device.WakeUp()
	device.KeepScreenOn()
	fmt.Printf("[screen] on=%v unlocked=%v\n", device.IsScreenOn(), device.IsScreenUnlock())
	if !device.IsScreenUnlock() {
		return fmt.Errorf("phone locked; unlock normally before this UI probe")
	}
	defer C.AGCloseTextProbe()
	p := C.AGRunTextProbe()
	if p == nil {
		return fmt.Errorf("no probe result")
	}
	text := C.GoString(p)
	C.free(unsafe.Pointer(p))
	fmt.Println("[text-probe]", text)
	var result map[string]any
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		return err
	}
	var x, y C.int
	if C.AGTextProbeKeyPoint(&x, &y) == 0 {
		return fmt.Errorf("no owned embedded keyboard key point")
	}
	motion.Click(int(x), int(y), 0, 0)
	time.Sleep(300 * time.Millisecond)
	value := C.AGTextProbeComposerValue()
	if value == nil {
		return fmt.Errorf("no composer value after keyboard touch")
	}
	keyText := C.GoString(value)
	C.free(unsafe.Pointer(value))
	if keyText != "q" && keyText != "Q" {
		return fmt.Errorf("native keyboard touch did not type Q: %q", keyText)
	}
	fmt.Println("[PASS] owned keyboard received digitizer touch and typed Q")
	time.Sleep(time.Second)
	if frame := images.CaptureScreen(0, 0, 0, 0, 0); frame != nil {
		var b bytes.Buffer
		if err := png.Encode(&b, frame); err != nil {
			return err
		}
		fmt.Printf("[PNG keyboard] %s\n", base64.StdEncoding.EncodeToString(b.Bytes()))
	} else {
		return fmt.Errorf("no primary screenshot")
	}
	if failures, ok := result["routing-failures"].(float64); !ok || failures != 0 {
		return fmt.Errorf("routing assertions failed")
	}
	status, _ := result["keyboard-status"].(map[string]any)
	for _, key := range []string{"presented", "firstResponder", "keyboardVisible"} {
		if !truth(status[key]) {
			return fmt.Errorf("native keyboard %s not confirmed: %v", key, status["error"])
		}
	}
	return nil
}
