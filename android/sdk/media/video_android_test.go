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
	"testing"
)

type frameSink struct {
	bytes.Buffer
	stream *VideoStream
}

func (w *frameSink) Flush() { w.stream.Close() }

func TestMultipartAndStreamLifecycle(t *testing.T) {
	capture := func() (*image.NRGBA, error) { return image.NewNRGBA(image.Rect(0, 0, 9, 7)), nil }
	for _, o := range []VideoOptions{{FPS: -1}, {FPS: 31}, {JPEGQuality: 101}, {JPEGQuality: -1}} {
		if _, err := openVideo(2, o, capture); err == nil {
			t.Fatal(o)
		}
	}
	if _, err := OpenDisplayVideo(nil, VideoOptions{}); err == nil {
		t.Fatal("nil display accepted")
	}
	s, err := openVideo(7, VideoOptions{}, capture)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	w := &frameSink{stream: s}
	if err := s.WriteMJPEG(context.Background(), w, "invalid\nboundary"); err == nil {
		t.Fatal("invalid boundary accepted")
	}
	if err := s.WriteMJPEG(context.Background(), w, "frames"); err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(w, "frames")
	part, err := reader.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(part)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 9 || cfg.Height != 7 || part.Header.Get("Content-Length") != fmt.Sprint(len(data)) || part.Header.Get("X-Sequence") != "1" {
		t.Fatal(cfg, part.Header, err)
	}
	if _, err := reader.NextPart(); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	if _, err := s.Next(context.Background()); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}
func TestFailedCaptureDoesNotAdvanceSequence(t *testing.T) {
	calls := 0
	expected := errors.New("capture failed")
	s, err := openVideo(7, VideoOptions{FPS: 30}, func() (*image.NRGBA, error) {
		calls++
		switch calls {
		case 1:
			return nil, expected
		case 2:
			return nil, nil
		}
		return image.NewNRGBA(image.Rect(0, 0, 3, 2)), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Next(ctx); !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatal(err, calls)
	}
	if _, err := s.Next(context.Background()); !errors.Is(err, expected) {
		t.Fatal(err)
	}
	if _, err := s.Next(context.Background()); err == nil {
		t.Fatal("empty frame accepted")
	}
	f, err := s.Next(context.Background())
	if err != nil || f.Sequence != 1 || f.DisplayID != 7 {
		t.Fatal(f, err)
	}
}
