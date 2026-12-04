package device

import "gomaton.dev/sdk/internal/bridge"

// GetDisplayInfo returns the logical pixel dimensions, density DPI and rotation of the primary display.
func GetDisplayInfo() (width, height, dpi, rotation int) {
	return bridge.DisplayInfo(0)
}
