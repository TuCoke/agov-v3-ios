//go:build android

package scriptalert

import (
	"encoding/base64"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/dev"
)

var serialize sync.Mutex
var current struct {
	sync.Mutex
	id         uint64
	generation uint32
}

func Complete(index int) {
	current.Lock()
	id, generation := current.id, current.generation
	current.Unlock()
	if id != 0 {
		bridge.ExecAt("alert.complete "+strconv.FormatUint(id, 10)+" "+strconv.Itoa(index), generation)
	}
}

// Alert waits for the user's button index. Cancellation or an unavailable window returns -1.
func Alert(title, content, btn1Text, btn2Text string) int {
	if pid, _ := strconv.Atoi(os.Getenv("APPPID")); pid > 0 {
		return apkctl.Alert(title, content, btn1Text, btn2Text)
	}
	if os.Getuid() != 0 {
		version, _ := dev.Shell("getprop ro.build.version.sdk")
		if api, _ := strconv.Atoi(strings.TrimSpace(version)); api >= 34 {
			log.Print("Android 14 及以上的独立脚本需要 APK 宿主或 root 才能显示 Alert")
			return 1
		}
	}
	serialize.Lock()
	defer serialize.Unlock()
	fields := []string{"alert.open"}
	for _, s := range []string{title, content, btn1Text, btn2Text} {
		fields = append(fields, base64.StdEncoding.EncodeToString([]byte(s)))
	}
	reply, generation, ok := bridge.ExecAt(strings.Join(fields, " "), 0)
	if !ok || !strings.HasPrefix(reply, "ok ") {
		return -1
	}
	id, err := strconv.ParseUint(reply[3:], 10, 64)
	if err != nil || id == 0 {
		return -1
	}
	current.Lock()
	current.id, current.generation = id, generation
	current.Unlock()
	defer func() { current.Lock(); current.id = 0; current.Unlock() }()
	poll := "alert.poll " + strconv.FormatUint(id, 10)
	for {
		reply, _, ok = bridge.ExecAt(poll, generation)
		if !ok {
			return -1
		}
		switch reply {
		case "ok 0":
			return 0
		case "ok 1":
			return 1
		case "ok -2":
			time.Sleep(150 * time.Millisecond)
		default:
			return -1
		}
	}
}
