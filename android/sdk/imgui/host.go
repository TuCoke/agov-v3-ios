//go:build android

package imgui

import (
	"bytes"
	"errors"
	"image"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"gomaton.dev/sdk/apkctl"
)

// HandleEvent applies a host pointer event on the rendering goroutine.
func HandleEvent(contextID string, event apkctl.Event) bool {
	if !active() || event.Kind != "imgui.pointer" || event.ContextID != contextID {
		return false
	}
	phase, rest, ok := strings.Cut(event.Message, ",")
	if !ok {
		return false
	}
	if phase == "cancel" {
		Pointer(-1, -1, false)
		return true
	}
	sx, sy, ok := strings.Cut(rest, ",")
	if !ok {
		return false
	}
	x, errX := strconv.Atoi(sx)
	y, errY := strconv.Atoi(sy)
	if errX != nil || errY != nil || x < -1 || y < -1 || x >= width || y >= height {
		return false
	}
	switch phase {
	case "down", "move":
		Pointer(float32(x), float32(y), true)
	case "up":
		Pointer(float32(x), float32(y), false)
	default:
		return false
	}
	return true
}

// Present publishes the latest rendered frame in the APK's foreground window.
func Present(session *apkctl.Session, contextID string) error {
	if session == nil {
		return errors.New("imgui: APK session required")
	}
	frame := ReadFrame()
	if frame == nil {
		return errors.New("imgui: no rendered frame")
	}
	return session.ImGuiFrame(contextID, frame)
}

// RunInAPK runs the initialized renderer in the APK window and owns session
// reads until exit. The session is closed when the loop returns.
func RunInAPK(session *apkctl.Session, contextID string, loop func()) error {
	if !active() || session == nil || contextID == "" || drawing || running {
		return errors.New("imgui: active renderer, APK session and context ID required")
	}
	running = true
	defer func() { running = false; Close() }()
	defer session.Close()
	if !RenderFrame(loop) {
		return errors.New("imgui: cannot render first frame")
	}
	if err := session.Ready(); err != nil {
		return err
	}
	var previous *image.NRGBA
	var previousVersion uint64
	present := func() error {
		version := uint64(0)
		if backend.frameVersion != nil {
			version = backend.frameVersion()
		}
		if version != 0 && version == previousVersion {
			return nil
		}
		frame := ReadFrame()
		if frame == nil {
			return errors.New("imgui: no rendered frame")
		}
		if previous != nil && bytes.Equal(previous.Pix, frame.Pix) {
			previousVersion = version
			return nil
		}
		if err := session.ImGuiFrame(contextID, frame); err != nil {
			return err
		}
		previous = frame
		previousVersion = version
		return nil
	}
	if stop.Load() {
		return nil
	}
	if err := present(); err != nil {
		return err
	}
	type update struct {
		event apkctl.Event
		err   error
	}
	events := make(chan update, 32)
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			event, err := session.Next()
			select {
			case events <- update{event, err}:
			case <-done:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	ticker := time.NewTicker(time.Second / 30)
	defer ticker.Stop()
	paused := false
	last := time.Now()
	for !stop.Load() {
		select {
		case item := <-events:
			if errors.Is(item.err, io.EOF) {
				return nil
			}
			if item.err != nil {
				return item.err
			}
			switch item.event.Kind {
			case "stop":
				return nil
			case "pause":
				paused = true
				Pointer(-1, -1, false)
			case "resume":
				paused = false
				last = time.Now()
			default:
				if !paused {
					// A touchscreen can start with no hover position. Give
					// ImGui a frame to establish the hovered window before
					// dispatching the first button-down event.
					if point, down := strings.CutPrefix(item.event.Message, "down,"); down {
						hover := item.event
						hover.Message = "up," + point
						if HandleEvent(contextID, hover) {
							render(loop, 1.0/30)
						}
					}
					HandleEvent(contextID, item.event)
				}
			}
		case now := <-ticker.C:
			if paused {
				continue
			}
			seconds := max(float32(.001), float32(now.Sub(last).Seconds()))
			last = now
			if render(loop, seconds) && !stop.Load() {
				if err := present(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// runHosted lets an unmodified Init/Run script use the APK host connection.
func runHosted(loop func()) bool {
	if os.Getenv("AGOV_HOST_SOCKET") == "" {
		return false
	}
	session, err := apkctl.Connect()
	if err == nil {
		err = RunInAPK(session, "imgui", loop)
	}
	if err != nil {
		log.Printf("imgui: %v", err)
		Close()
	}
	return true
}
