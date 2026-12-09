//go:build ios

package oto

import (
	"errors"
	"io"
)

var errAndroidOnly = errors.New("AutoGo media/oto 仅支持 Android")

type Context struct{}

func NewContext(sampleRate int, channelCount int, bitDepthInBytes int) (*Context, chan struct{}, error) {
	return nil, nil, errAndroidOnly
}
func (c *Context) NewPlayer(r io.Reader) Player { return &silentPlayer{} }
func (c *Context) Suspend() error               { return errAndroidOnly }
func (c *Context) Resume() error                { return errAndroidOnly }
func (c *Context) Err() error                   { return errAndroidOnly }

// 占位播放器不读取输入、不启动线程，也不访问音频设备。
type silentPlayer struct{}

var _ Player = (*silentPlayer)(nil)
var _ BufferSizeSetter = (*silentPlayer)(nil)
var _ io.Seeker = (*silentPlayer)(nil)

func (p *silentPlayer) Pause()                                       {}
func (p *silentPlayer) Play()                                        {}
func (p *silentPlayer) IsPlaying() bool                              { return false }
func (p *silentPlayer) Reset()                                       {}
func (p *silentPlayer) Volume() float64                              { return 0 }
func (p *silentPlayer) SetVolume(volume float64)                     {}
func (p *silentPlayer) UnplayedBufferSize() int                      { return 0 }
func (p *silentPlayer) Err() error                                   { return errAndroidOnly }
func (p *silentPlayer) Close() error                                 { return nil }
func (p *silentPlayer) SetBufferSize(bufferSize int)                 {}
func (p *silentPlayer) Seek(offset int64, whence int) (int64, error) { return 0, errAndroidOnly }
