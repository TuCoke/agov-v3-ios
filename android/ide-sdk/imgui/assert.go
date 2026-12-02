// Code generated from Android ARM64 Go export data. DO NOT EDIT.
package imgui

type AssertHandler func(expression string, file string, line int)
type AssertionError struct {
	Expression string ""
	File       string ""
	Line       int    ""
}

func (AssertionError) Error() string         { panic("Android SDK") }
func SetAssertHandler(handler AssertHandler) { panic("Android SDK") }
