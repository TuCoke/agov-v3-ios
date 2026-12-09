//go:build !android && !ios

package main

import (
	"errors"
	"os"
)

func debugPipe() (*os.File, error) {
	return nil, errors.New("the goeval debug pipe requires Android or iOS")
}
