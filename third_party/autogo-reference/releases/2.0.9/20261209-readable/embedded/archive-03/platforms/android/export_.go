package main

import "C"
import (
	"os"
	"os/signal"
	"syscall"
	"time"
	"unsafe"

	"github.com/Dasongzi1366/AutoGo/core"
)

func exitAutoGo(code int) {
	core.ReleaseInputDevices()
	os.Exit(code)
}

//export GoMain
func GoMain() {
	go func() {
		defer core.VdisplayDestroy(-1)
		time.Local = time.FixedZone("CST", 8*3600)
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)
		go func() {
			for sig := range sigChan {
				switch sig {
				case syscall.SIGTERM, syscall.SIGINT:
					core.VdisplayDestroy(-1) // Ordered Java handoff before process exit.
					if sig == syscall.SIGINT {
						exitAutoGo(130)
					}
					exitAutoGo(143)
				}
			}
		}()
		_showUi()
		if os.Getenv("IMAGESINIT") == "1" {
			_ = os.Unsetenv("IMAGESINIT")
			for !core.ScreenFrameReady(0) {
				time.Sleep(10 * time.Millisecond)
			}
		}
		main()
		core.VdisplayDestroy(-1) // Also drain virtual displays on normal main return.
		exitAutoGo(0)
	}()
}

//export DropScreenCache
func DropScreenCache(displayId int) { core.DropScreenCache(displayId) }

//export WriteH264Stream
func WriteH264Stream(displayId int, data unsafe.Pointer, length int) {
	core.WriteH264Stream(displayId, data, length)
}

//export WriteAudioStream
func WriteAudioStream(data unsafe.Pointer, length int, pts int64, isConfig int) {
	core.WriteAudioStream(data, length, pts, isConfig == 1)
}

//export AlertCallback
func AlertCallback(i int) {
	core.AlertCallback(i)
}

//export VdisplayPreviewEvent
func VdisplayPreviewEvent(displayId, action, x, y int) {
	core.EmitVdisplayPreviewEvent(displayId, action, x, y)
}
