//go:build android

package system

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestReadOnlyShellOutcomes(t *testing.T) {
	v, e := ShellTimeout("printf fixture", 2000)
	if v != "fixture" || e != nil {
		t.Fatal(v, e)
	}
	v, e = ShellTimeout("echo fixture-error >&2; exit 7", 2000)
	if !strings.Contains(v, "fixture-error") || e == nil {
		t.Fatal(v, e)
	}
	start := time.Now()
	_, e = ShellTimeout("exec sleep 10", 80)
	if e == nil || time.Since(start) > 4*time.Second {
		t.Fatal("deadline", e)
	}
	if MemKB(os.Getpid()) <= 0 || MemKB(-1) != 0 {
		t.Fatal("process memory")
	}
}
