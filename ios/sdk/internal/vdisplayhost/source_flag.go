package vdisplayhost

import "fmt"

// Older native hosts encoded some Objective-C comparison results as NSNumber
// integers. Accept only their boolean equivalents, not arbitrary truthy values.
type sourceFlag bool

func (f *sourceFlag) UnmarshalJSON(raw []byte) error {
	switch string(raw) {
	case "true", "1":
		*f = true
	case "false", "0":
		*f = false
	default:
		return fmt.Errorf("invalid native source boolean %q", raw)
	}
	return nil
}
