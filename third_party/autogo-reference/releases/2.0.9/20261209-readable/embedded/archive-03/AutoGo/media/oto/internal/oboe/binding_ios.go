//go:build ios

package oboe

import "errors"

var errAndroidOnly = errors.New("AutoGo Oboe 音频后端仅支持 Android")

func Play(sampleRate, channelCount, bitDepthInBytes int, readFunc func(buf []float32)) error {
	return errAndroidOnly
}
func Suspend() error { return errAndroidOnly }
func Resume() error  { return errAndroidOnly }
