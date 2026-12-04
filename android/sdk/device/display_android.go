package device

import "gomaton.dev/sdk/internal/displayid"

import "gomaton.dev/sdk/internal/bridge"

// GetDisplayInfo returns the logical pixel dimensions, density DPI and rotation of displayId.
func GetDisplayInfo(displayIDs ...int) (width, height, dpi, rotation int) {
	displayId := displayid.First(displayIDs)
	return bridge.DisplayInfo(displayId)
}
