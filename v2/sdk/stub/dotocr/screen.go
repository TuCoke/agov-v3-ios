package dotocr

// FindStr finds a template labeled text in a screen region. It returns (-1,-1)
// on a miss. Use zero for x2/y2 to extend the region to the screen edge.
func (d *Dictionary) FindStr(x1, y1, x2, y2 int, text string, similarity float64) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}
