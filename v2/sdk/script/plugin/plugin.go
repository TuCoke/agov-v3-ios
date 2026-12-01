// Package plugin reserves the SDK entry for Android APK extensions.
package plugin

import "errors"

var ErrUnavailable = errors.New("plugin: Android APK loader unavailable")

type ClassLoader struct{}

func LoadAPK(path string) (*ClassLoader, error) { return nil, ErrUnavailable }

// LoadApk follows the reference constructor's nil-on-failure convention.
func LoadApk(path string) *ClassLoader { loader, _ := LoadAPK(path); return loader }
