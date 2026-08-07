// Package capture 屏幕采集(仿 AutoGo 采集能力):
//   - ScreencapGray:raw 截图转灰度(找图用,快)
//   - Thumbnail/Screenshot:截图转 JPEG(网格缩略图 / 按需高清)
//   - H264Stream:screenrecord 出 H.264 裸流(投屏)
package capture

import (
	"bufio"
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os/exec"
	"sync"
	"time"
)

// ScreencapGray 执行 raw screencap 并转灰度,返回灰度缓冲、宽、高。免 root。
func ScreencapGray() ([]byte, int, int, error) {
	raw, err := exec.Command("/system/bin/screencap").Output()
	if err != nil || len(raw) < 16 {
		return nil, 0, 0, fmt.Errorf("screencap 失败: %v", err)
	}
	le := func(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 | int(b[3])<<24 }
	w, h := le(raw[0:4]), le(raw[4:8])
	for _, hdr := range []int{16, 12} {
		if w > 0 && h > 0 && len(raw) == hdr+w*h*4 {
			px := raw[hdr:]
			g := make([]byte, w*h)
			for i := 0; i < w*h; i++ {
				g[i] = byte((int(px[i*4])*299 + int(px[i*4+1])*587 + int(px[i*4+2])*114) / 1000)
			}
			return g, w, h, nil
		}
	}
	return nil, 0, 0, fmt.Errorf("raw 截图头解析失败(len=%d)", len(raw))
}

// ScreencapRGB 执行 raw screencap 并转 RGB(YOLO 检测用),返回 RGB 缓冲(w*h*3)、宽、高。免 root。
func ScreencapRGB() ([]byte, int, int, error) {
	raw, err := exec.Command("/system/bin/screencap").Output()
	if err != nil || len(raw) < 16 {
		return nil, 0, 0, fmt.Errorf("screencap 失败: %v", err)
	}
	le := func(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 | int(b[3])<<24 }
	w, h := le(raw[0:4]), le(raw[4:8])
	for _, hdr := range []int{16, 12} {
		if w > 0 && h > 0 && len(raw) == hdr+w*h*4 {
			px := raw[hdr:]
			rgb := make([]byte, w*h*3)
			for i := 0; i < w*h; i++ {
				rgb[i*3] = px[i*4]     // R
				rgb[i*3+1] = px[i*4+1] // G
				rgb[i*3+2] = px[i*4+2] // B(丢弃 A)
			}
			return rgb, w, h, nil
		}
	}
	return nil, 0, 0, fmt.Errorf("raw 截图头解析失败(len=%d)", len(raw))
}

// screencapPNG 返回 screencap -p 的 PNG 字节。
func screencapPNG() ([]byte, error) {
	return exec.Command("sh", "-c", "screencap -p").Output()
}

// Thumbnail 缩略图 JPEG(网格用,省流量)。targetW 目标宽,quality 1-100。
func Thumbnail(targetW, quality int) []byte {
	p, err := screencapPNG()
	if err != nil || len(p) == 0 {
		return nil
	}
	return downscaleJPEG(p, targetW, quality)
}

// Screenshot 按需高清截图 JPEG。
func Screenshot(targetW, quality int) []byte { return Thumbnail(targetW, quality) }

func downscaleJPEG(pngData []byte, targetW, quality int) []byte {
	src, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil
	}
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 {
		return nil
	}
	tw, th := sw, sh
	if sw > targetW {
		tw = targetW
		th = sh * targetW / sw
	}
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	for y := 0; y < th; y++ {
		syy := b.Min.Y + y*sh/th
		for x := 0; x < tw; x++ {
			dst.Set(x, y, src.At(b.Min.X+x*sw/tw, syy))
		}
	}
	var buf bytes.Buffer
	if jpeg.Encode(&buf, dst, &jpeg.Options{Quality: quality}) != nil {
		return nil
	}
	return buf.Bytes()
}

