package core

import (
	"context"
	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/stream"
)

func init() {
	stream.Capture = func(ctx context.Context, c stream.Config) error {
		return bridge.RunAVC(ctx, c.DisplayID, c.Width, c.Height, c.Bitrate, c.FPS, func(data []byte) error {
			deliverH264(c.DisplayID, data)
			return nil
		})
	}
}
