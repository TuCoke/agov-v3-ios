package displayid

// First returns the requested screen, defaulting to the primary display.
func First(ids []int) int {
	if len(ids) == 0 {
		return 0
	}
	return ids[0]
}
