//go:build !android

package device

func Size() (int, int) { return 0, 0 }
func Battery() int     { return 0 }
func Model() string    { return "" }
func Serial() string   { return "" }
