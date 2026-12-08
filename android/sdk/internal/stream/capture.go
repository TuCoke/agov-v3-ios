//go:build android || ios

package stream

import (
	"context"
	"errors"
)

// Capture runs the platform encoder until cancellation. Android uses the requested
// output size. iOS delivers native pixel dimensions and follows rotation.
type Config struct{ DisplayID, Width, Height, Bitrate, FPS int }

var Capture func(context.Context, Config) error = func(context.Context, Config) error {
	return errors.New("streaming backend is not initialized")
}

// CapturePackets owns its packet callback; IDE consumers never replace a
// script's public callback. Packets are complete Annex B access units.
var CapturePackets func(context.Context, Config, func([]byte) error) error = func(context.Context, Config, func([]byte) error) error {
	return errors.New("packet capture backend is not initialized")
}
