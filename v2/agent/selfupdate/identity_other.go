//go:build !linux

package selfupdate

import "os"

func openRunningBinary() (*os.File, error) {
	path, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return os.Open(path)
}

func syncUpdateDirectory(string) error { return nil }
