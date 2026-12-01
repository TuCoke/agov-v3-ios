// Package hud publishes text to an active APK session.
package hud

import (
	"errors"
	"gomaton.dev/sdk/apkctl"
	"strings"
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

func New() *HUD { return &HUD{} }

func NewForSession(session *apkctl.Session, contextID string) *HUD {
	return &HUD{session: session, id: contextID}
}

func (h *HUD) SetText(items []TextItem) *HUD {
	h.items = append([]TextItem(nil), items...)
	return h
}

func (h *HUD) ShowWithError() error {
	if h == nil {
		return errors.New("hud: APK session required")
	}
	return h.publish(h.items)
}

func (h *HUD) publish(items []TextItem) error {
	if h == nil || h.session == nil {
		return errors.New("hud: APK session required")
	}
	text := make([]string, 0, len(items))
	for _, item := range items {
		if item.TextColor != "" {
			return errors.New("hud: per-item color unavailable")
		}
		text = append(text, item.Text)
	}
	return h.session.Send("hud", h.id, strings.Join(text, "\n"))
}

func (h *HUD) HideWithError() error { return h.publish(nil) }

func (h *HUD) Hide() {
	h.HideWithError()
}

func (h *HUD) Show() {
	h.ShowWithError()
}
