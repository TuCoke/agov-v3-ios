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
	"log"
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

func max2(a, b int) int {
	if a > b {
		return a
	}
	return b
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
// 【码率 1.5 Mbps】。一路调过来的:6 Mbps(写死)→ 2.5 → 1 → 1.5。
// 1 Mbps 实测太糊(长边 1920 上一滚就花),1.5 是往回提一档。
// 依据是我们投的内容:手机 UI 大部分时间是静止的,变化集中在滚动和转场,
// 静止时编码器根本不出帧 —— 码率的意义只在"动起来那几秒别糊"。
// 而观看端是公网/4G/多人同看,码率是【成倍放大】的成本:一台设备 2.5 Mbps、
// 三个人同看就是 7.5 Mbps 出网。默认必须站在"不卡"这一边,要清晰的人自己调高。
// 注:真正钉死默认值的是服务端 hub/video.go 的 defaultBitrate,这里是 agent 独立跑
// (无服务端覆盖 / -bitrate 未给)时的兜底,两处保持一致免得对不上。
//
// 【宽度 0 = 按屏幕自动】。原来写死 720:对 1080x1920 恰好正确(编 720x1280),
// 但对 1080x2400 编出 720x1600(偏大)、对横屏 1920x1080 编出 720x405(偏小到没法看)。
// 一个固定数字不可能同时适配这些屏 —— 交给 NewScreenSpec 按【长边】算(见 autoMaxLong)。
var (
	VideoBitRate = 6000000 // H.264 码率(bps);默认值以服务端 hub/video.go defaultBitrate 为准
	VideoWidth   = 0       // 编码宽度上限(0 = 按屏幕自动);>0 则强制,仅供调试
	// VideoFPS 请求的帧率上限。
	//
	// 【为什么 30】对标 scrcpy(默认跑 60fps 才顺):20fps 是 50ms 一跳,滚动肉眼可见地卡;
	// 30fps(33ms)明显跟手。低码率下"降帧率保每帧比特"的思路对,但 20 压过头了 ——
	// 30fps@1.5Mbps 每帧仍有 ~50kbit,清晰度够,又比 20 顺。真机实测卡顿主因就是帧率太低。
	// (编码器真正限帧靠 max-fps-to-encoder,见 VideoEncoder.java;KEY_FRAME_RATE 只管不住输入。)
	//
	// 【它是建流时定死的】运行中改不了(码率可以,帧率不行)。所以界面上没有"帧率"下拉。
	VideoFPS = 30
)

// VideoSource 是投屏视频源的抽象(【留好的升级位】)。
// 后期把 screenrecord 换成 MediaCodec+VirtualDisplay 时,只需:①新写一个实现本接口的类型;
// ②改 NewVideoSource 这一处工厂返回它——上层(core.Session / video_start 命令)零改动。
// ScreenSpec 把「抓哪块屏」和「编成多大」分成两组数,一路传到底。
//
// 【为什么要有这个类型,而不是继续传一个 "720x1280" 字符串】
// 因为"尺寸"这个词在这条链路上有三个不同含义,混用过一次就出真 bug:
//   - 设备真实尺寸  → 决定 setDisplayProjection 的【源】矩形(抓主屏哪块)
//   - 编码尺寸      → 决定编码器参数和【目标】矩形(编成多大)
//   - 全局默认宽度  → 只是起流时的默认值,不该参与运行中的判断
//
// 真实踩过的两个:
//
//	① 把编码尺寸当成源矩形传给 setDisplayProjection → 只抓到屏幕左上角一块,画面变局部放大
//	② 转屏检测拿"按全局默认宽度算出的编码尺寸"和"按本次流宽度算出的编码尺寸"比 →
//	   两者天然不等 → 每隔几秒误判一次"转屏了"就停流
//
// 用一个结构体把两组数捆在一起,上面那两种写法就写不出来了。
type ScreenSpec struct {
	ScreenW, ScreenH int // 设备真实尺寸
	EncW, EncH       int // 编码尺寸(等比缩 + 对齐后)
	TargetW          int // 起流时要求的宽度上限(0 = 自动);转屏后按它重算,不读全局默认值
}

// encAlign 编码尺寸的对齐粒度。
//
// 【为什么是 16 而不是 2】H.264 编码器普遍按宏块对齐,实测部分芯片给奇数或非 16 倍数
// 会 configure 直接失败或出花屏。对齐造成的比例误差由投影矩形 letterbox 吸收
// (成熟做法:screenrecord 遇到比例不符就等比塞进去补黑边,不拉伸)。
const encAlign = 16

// autoMaxLong 自动档的【长边】上限。targetW<=0 时按它等比缩。
//
// 【为什么限长边而不是限宽】这是成熟方案的做法:scrcpy 的 --max-size(-m)
// 限制的是"较大的那一边",minicap 同理。限宽在竖屏上凑巧正确,横屏就崩:
// 同一台 1080x1920 的手机,竖着 1080 宽、横着 1920 宽,拿同一个"宽度上限 720"去卡,
// 竖屏得到 720x1280(合理),横屏得到 720x405(整屏内容压进 40 万像素,字全糊)。
// 限长边则两个朝向都得到 1280x720 / 720x1280 —— 像素数一致,清晰度不随转屏跳变。
//
// 【为什么是 1280(720p 那一档)】
// 实测(小米 5X,SD625):896x1600 + 2Mbps 时,连续滑动只能出 ~6fps ——
// 码率/像素比太低,编码器被速率控制卡死,越动越糊越卡。
// 降到 720x1280(0.92MP)后同样的码率能养到 30fps;配合默认码率提到 6Mbps,
// 每像素 0.15~0.29 bit,和 scrcpy 的默认配比(1080p/8Mbps)同一量级。
// 1920 那一档只适合"看字"的静态场景,不适合实时操作。
// 对最主流的 1080x1920 手机它等于【原生不缩】(只做 16 对齐 → 1072x1920);
// 2K 屏(1440x3200)会缩到 864x1920,也就是"1080p 级"。
//
// 【代价必须知道】1920x1080@20fps ≈ 4100 万像素/秒,配 1 Mbps 只有 0.024 比特/像素,
// 而 720x1280@20fps 是 0.054 —— 同码率下 1080p 的块效应明显更重。
// 所以这一档搭配的默认码率应该更高(2~2.5 Mbps),要么就在界面上把码率调上去。
// 一句话:分辨率和码率是同一笔预算的两头,只动一头必然从另一头找回来。
//
// 【绝不放大】:720x1280 的低端机不会被拉成 1080x1920 —— 放大只增加带宽和编码负担,
// 一个像素的细节都变不出来。
//
// 【2026-08 定档 1600】按用户选的"省流"档:长边 1600(2K 屏 1440x3200 → 720x1600),
// 配 30fps + 2Mbps ≈ 60~90kbit/帧,手机屏看足够清晰,又省 30% 带宽/解码量。
// 分辨率和码率是同一笔预算的两头 —— 降到 1600 后 2Mbps 就够,不用再往上堆。
const autoMaxLong = 1280

// NewScreenSpec 按"宽度上限"等比缩出编码尺寸。
// targetW<=0 表示【自动】:按 autoMaxLong 限长边(不放大),见那里的注释。
func NewScreenSpec(screenW, screenH, targetW int) ScreenSpec {
	ew, eh := screenW, screenH
	if targetW <= 0 {
		// 自动档:按长边缩。用 long/short 两个变量而不是判断朝向,
		// 竖屏横屏同一套算式,少一个能写错的分支。
		if long := max2(ew, eh); long > autoMaxLong {
			ew = ew * autoMaxLong / long
			eh = eh * autoMaxLong / long
		}
	} else if ew > targetW {
		eh = eh * targetW / ew
		ew = targetW
	}
	// 【只向下对齐,不改比例的方向】:比例误差交给 letterbox,别在这里硬拉。
	ew -= ew % encAlign
	eh -= eh % encAlign
	if ew < encAlign {
		ew = encAlign
	}
	if eh < encAlign {
		eh = encAlign
	}
	return ScreenSpec{ScreenW: screenW, ScreenH: screenH, EncW: ew, EncH: eh, TargetW: targetW}
}

// EncSize 编码尺寸,形如 "720x1280"(给 screenrecord 的 --size 用)。
func (s ScreenSpec) EncSize() string { return fmt.Sprintf("%dx%d", s.EncW, s.EncH) }

// SameScreen 判断两个 spec 描述的是不是同一个屏幕朝向。
// 转屏检测【只看真实尺寸】—— 编码尺寸会随宽度上限变,拿它比会误判。
func (s ScreenSpec) SameScreen(o ScreenSpec) bool {
	return s.ScreenW == o.ScreenW && s.ScreenH == o.ScreenH
}

func (s ScreenSpec) valid() bool {
	return s.ScreenW > 0 && s.ScreenH > 0 && s.EncW > 0 && s.EncH > 0
}

// ChunkFunc 收到一段(起始码对齐的)H.264 数据 + 该帧的采集时刻 ptsUs(微秒,来自编码器
// presentationTimeUs)。ptsUs<=0 表示该源不提供 PTS(如 screenrecord),下游按墙钟/固定间隔兜底。
type ChunkFunc func(data []byte, ptsUs int64)

type VideoSource interface {
	// Start 开始出流。onChunk 收到每段(起始码对齐的)H.264 数据 + 该帧 PTS。
	Start(spec ScreenSpec, bitRate int, onChunk ChunkFunc)
	// Stop 停止出流。
	Stop()
	// Running 是否正在出流(缩略图循环据此避让)。
	Running() bool
	// Rewire 在【不重启编码器】的前提下把帧换给新的消费者。
	// 重订阅(换 publisher)必须走它:重启编码器会让硬编码器只吐约 20 帧就哑掉。
	// 没在跑时返回 false,调用方据此走正常的 Start。
	Rewire(onChunk ChunkFunc) bool
	// SetBitrate 运行中改码率,返回是否生效。
	//
	// 【放进接口而不是类型断言】:调用方(video_cfg 命令)不该关心当前是哪种源;
	// screenrecord 那条实现直接返回 false,上层据此告诉用户"这台改不了码率"。
	SetBitrate(bps int) bool
	// RequestKeyFrame 催一个关键帧(新观众加入时用),返回是否生效。
	RequestKeyFrame() bool
}

// NewVideoSource 返回视频源(【唯一切换点】)。
//
// 返回的是 autoSource:优先桥编码器(能调码率/无 180s 限制/关键帧按需),
// 不可用则自动回退 screenrecord。判据是【真起一次流看桥怎么回】,不是查安卓版本号
// —— 国产 ROM 会魔改,版本号说明不了它到底有什么。
func NewVideoSource() VideoSource {
	return &autoSource{}
}

// autoSource 自动选源 + 自动回退。
//
// 【为什么每次 Start 都重新试桥,而不是只探测一次】
// 桥是会变的:它可能上次挂了这次被 agent 重新拉起来了,也可能反过来。
// 只探一次会把偶发失败变成永久降级(或反过来,把偶发成功变成永久卡死)。
// 代价只是一次 socket 往返,发生在"有人开始看画面"的时刻,可以接受。
type autoSource struct {
	mu       sync.Mutex
	bridge   *bridgeStream
	fallback *H264Stream
	using    VideoSource // 当前实际在用的那个;nil = 没在投屏
}

func (a *autoSource) Start(spec ScreenSpec, bitRate int, onChunk ChunkFunc) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.bridge == nil {
		a.bridge = &bridgeStream{}
	}
	// 【screenrecord 已停用】它又卡、又有坑(码率是启动参数、改一次断流;180s 硬上限;
	// 不支持按需关键帧)。现在【只走 Java 桥】(虚拟屏 + MediaCodec)。
	// 桥起不来就明确报错、不再静默回退到卡的 screenrecord —— 让问题暴露出来去修桥。
	// if a.fallback == nil {
	// 	a.fallback = &H264Stream{}
	// }

	a.bridge.Start(spec, bitRate, onChunk)
	if a.bridge.Running() {
		a.using = a.bridge
		return
	}
	// 桥不行:不再回退 screenrecord。留错日志(no_avc_encoder / create_display_failed / socket 连不上),
	// 让问题暴露、去修桥,而不是悄悄给一路又卡又缺关键帧的画面。
	log.Printf("[video] 桥编码器不可用(%s),本次不投屏(screenrecord 已停用)", a.bridge.LastErr())
	a.using = nil
	// --- screenrecord 回退(已停用,先注释,别删)---
	// a.fallback.Start(spec, bitRate, onChunk)
	// a.using = a.fallback
}

