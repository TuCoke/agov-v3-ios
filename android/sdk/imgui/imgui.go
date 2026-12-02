//go:build android

// Package imgui publishes a panel and preview frames to an active APK session.
package imgui

import (
	"errors"
	"gomaton.dev/sdk/apkctl"
	"image"
)

func Show(session *apkctl.Session, contextID, text string) error {
	if session == nil {
		return errors.New("imgui: APK session required")
	}
	return session.Send("imgui", contextID, text)
}

func Preview(session *apkctl.Session, contextID string, frame image.Image) error {
	if session == nil {
		return errors.New("imgui: APK session required")
	}
	return session.Preview(contextID, frame)
}
