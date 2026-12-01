package imgui

type AssertHandler func(expression string, file string, line int)

type AssertionError struct {
	Expression string
	File       string
	Line       int
}

func (err AssertionError) Error() string { var r0 string; return r0 }

func SetAssertHandler(handler AssertHandler) {}
