// Package plugin reserves the SDK entry for Android APK extensions.
package plugin

import (
	"errors"
)

var ErrUnavailable = errors.New("plugin: Android APK loader unavailable")

type ClassLoader struct{}

func LoadAPK(path string) (*ClassLoader, error) { var r0 *ClassLoader; var r1 error; return r0, r1 }

// LoadApk follows the reference constructor's nil-on-failure convention.
func LoadApk(path string) *ClassLoader { var r0 *ClassLoader; return r0 }
