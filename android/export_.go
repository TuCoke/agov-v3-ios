package main

// #include <stdlib.h>
// extern char **environ;
// static char **agov_environ(void) { return environ; }
import "C"
import (
	"encoding/json"
	_ "gomaton.dev/sdk"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//export AGOVRun
func AGOVRun() {
	// A c-shared Go runtime may start without the app_process environment.
	// Restore the inherited environment before scripts launch Android utilities.
	var inherited []string
	for ptr := C.agov_environ(); ptr != nil && *ptr != nil; ptr = (**C.char)(unsafe.Add(unsafe.Pointer(ptr), unsafe.Sizeof(*ptr))) {
		inherited = append(inherited, C.GoString(*ptr))
	}
	for _, entry := range inherited {
		key, value, ok := strings.Cut(entry, "=")
		if ok {
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, value)
			}
		}
	}
	var args []string
	key := C.CString("AGOV_SCRIPT_ARGS")
	defer C.free(unsafe.Pointer(key))
	if json.Unmarshal([]byte(C.GoString(C.getenv(key))), &args) == nil && len(args) > 0 {
		os.Args = args
	}
	// adb can lose the launcher before it forwards a shutdown signal.
	// Compare the kernel parent with the original launcher even on first entry.
	if parent, err := strconv.Atoi(os.Getenv("AGOV_LAUNCHER_PID")); err == nil && parent > 1 {
		go func() {
			for os.Getppid() == parent {
				time.Sleep(250 * time.Millisecond)
			}
			_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)
			time.Sleep(3 * time.Second)
			os.Exit(143)
		}()
	}
	main()
}
