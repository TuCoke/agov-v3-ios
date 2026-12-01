// Package hud publishes text to an active APK session.
package hud

import (
	"gomaton.dev/sdk/apkctl"
)

type TextItem struct {
	TextColor string
	Text      string
}
type HUD struct {
	items   []TextItem
	session *apkctl.Session
	id      string
}

func New() *HUD { var r0 *HUD; return r0 }

func NewForSession(session *apkctl.Session, contextID string) *HUD { var r0 *HUD; return r0 }

func (h *HUD) SetText(items []TextItem) *HUD { var r0 *HUD; return r0 }

func (h *HUD) ShowWithError() error { var r0 error; return r0 }

func (h *HUD) HideWithError() error { var r0 error; return r0 }

func (h *HUD) Hide() {}

func (h *HUD) Show() {}