func (a *autoSource) Stop() {
	a.mu.Lock()
	cur := a.using
	a.using = nil
	a.mu.Unlock()
	// 【两个都停】。只停当前那个的话,上一轮回退留下的另一个可能还在跑
	// (比如桥流断了、上层没察觉就切了源),那就成了两个编码器同时耗电。
	if a.bridge != nil {
		a.bridge.Stop()
	}
	if a.fallback != nil {
		a.fallback.Stop()
	}
	_ = cur
}

func (a *autoSource) Rewire(onChunk ChunkFunc) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.using == nil {
		return false
	}
	if a.using == VideoSource(a.bridge) && a.bridge != nil {
		return a.bridge.Rewire(onChunk)
	}
	return false
}

func (a *autoSource) Running() bool {
	a.mu.Lock()
	cur := a.using
	a.mu.Unlock()
	return cur != nil && cur.Running()
}

func (a *autoSource) SetBitrate(bps int) bool {
	a.mu.Lock()
	cur := a.using
	a.mu.Unlock()
	return cur != nil && cur.SetBitrate(bps)
}

func (a *autoSource) RequestKeyFrame() bool {
	a.mu.Lock()
	cur := a.using
	a.mu.Unlock()
	return cur != nil && cur.RequestKeyFrame()
}

