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

//export GoMain
func GoMain() {
	go func() {
		time.Local = time.FixedZone("CST", 8*3600)
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGHUP, syscall.SIGCONT)
		go func() {
			for sig := range sigChan {
				switch sig {
				case syscall.SIGHUP:
					core.SetProcessState(0)
				case syscall.SIGCONT:
					core.SetProcessState(1)
				}
			}
		}()
		_showUi()
		if os.Getenv("IMAGESINIT") == "1" {
			_ = os.Unsetenv("IMAGESINIT")
			for {
				core.Mutex.Lock(0)
				img := core.GetCapimg(0)
				core.Mutex.Unlock(0)
				if img != nil && img.Rect.Dx() > 1 {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
		main()
		os.Exit(0)
	}()
}

//export WriteBitmap
func WriteBitmap(displayId int, width int, height int, pixels unsafe.Pointer, length int) {
	core.WriteBitmap(displayId, width, height, pixels, length)
}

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

//export FloatwinPatch
func FloatwinPatch() {
	core.FloatwinPatch()
}
