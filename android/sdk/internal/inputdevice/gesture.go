package inputdevice

// gestureState is independent of Android so lifecycle policies can be tested
// without injecting events. One backend and rotation are kept for all fingers.
type gestureState struct {
	active         [10]bool
	contacts       int
	native, failed bool
	rotation       int
}

func (s *gestureState) selectEvent(action string, finger int, ready func() bool) (native, accepted bool) {
	if finger < 0 || finger >= len(s.active) {
		return s.native, false
	}
	switch action {
	case "d":
		if s.active[finger] || (s.contacts > 0 && s.failed) {
			return s.native, false
		}
		if s.contacts == 0 {
			s.native = ready()
			s.failed = false
		}
		s.active[finger] = true
		s.contacts++
	case "m":
		if !s.active[finger] {
			return s.native, false
		}
	case "u":
		if !s.active[finger] {
			return s.native, false
		}
		s.active[finger] = false
		s.contacts--
	default:
		return s.native, false
	}
	return s.native, true
}
