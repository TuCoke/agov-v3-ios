//go:build android

// Package video captures H.264 video from an Android display.
package video

import (
	"context"
	"gomaton.dev/sdk/internal/bridge"
)

// Config selects the display and configures its H.264 encoder.
type Config struct {
	DisplayID     int // 0 for the main display, or the ID of a virtual display.
	Width, Height int // Encoded frame dimensions in pixels.
	Bitrate       int // Target bits per second.
	FPS           int // Target frames per second (1–120).
}

// CaptureH264 blocks until ctx is canceled, onPacket returns an error, or capture fails.
// Each call owns its callback. Packets contain raw H.264 codec output (including codec
// configuration), in delivery order. The callback may retain the bytes and should
// return promptly. Cancellation returns ctx.Err(); callback errors are returned unchanged.
func CaptureH264(ctx context.Context, config Config, onPacket func([]byte) error) error {
	return bridge.RunAVC(ctx, config.DisplayID, config.Width, config.Height, config.Bitrate, config.FPS, onPacket)
}