// ScreenshotRegion 区域截图(对标 AutoGo images.CaptureScreen(x1,y1,x2,y2))。
// 坐标归一化 0..1(和 tap 等一致);nx2/ny2<=0 表示到边。screencap 全屏 RGB 后裁剪 → JPEG。
// 注:AutoGo 从 ashmem 常驻帧裁(零拷贝);我们无常驻帧,按需 screencap 再裁——功能等价,慢一点(可接受)。
func ScreenshotRegion(nx1, ny1, nx2, ny2 float64, quality int) []byte {
	rgb, w, h, err := ScreencapRGB()
	if err != nil || w <= 0 || h <= 0 {
		return nil
	}
	x1 := clampi(int(nx1*float64(w)), 0, w)
	y1 := clampi(int(ny1*float64(h)), 0, h)
	x2 := clampi(int(nx2*float64(w)), 0, w)
	y2 := clampi(int(ny2*float64(h)), 0, h)
	if nx2 <= 0 {
		x2 = w
	}
	if ny2 <= 0 {
		y2 = h
	}
	if x1 >= x2 || y1 >= y2 {
		return nil
	}
	cw, ch := x2-x1, y2-y1
	img := image.NewNRGBA(image.Rect(0, 0, cw, ch))
	for y := 0; y < ch; y++ {
		for x := 0; x < cw; x++ {
			si := ((y1+y)*w + (x1 + x)) * 3
			di := y*img.Stride + x*4
			img.Pix[di], img.Pix[di+1], img.Pix[di+2], img.Pix[di+3] = rgb[si], rgb[si+1], rgb[si+2], 255
		}
	}
	if quality <= 0 {
		quality = 80
	}
	var buf bytes.Buffer
	if jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}) != nil {
		return nil
	}
	return buf.Bytes()
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// 投屏编码参数(可由命令行覆盖,见 agent -bitrate / -vwidth)。
//
// 码率原来写死 6 Mbps,而画面只有 720 宽 —— 这个尺寸 2~2.5 Mbps 就够看,
// 6 Mbps 纯属浪费,还会直接压垮带宽不够的观看端(手机 4G、公网),
// 多人同看时更是成倍放大。降到 2.5 Mbps 是画质和流畅的平衡点。
var (
	VideoBitRate = 2500000 // H.264 码率(bps)
	VideoWidth   = 720     // 编码宽度上限,按设备比例等比缩
)

// VideoSource 是投屏视频源的抽象(【留好的升级位】)。
// 后期把 screenrecord 换成 MediaCodec+VirtualDisplay 时,只需:①新写一个实现本接口的类型;
// ②改 NewVideoSource 这一处工厂返回它——上层(core.Session / video_start 命令)零改动。
type VideoSource interface {
	// Start 开始出流。size 如 "720x1280";onChunk 收到每段(起始码对齐的)H.264 数据。
	Start(size string, bitRate int, onChunk func([]byte))
	// Stop 停止出流。
	Stop()
	// Running 是否正在出流(缩略图循环据此避让)。
	Running() bool
}

// NewVideoSource 返回当前视频源实现(【唯一切换点】)。
//
// 现状:screenrecord(H264Stream)——零依赖、真机稳。局限:180s 硬上限须重启、仅主屏、
// 延迟偏高、--output-format=h264 是隐藏 flag(个别 ROM/模拟器可能没有或出不了帧)。
//
// TODO(视频升级,后期大概率要做):需要「多屏 / 低延迟 / 按需关键帧 / 模拟器也稳」时,
// 新增 mediacodecStream(VirtualDisplay + MediaCodec,自研,对标 AutoGo 闭源那套),
// 实现 VideoSource 后把下面这行换成它即可。方案见 docs/memory/video-capture-todo.md。
func NewVideoSource() VideoSource {
	return &H264Stream{}
}