// Kind 返回当前源的名字,给服务端/控制台显示"这台用的哪条视频源"。
//
// 这不是装饰:兼容性数据只能从真实设备群里长出来 —— 控制台上能看到
// 哪些机型走了桥、哪些回退了,才知道下一步该修谁。
func (a *autoSource) Kind() string {
	a.mu.Lock()
	cur := a.using
	a.mu.Unlock()
	switch cur {
	case nil:
		return "idle"
	case VideoSource(a.bridge):
		return "bridge"
	default:
		return "screenrecord"
	}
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

// Rewire screenrecord 源暂不支持换 sink(screenrecord 已停用,走不到这里)。
func (s *H264Stream) Rewire(onChunk ChunkFunc) bool { return false }

// SetBitrate 恒返回 false —— screenrecord 的 --bit-rate 是【启动参数】,运行中改不了。
// 上层据此告诉用户"这台机器改不了码率"(而不是假装成功然后什么也没变)。
func (s *H264Stream) SetBitrate(int) bool { return false }

// RequestKeyFrame 恒返回 false —— screenrecord 没有"按需要关键帧"这种接口,
// 这也正是静止画面会黑屏、新观众要等下一个 I 帧的根因(服务端只能用 GOP 缓存兜)。
func (s *H264Stream) RequestKeyFrame() bool { return false }

// Start 开始投屏。onChunk 收到每段(起始码对齐的)H.264 数据(screenrecord 无 PTS,传 0)。
func (s *H264Stream) Start(spec ScreenSpec, bitRate int, onChunk ChunkFunc) {
	if !spec.valid() {
		log.Printf("[video] screenrecord 起流失败:尺寸无效 %+v", spec)
		return
	}
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()
	go s.loop(spec, bitRate, onChunk)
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

// CurrentScreen 由 main 注入,返回【当前朝向下的设备真实尺寸】。
//
// 用回调而不是让 capture import device:capture 是底层能力包,反过来依赖
// 设备信息包会把依赖方向拧成环(core 已经 import capture 了)。
//
// 【为什么返回真实尺寸而不是编码尺寸】旧版返回的是"按全局默认宽度算出的编码尺寸",
// 于是任何用非默认宽度起的流,拿它做转屏判断都会立刻误判(两个值天然不等)。
// 真实尺寸是唯一和"屏幕转没转"一一对应的量;编码尺寸由各条流自己按 spec.TargetW 重算。
var CurrentScreen func() (int, int)

// currentSpec 按【当前真实朝向】和给定的宽度上限重算一份 spec。
// 拿不到真实尺寸(钩子没注入)时返回 ok=false,调用方保持原样即可。
func currentSpec(targetW int) (ScreenSpec, bool) {
	if CurrentScreen == nil {
		return ScreenSpec{}, false
	}
	w, h := CurrentScreen()
	if w <= 0 || h <= 0 {
		return ScreenSpec{}, false
	}
	return NewScreenSpec(w, h, targetW), true
}

// 旋转跟随的两个参数。
//
// screenrecord 的 --size 是【启动参数】,中途改不了,所以方向变了只能重开流 ——
// 成熟方案也是这么做的:scrcpy 在"显示尺寸变化导致捕获源失效"时 reset 编码器,
// 开一个新的编码会话(见 Genymobile/scrcpy 的 doc/video.md)。
//
// stableHits 是【去抖】,不能省。第一版没有它,真机上直接震荡:
//
//	720x1600 → 720x324 → 720x1600 → 720x324 …  每 5~7 秒一次,画面反复闪断
//
// 当时的场景是个病态源:那个 App 没声明 screenOrientation(跟随传感器),
// 而手机横放在桌上恰好接近临界角,系统就在竖/横之间反复判定 —— 屏幕自己在抖,
// 不是我们读错了。去抖挡不住那种持续抖动(它本来也不该挡:手机真在抖),
// 但能挡住转屏过程中的瞬时中间态,那才是它的职责。
const (
	rotationPoll = 1 * time.Second
	stableHits   = 3 // 连续 3 次读到同一个新尺寸(≈3 秒)才认为方向真的变了
)

func (s *H264Stream) loop(spec ScreenSpec, bitRate int, onChunk ChunkFunc) {
	for s.isRunning() {
		// 每轮重算尺寸:屏幕可能在上一段流跑着的时候转过了。
		// (外层循环本来就会因 --time-limit 180 到期而重入,顺路刷新。)
		// 【按 spec.TargetW 重算,不读全局默认宽度】—— 否则用非默认宽度起的流,
		// 每次重入都会被"纠正"回默认宽度。
		cur := spec
		if now, ok := currentSpec(spec.TargetW); ok {
			cur = now
		}
		cmd := exec.Command("/system/bin/screenrecord",
			"--output-format=h264", "--size", cur.EncSize(),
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
		stopWatch := make(chan struct{})
		go s.watchSize(cur, cmd, stopWatch)
		s.pump(stdout, onChunk)
		close(stopWatch)
		_ = cmd.Wait()
	}
}

// watchSize 盯着屏幕朝向,确认稳定变化后杀掉当前 screenrecord —— 外层循环随即用新尺寸重开。
//
// 不重开的后果不是"方向歪"而是【画面缩小】:横屏 3200×1440 塞进竖框 720×1600 时,
// 只能按两个方向里小的那个比例缩(720/3200=0.225),结果 720×324 躺在正中、
// 上下各 638px 黑边,内容只占整帧高度的 20%。反过来(竖内容进横框)就是左右黑边。
func (s *H264Stream) watchSize(cur ScreenSpec, cmd *exec.Cmd, stop <-chan struct{}) {
	if CurrentScreen == nil {
		return
	}
	t := time.NewTicker(rotationPoll)
	defer t.Stop()
	var cand ScreenSpec // 候选新朝向
	var hits int        // 它连续出现了几次
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if !s.isRunning() {
				return
			}
			// 【只比真实尺寸】—— 编码尺寸会随宽度上限变,拿它比会误判成转屏。
			now, ok := currentSpec(cur.TargetW)
			switch {
			case !ok || now.SameScreen(cur):
				cand, hits = ScreenSpec{}, 0 // 又回到当前朝向 → 刚才那下是抖动,清空候选
			case !now.SameScreen(cand):
				cand, hits = now, 1 // 换了个新候选,重新计数
			default:
				hits++
				if hits < stableHits {
					continue
				}
				log.Printf("[video] 屏幕朝向稳定变化 %dx%d → %dx%d(连续 %d 次),重开编码流",
					cur.ScreenW, cur.ScreenH, now.ScreenW, now.ScreenH, hits)
				if cmd.Process != nil {
					_ = cmd.Process.Kill() // pump 随之返回,外层循环用新尺寸重启
				}
				return
			}
		}
	}
}

// pump 从 H.264 裸流按 NAL 边界切分整段发出;空闲 100ms 刷出扣留的 NAL
// (解决静止画面首个 IDR 被永久扣住导致网页黑屏)。
func (s *H264Stream) pump(r io.Reader, onChunk ChunkFunc) {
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
					onChunk(buf[:b], 0) // screenrecord 无 PTS,传 0(下游按墙钟兜底)
					rem := make([]byte, len(buf)-b)
					copy(rem, buf[b:])
					buf = rem
				}
			}
		case <-idle.C:
			if started && len(buf) > 4 && time.Since(lastData) >= 100*time.Millisecond {
				onChunk(buf, 0)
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
