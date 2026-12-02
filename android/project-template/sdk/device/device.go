// Package device describes the Android device APIs for host-side editor indexing.
package device

func GetDisplayInfo(displayId int) (width, height, dpi, rotation int) {
	panic("device requires Android")
}
func GetTotalMem() int { panic("device requires Android") }
func GetAvailMem() int { panic("device requires Android") }
