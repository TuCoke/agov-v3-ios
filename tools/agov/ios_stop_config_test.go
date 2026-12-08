package main

import (
	"strings"
	"testing"
)

func TestIOSStopConfigQuotesCLIAndPreservesCustomStop(t *testing.T) {
	raw := []byte("stop-command = \"agov ios stop\"\n# custom\nstop-command = \"other cleanup\"\n")
	out := string(iosStopCommands(raw, "C:/Portable Kit/agov.exe"))
	if !strings.Contains(out, `stop-command = "\"C:/Portable Kit/agov.exe\" ios stop"`) {
		t.Fatal(out)
	}
	if !strings.Contains(out, `stop-command = "other cleanup"`) {
		t.Fatal("custom stop changed")
	}
	moved := string(iosStopCommands([]byte(out), "D:/New Kit/agov.exe"))
	if strings.Contains(moved, "C:/Portable Kit") || !strings.Contains(moved, "D:/New Kit/agov.exe") {
		t.Fatal("managed CLI path did not follow the moved kit")
	}
}
