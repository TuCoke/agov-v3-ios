package device

import "gomaton.dev/sdk/internal/displayid"

import "gomaton.dev/sdk/core"

// GetDisplayInfo uses the same pixel geometry and rotation convention as the SDK bridge.
func GetDisplayInfo(displayIDs ...int) (width, height int, scale float64, rotation int) {
	displayId := displayid.First(displayIDs)
	return core.DeviceGetDisplayInfo(displayId)
}
