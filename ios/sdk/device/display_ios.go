package device

import "gomaton.dev/sdk/core"

// GetDisplayInfo uses the same pixel geometry and rotation convention as the SDK bridge.
func GetDisplayInfo(displayId ...int) (width, height int, scale float64, rotation int) {
	return core.DeviceGetDisplayInfo(displayId...)
}