// H264Stream 用 screenrecord 出 H.264,按 NAL 边界把整段交给 onChunk。
type H264Stream struct {
	mu      sync.Mutex
	running bool
	cmd     *exec.Cmd
}

func (s *H264Stream) isRunning() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.running }

// Running 报告是否正在投屏(缩略图循环据此避让)。
func (s *H264Stream) Running() bool { return s.isRunning() }

// Start 开始投屏。size 如 "720x1280";onChunk 收到每段(起始码对齐的)H.264 数据。
func (s *H264Stream) Start(size string, bitRate int, onChunk func([]byte)) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()
	go s.loop(size, bitRate, onChunk)
}

// Stop 停止投屏。
func (s *H264Stream) Stop() {
	s.mu.Lock()
	s.running = false
	cmd := s.cmd
	s.cmd = nil
	s.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (s *H264Stream) loop(size string, bitRate int, onChunk func([]byte)) {
	for s.isRunning() {
		cmd := exec.Command("/system/bin/screenrecord",
			"--output-format=h264", "--size", size,
			"--bit-rate", fmt.Sprintf("%d", bitRate), "--time-limit", "180", "-")
		stdout, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			return
		}
		s.mu.Lock()
		if !s.running { // Stop 抢在赋值前跑了(它没杀到);这里补杀,别让 screenrecord 残留到 --time-limit
			s.mu.Unlock()
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return
		}
		s.cmd = cmd
		s.mu.Unlock()
		s.pump(stdout, onChunk)
		_ = cmd.Wait()
	}
}

// pump 从 H.264 裸流按 NAL 边界切分整段发出;空闲 100ms 刷出扣留的 NAL
// (解决静止画面首个 IDR 被永久扣住导致网页黑屏)。
func (s *H264Stream) pump(r io.Reader, onChunk func([]byte)) {
	dataCh := make(chan []byte, 64)
	done := make(chan struct{})
	go func() {
		br := bufio.NewReaderSize(r, 1<<20)
		tmp := make([]byte, 64*1024)
		for {
			n, err := br.Read(tmp)
			if n > 0 {
				c := make([]byte, n)
				copy(c, tmp[:n])
				select {
				case dataCh <- c:
				case <-done:
					return
				}
			}
			if err != nil {
				close(dataCh)
				return
			}
		}
	}()
	defer close(done)

	buf := make([]byte, 0, 1<<20)
	started := false
	lastData := time.Now()
	idle := time.NewTicker(50 * time.Millisecond)
	defer idle.Stop()
	for s.isRunning() {
		select {
		case c, ok := <-dataCh:
			if !ok {
				return
			}
			lastData = time.Now()
			buf = append(buf, c...)
			if !started {
				if i := firstStartCode(buf); i >= 0 {
					buf = buf[i:]
					started = true
				} else if len(buf) > 1<<20 {
					buf = buf[:0]
				}
			}
			if started {
				if b := lastBoundary(buf); b > 0 {
					onChunk(buf[:b])
					rem := make([]byte, len(buf)-b)
					copy(rem, buf[b:])
					buf = rem
				}
			}
		case <-idle.C:
			if started && len(buf) > 4 && time.Since(lastData) >= 100*time.Millisecond {
				onChunk(buf)
				buf = buf[:0]
			}
		}
	}
}

func findSC(b []byte, from int) int {
	for i := from; i+2 < len(b); i++ {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			return i
		}
	}
	return -1
}
func firstStartCode(b []byte) int {
	i := findSC(b, 0)
	if i < 0 {
		return -1
	}
	if i > 0 && b[i-1] == 0 {
		return i - 1
	}
	return i
}
func lastBoundary(b []byte) int {
	last := -1
	for i := 0; ; {
		j := findSC(b, i)
		if j < 0 {
			break
		}
		last = j
		i = j + 3
	}
	if last <= 0 {
		return 0
	}
	if b[last-1] == 0 {
		return last - 1
	}
	return last
}
