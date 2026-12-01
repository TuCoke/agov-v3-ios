package utils

import (
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"gomaton.dev/sdk/internal/bridge"
)

// Alert waits for the user's button index. Cancellation or an unavailable window returns -1.
func Alert(title, content, btn1Text, btn2Text string) int {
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
