//go:build android

// 媒体/短信（对标 AutoGo media.PlayMP3 / SendSMS）。
package media

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gomaton.dev/sdk/internal/dev"
	"gomaton.dev/sdk/media/internal/gomp3"
	"gomaton.dev/sdk/media/internal/oto"
)

var (
	otoOnce sync.Once
	otoCtx  *oto.Context
	otoErr  error
	otoRate int
)

func getOtoContext(sampleRate, channelCount, bitDepthInBytes int) (*oto.Context, error) {
	otoOnce.Do(func() {
		var readyChan chan struct{}
		otoCtx, readyChan, otoErr = oto.NewContext(sampleRate, channelCount, bitDepthInBytes)
		if otoErr != nil {
			return
		}
		<-readyChan
		otoRate = sampleRate
	})
	if otoErr == nil && otoRate != sampleRate {
		return nil, fmt.Errorf("audio context uses %d Hz", otoRate)
	}
	return otoCtx, otoErr
}

func PlayMP3(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("打开 MP3 文件失败: %w", err)
	}
	defer file.Close()

	decoder, err := gomp3.NewDecoder(file)
	if err != nil {
		return fmt.Errorf("MP3 解码初始化失败: %w", err)
	}

	ctx, err := getOtoContext(decoder.SampleRate(), 2, 2)
	if err != nil {
		absolute, pathErr := filepath.Abs(path)
		if pathErr != nil {
			return pathErr
		}
		uri := url.URL{Scheme: "file", Path: absolute}
		if _, fallbackErr := dev.Shell("am start -a android.intent.action.VIEW -d " + shellQuote(uri.String()) + " -t audio/mpeg"); fallbackErr != nil {
			return fmt.Errorf("audio context: %v; system player: %w", err, fallbackErr)
		}
		return nil
	}

	player := ctx.NewPlayer(decoder)
	defer player.Close()

	player.Play()

	for player.IsPlaying() {
		time.Sleep(100 * time.Millisecond)
	}

	return player.Err()
}

// SendSMS 打开短信界面并带上收件人与内容（不直接发送，避免越权）。
func SendSMSWithStatus(number, text string) bool {
	_, err := dev.Shell(fmt.Sprintf(
		"am start -a android.intent.action.SENDTO -d %s --es sms_body %s",
		shellQuote("sms:"+number), shellQuote(text)))
	return err == nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func SendSMS(number, text string) {
	SendSMSWithStatus(number, text)
}
