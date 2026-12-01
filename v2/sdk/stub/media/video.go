package media

import (
	"context"

	"image"

	"io"

	"sync"
	"time"

	"gomaton.dev/sdk/vdisplay"
)

// VideoOptions controls the SDK's MJPEG capture stream. Zero selects the default.
type VideoOptions struct {
	FPS         int
	JPEGQuality int
}

// VideoFrame is a complete JPEG image and its capture metadata.
type VideoFrame struct {
	Sequence   uint64
	CapturedAt time.Time
	DisplayID  int
	Width      int
	Height     int
	JPEG       []byte
}

// VideoStream samples on demand. A slow consumer does not accumulate frames.
type VideoStream struct {
	capture   func() (*image.NRGBA, error)
	display   int
	quality   int
	interval  time.Duration
	next      time.Time
	sequence  uint64
	mu        sync.Mutex
	closeOnce sync.Once
	done      chan struct{}
}

// OpenScreenVideo opens the main display as an MJPEG stream.
func OpenScreenVideo(options VideoOptions) (*VideoStream, error) {
	var r0 *VideoStream
	var r1 error
	return r0, r1
}

// OpenDisplayVideo samples the specified virtual display without mirroring the main screen.
func OpenDisplayVideo(display *vdisplay.Vdisplay, options VideoOptions) (*VideoStream, error) {
	var r0 *VideoStream
	var r1 error
	return r0, r1
}

// Next returns the next decoded-source capture encoded as JPEG.
func (s *VideoStream) Next(ctx context.Context) (VideoFrame, error) {
	var r0 VideoFrame
	var r1 error
	return r0, r1
}

// Close stops reads. It leaves a caller-owned virtual display running.
func (s *VideoStream) Close() error { var r0 error; return r0 }

// WriteMJPEG writes multipart video to w. Set the HTTP Content-Type to
// multipart/x-mixed-replace; boundary=<boundary> before calling it.
func (s *VideoStream) WriteMJPEG(ctx context.Context, w io.Writer, boundary string) error {
	var r0 error
	return r0
}
