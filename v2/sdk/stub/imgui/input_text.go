package imgui

type InputTextCallback func(data InputTextCallbackData) int

func InputTextWithHint(label, hint string, buf *string, flags InputTextFlags, callback InputTextCallback) bool {
	var r0 bool
	return r0
}

func InputTextMultiline(label string, buf *string, size Vec2, flags InputTextFlags, callback InputTextCallback) bool {
	var r0 bool
	return r0
}
