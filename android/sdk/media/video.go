//go:build android

package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/textproto"
	"sync"
	"time"

	"gomaton.dev/sdk/images"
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
	return openVideo(0, options, func() (*image.NRGBA, error) {
		frame := images.Capture(0, 0, 0, 0)
		if frame == nil {
			return nil, errors.New("media: main screen capture failed")
		}
		return frame, nil
	})
}

// OpenDisplayVideo samples the specified virtual display without mirroring the main screen.
func OpenDisplayVideo(display *vdisplay.Vdisplay, options VideoOptions) (*VideoStream, error) {
	if display.GetDisplayId() <= 0 {
		return nil, errors.New("media: invalid virtual display")
	}
	return openVideo(display.GetDisplayId(), options, display.Capture)
}

func openVideo(display int, options VideoOptions, capture func() (*image.NRGBA, error)) (*VideoStream, error) {
	if options.FPS == 0 {
		options.FPS = 8
	}
	if options.JPEGQuality == 0 {
		options.JPEGQuality = 75
	}
	if options.FPS < 1 || options.FPS > 30 || options.JPEGQuality < 1 || options.JPEGQuality > 100 {
		return nil, errors.New("media: FPS must be 1–30 and JPEG quality 1–100")
	}
	return &VideoStream{capture: capture, display: display, quality: options.JPEGQuality,
		interval: time.Second / time.Duration(options.FPS), done: make(chan struct{})}, nil
}

// Next returns the next decoded-source capture encoded as JPEG.
func (s *VideoStream) Next(ctx context.Context) (VideoFrame, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result VideoFrame
	timer := time.NewTimer(time.Until(s.next))
	defer timer.Stop()
	select {
	case <-s.done:
		return result, io.EOF
	case <-ctx.Done():
		return result, ctx.Err()
	case <-timer.C:
	}
	select {
	case <-s.done:
		return result, io.EOF
	default:
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	started := time.Now()
	s.next = started.Add(s.interval)
	frame, err := s.capture()
	if err != nil {
		return result, err
	}
	if frame == nil || frame.Bounds().Empty() {
		return result, errors.New("media: empty frame")
	}
	var buffer bytes.Buffer
	if err = jpeg.Encode(&buffer, frame, &jpeg.Options{Quality: s.quality}); err != nil {
		return result, err
	}
	select {
	case <-s.done:
		return result, io.EOF
	default:
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	s.sequence++
	return VideoFrame{Sequence: s.sequence, CapturedAt: started, DisplayID: s.display,
		Width: frame.Bounds().Dx(), Height: frame.Bounds().Dy(), JPEG: buffer.Bytes()}, nil
}

// Close stops reads. It leaves a caller-owned virtual display running.
func (s *VideoStream) Close() error {
	s.closeOnce.Do(func() { close(s.done) })
	return nil
}

// WriteMJPEG writes multipart video to w. Set the HTTP Content-Type to
// multipart/x-mixed-replace; boundary=<boundary> before calling it.
func (s *VideoStream) WriteMJPEG(ctx context.Context, w io.Writer, boundary string) error {
	stream := multipart.NewWriter(w)
	if err := stream.SetBoundary(boundary); err != nil {
		return err
	}
	for {
		frame, err := s.Next(ctx)
		if errors.Is(err, io.EOF) {
			return stream.Close()
		}
		if err != nil {
			return err
		}
		header := textproto.MIMEHeader{"Content-Type": {"image/jpeg"},
			"Content-Length": {fmt.Sprint(len(frame.JPEG))}, "X-Sequence": {fmt.Sprint(frame.Sequence)}}
		part, err := stream.CreatePart(header)
		if err != nil {
			return err
		}
		if _, err = part.Write(frame.JPEG); err != nil {
			return err
		}
		if flusher, ok := w.(interface{ Flush() }); ok {
			flusher.Flush()
		}
	}
}
