package device

import "gomaton.dev/sdk/internal/bridge"

// GetDisplayInfo returns the logical pixel dimensions, density DPI and rotation of displayId.
func GetDisplayInfo(displayId int) (width, height, dpi, rotation int) {
	return bridge.DisplayInfo(displayId)
}
