package imgui

import (
	"gomaton.dev/sdk/apkctl"
)

// HandleEvent applies a host pointer event on the rendering goroutine.
func HandleEvent(contextID string, event apkctl.Event) bool { var r0 bool; return r0 }

// Present publishes the latest rendered frame in the APK's foreground window.
func Present(session *apkctl.Session, contextID string) error { var r0 error; return r0 }

// RunInAPK runs the initialized renderer in the APK window and owns session
// reads until exit. The session is closed when the loop returns.
func RunInAPK(session *apkctl.Session, contextID string, loop func()) error { var r0 error; return r0 }

// A touchscreen can start with no hover position. Give
// ImGui a frame to establish the hovered window before
// dispatching the first button-down event.

// runHosted lets an unmodified Init/Run script use the APK host connection.
