//go:build !android

package main

import (
	"errors"
	"os"
)

func debugPipe() (*os.File, error) {
	return nil, errors.New("the goeval debug pipe is available on Android")
}
