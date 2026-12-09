//go:build android

package core

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Dasongzi1366/AutoGo/media/gomp3"
	"github.com/Dasongzi1366/AutoGo/media/oto"
)

var (
	mediaOtoOnce sync.Once
	mediaOtoCtx  *oto.Context
	mediaOtoErr  error
)

func mediaOtoContext(sampleRate, channelCount, bitDepthInBytes int) (*oto.Context, error) {
	mediaOtoOnce.Do(func() {
		var readyChan chan struct{}
		mediaOtoCtx, readyChan, mediaOtoErr = oto.NewContext(sampleRate, channelCount, bitDepthInBytes)
		if mediaOtoErr != nil {
			return
		}
		<-readyChan
	})
	return mediaOtoCtx, mediaOtoErr
}

// MediaScanFile 扫描路径path的媒体文件，将它加入媒体库中
func MediaScanFile(path string) {
	Shell("am broadcast -a android.intent.action.MEDIA_SCANNER_SCAN_FILE -d \"file://" + path + "\"")
	mediaPath := strings.Replace(path, "/sdcard", "/storage/emulated/0", 1)
	result := Shell(`content query --uri content://media/external/images/media`)
	lines := strings.Split(result, "\n")
	var mediaID string
	for _, line := range lines {
		if strings.Contains(line, "_data="+mediaPath) {
			re := regexp.MustCompile(`\b_id=([0-9]+)\b`)
			match := re.FindStringSubmatch(line)
			if len(match) == 2 {
				mediaID = match[1]
			}
			break
		}
	}
	if mediaID != "" {
		Shell("content update --uri content://media/external/images/media/" + mediaID + " --bind is_pending:i:0")
	}
}

func MediaPlayMP3(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("打开 MP3 文件失败: %w", err)
	}
	defer file.Close()

	decoder, err := gomp3.NewDecoder(file)
	if err != nil {
		return fmt.Errorf("MP3 解码初始化失败: %w", err)
	}

	ctx, err := mediaOtoContext(decoder.SampleRate(), 2, 2)
	if err != nil {
		return fmt.Errorf("音频设备初始化失败: %w", err)
	}

	player := ctx.NewPlayer(decoder)
	defer player.Close()

	player.Play()

	for player.IsPlaying() {
		time.Sleep(100 * time.Millisecond)
	}

	return nil
}

func MediaSendSMS(number, message string) {
	message = strings.ReplaceAll(message, "\\", "\\\\")
	message = strings.ReplaceAll(message, "\"", "\\\"")
	if os.Getuid() != 0 {
		Shell("am start -a android.intent.action.SENDTO -d sms:" + number + " --es sms_body \"" + message + "\"")
	} else {
		Shell("service call isms 7 i32 1 s16 \"com.android.mms\" s16 \"" + number + "\" s16 \"null\" s16 \"" + message + "\" s16 \"null\" s16 \"null\"")
	}
}
