package app

import (
	"sync"
)

const accService = "com.autogov.launcher/com.autogov.launcher.AutomationService"

var accessibilityMu sync.Mutex

func EnableAccessibilityWithStatus() bool  { var r0 bool; return r0 }
func DisableAccessibilityWithStatus() bool { var r0 bool; return r0 }

// Only update the requested package's services; preserve the other entries and their order.

func DisableAccessibility(packageName string) {}

func EnableAccessibility(packageName string) {}
