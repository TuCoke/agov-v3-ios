package capture

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"autogov1/v2/device/android/input"
)

// videoSocket 视频专用抽象 socket(Java 侧 LocalServerSocket("autogov-video") 监听)。
//
// 【为什么不和命令通道共用】命令通道(@autogov-bridge)是严格一问一答、串行加锁的:
// Go 侧持锁写请求再读回执。视频是持续推流,混进去要改协议和两侧读循环,
// 而且大流量会和控件树/注入互相拖累(服务端"慢客户端拖垮全场"就是这个教训)。
// 分开之后视频这条崩了也不影响点击和控件树。
const videoSocket = "@autogov-video"

// 帧率取 capture.VideoFPS(默认 20,可由服务端下发或 -vfps 覆盖)。
// 真实帧率取决于画面变化 —— 静止时编码器根本不出帧,这是好事(省流量),
// 中途加入的观众靠 vid.key 主动催关键帧,不靠密集 I 帧伺候。

// rotationPollBridge 转屏轮询间隔。虚拟屏的尺寸是建流时定的,中途转屏必须重开,
// 否则画面会被塞进旧比例的框里(黑边/压扁)。
const rotationPollBridge = 2 * time.Second

// bridgeStream 经 utils 桥出 H.264:虚拟屏 + MediaCodec 硬件编码。
//
// 相对 screenrecord(H264Stream)多出来的能力:
//   - 码率运行中可改,不断流(screenrecord 的 --bit-rate 是启动参数,改一次断 1~2 秒)
//   - 没有 180 秒硬上限(screenrecord 每 180 秒必须重开,有小断点)
//   - 关键帧可按需请求(新观众秒开;静止画面不再黑屏)
//   - 帧率可控
//
// 为什么编码器放在 Java 桥里而不是 cgo:真机验过两条路 —— 原生那条在 Android 8.1 能跑,
// 但 9 上 5 个关键 libgui 符号全消失,而且从 Surface 抠 IGraphicBufferProducer 要猜内存偏移,
// 猜错直接 SIGSEGV(会把整个 agent 带走)。Java 反射同一份 dex 在 8.1/9 都一次跑通,
// 失败只是抛异常、可降级。详见 VideoEncoder.java 的类注释和 docs/memory/video-capture-todo.md。
type bridgeStream struct {
	mu      sync.Mutex
	running bool
	conn    net.Conn
	stop    chan struct{}
	lastErr string

	// 转屏自愈要用:记住本次流的 spec、码率和回调,重开时原样再来一遍。
	//
	// 【为什么自己重开而不是停掉等上层】上层(服务端)只在"首个观众/重连"时发 video_start,
	// 没有"转屏了请重发"这条路。停掉不重开的表现是【转屏后画面永久停住】。
	// 成熟做法也是自愈:screenrecord 检测到方向变化自己重开,scrcpy 的编码器在旋转时 reset 后继续。
	// 我们自己的 H264Stream.loop 本来也是这个模式(外层 loop 用新尺寸重入)。
	spec         ScreenSpec
	bitRate      int
	onChunk      ChunkFunc
	lastFrame    time.Time // 最近一帧到达时间,判断画面静止用
	lastRecovery time.Time // 静止画面恢复冷却，不能因多个观众催帧反复重启。
}

// LastErr 最近一次起流失败的原因。给 autoSource 打降级日志用 ——
// 没有它的话线上只会看到"投屏走了 screenrecord",查不出到底是编码器不行还是虚拟屏不行。
func (s *bridgeStream) LastErr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lastErr == "" {
		return "未知"
	}
	return s.lastErr
}

func (s *bridgeStream) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// Start 起流。size 形如 "720x1280"。
//
// 【同步判断成败】:先发 vid.start 等桥的回执(它会同步做完选编码器/configure/
// createInputSurface/建虚拟屏/start),ok 了再连视频 socket。这样调用方靠 Running()
// 就能立刻知道这台机器行不行 —— 而不是"等几秒看有没有帧"那种又慢又不准的猜法。
func (s *bridgeStream) Start(spec ScreenSpec, bitRate int, onChunk ChunkFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.startLocked(spec, bitRate, onChunk)
}

// startLocked 真正起流。调用方须持 s.mu。
func (s *bridgeStream) startLocked(spec ScreenSpec, bitRate int, onChunk ChunkFunc) {
	if s.running {
		return
	}
	s.lastErr = ""
	if !spec.valid() {
		s.lastErr = fmt.Sprintf("尺寸无效 %+v", spec)
		return
	}
	s.spec, s.bitRate, s.onChunk = spec, bitRate, onChunk

	// 【必须把两组尺寸都发过去】。桥要用真实尺寸做投影的【源】矩形、编码尺寸做【目标】矩形:
	//   源 = 抓主屏哪块   目标 = 编成多大(比例不符时 letterbox 补黑边)
	// 只发一组的后果:桥拿编码尺寸当源矩形 → 只抓到屏幕左上角一块 → 画面变成局部放大。
	ack, ok := motion.UtilsExec(fmt.Sprintf("vid.start %d %d %d %d %d %d",
		spec.ScreenW, spec.ScreenH, spec.EncW, spec.EncH, bitRate, VideoFPS))
	if !ok {
		// 桥明确告诉我们为什么不行(no_avc_encoder / create_display_failed / 异常名)。
		// 这条信息要留住:它决定了这台机器以后该不该再试。
		s.lastErr = ack
		// 必须打日志:以前只存 lastErr,起流失败在日志里完全看不见,进去没画面就只能靠猜。
		log.Printf("[video] 桥起流失败: %s(屏幕%dx%d 编码%dx%d @%d)", ack, spec.ScreenW, spec.ScreenH, spec.EncW, spec.EncH, bitRate)
		return
	}

	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: videoSocket, Net: "unix"})
	if err != nil {
		// 桥那边已经起流了,这里连不上就得让它停下,否则编码器白跑、白耗电。
		_, _ = motion.UtilsExec("vid.stop")
		s.lastErr = "连视频 socket 失败: " + err.Error()
		log.Printf("[video] 桥起流后连不上视频 socket: %v", err)
		return
	}

	s.conn = conn
	s.stop = make(chan struct{})
	s.running = true
	s.lastFrame = time.Now()
	log.Printf("[video] 桥编码器已起流 屏幕%dx%d→编码%dx%d @%d bps(桥回执 %s)",
		spec.ScreenW, spec.ScreenH, spec.EncW, spec.EncH, bitRate, ack)

	go s.pump(conn, s.stop, onChunk)
	go s.watchRotation(spec, s.stop)
}

// Stop 停流。幂等。
func (s *bridgeStream) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
	ack, ok := motion.UtilsExec("vid.stop") // 与 Start 串行，旧停止命令不能关闭刚启动的新流。
	if !ok {
		log.Printf("[video] 桥停流未成功: %s", ack)
	}
}

// stopLocked 只清本地状态(不发命令)。调用方须持 s.mu。
func (s *bridgeStream) stopLocked() {
	conn, stop := s.conn, s.stop
	s.running, s.conn, s.stop = false, nil, nil
	if stop != nil {
		close(stop)
	}
	if conn != nil {
		_ = conn.Close()
	}
}

// SetBitrate 运行中改码率。桥侧走 MediaCodec.setParameters —— 编码器不重启、流不断。
//
// 这是换掉 screenrecord 最主要的动机:公网/4G 观看时卡,得能当场降码率,
// 而 screenrecord 只能重开流(画面断 1~2 秒),等于不能调。
func (s *bridgeStream) SetBitrate(bps int) bool {
	if !s.Running() {
		return false
	}
	_, ok := motion.UtilsExec(fmt.Sprintf("vid.cfg %d", bps))
	if ok {
		log.Printf("[video] 码率改为 %d bps(未重启编码器)", bps)
	}
	return ok
}

// RequestKeyFrame 催一个关键帧。新观众加入时用。
//
// 有了它,服务端那套"新观众要等下一个关键帧"和"静止画面 IDR 被扣留导致黑屏"
// 两个老问题就从根上解决了(见 docs/memory/video-static-idr-hold.md)。
func (s *bridgeStream) RequestKeyFrame() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return false
	}
	// 普通催帧只请求同步帧。部分 ROM 静止时不产帧，允许有冷却的恢复，
	// 但不能把 400ms 的正常静止当故障。状态锁覆盖整个替换，停止/换 sink
	// 必须等待替换结束，避免旧请求在 Stop 后把编码器重新启动。
	if time.Since(s.lastFrame) > 2*time.Second && time.Since(s.lastRecovery) >= 15*time.Second {
		spec, br, sink := s.spec, s.bitRate, s.onChunk
		s.lastRecovery = time.Now()
		s.stopLocked()
		if ack, ok := motion.UtilsExec("vid.stop"); !ok {
			s.lastErr = "静止画面恢复时停流失败: " + ack
			log.Printf("[video] %s", s.lastErr)
			return false
		}
		s.startLocked(spec, br, sink)
		return s.running
	}
	_, ok := motion.UtilsExec("vid.key")
	return ok
}

// noteFrame 记录一帧到达时间(RequestKeyFrame 据此判断画面是否静止)。
func (s *bridgeStream) noteFrame() {
	s.mu.Lock()
	s.lastFrame = time.Now()
	s.mu.Unlock()
}

// pump 读 [8 字节大端 PTS(微秒)][4 字节大端长度][H.264 数据],整段 + PTS 交给 onChunk。
//
// 帧格式和命令通道一致,不是巧合:两边都要"任意大小、无行长限制、能装二进制",
// 长度前缀是最省事的答案(桥的协议注释里也写了同一个理由)。PTS 前缀是为了让 WebRTC 发布端
// 用真实采集时刻打 RTP 时间戳(变帧率下画面才平顺,抄 scrcpy 的传输协议)。
func (s *bridgeStream) pump(conn net.Conn, stop <-chan struct{}, onChunk ChunkFunc) {
	var hdr [12]byte // [8B PTS][4B len]
	for {
		select {
		case <-stop:
			return
		default:
		}
		// 不设读超时:静止画面本来就长时间没有帧,超时会把正常情况误判成断线。
		// 真断线时 ReadFull 会直接返回错误。
		if _, err := io.ReadFull(conn, hdr[:]); err != nil {
			s.dropped(conn, err)
			return
		}
		ptsUs := int64(binary.BigEndian.Uint64(hdr[0:8]))
		n := binary.BigEndian.Uint32(hdr[8:12])
		if n == 0 || n > maxVideoFrameBytes {
			// 长度异常 = 流错位,继续读只会读出垃圾。断掉让上层重来。
			s.dropped(conn, fmt.Errorf("帧长度异常 %d", n))
			return
		}
		buf := make([]byte, n)
		if _, err := io.ReadFull(conn, buf); err != nil {
			s.dropped(conn, err)
			return
		}
		// 【每帧现取 sink,不是启动时捕获的 onChunk 参数】。
		// 重订阅时要换新的 publisher,但【不能】为此重启编码器:
		// 实测重起后硬编码器只吐约 20 帧就再也不出帧,观感就是"连上一秒然后黑屏"。
		// 这里每帧读一次当前 sink,Rewire 只换回调、流和编码器一直活着。
		s.noteFrame()
		if fn := s.currentSink(); fn != nil {
			fn(buf, ptsUs)
		}
	}
}

// maxVideoFrameBytes 单帧上限。一个 1080 宽的关键帧实测 30~50KB,
// 给到 8MB 是纯保险丝:超过这个数只可能是流错位,不可能是真帧。
const maxVideoFrameBytes = 8 << 20

// dropped 视频通道断了。
//
// 【必须把 running 置回 false】—— 否则上层以为还在投屏、不会重开,
// 表现是"画面卡死在最后一帧",而这种现象最容易被当成网络问题查半天。
//
// 【还必须告诉桥停下来】—— 否则那边编码器继续跑、没人读,白耗电还占着虚拟屏。
// 成熟做法同理:minicap 是"socket 断开就停止捕获",scrcpy 是 server 直接退出;
// 我们的桥要长期活(还管注入/控件树),所以只停编码器、不退进程。
func (s *bridgeStream) dropped(conn net.Conn, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn != conn {
		return // 旧 pump 的迟到错误不能清掉替换后的编码流。
	}
	was := s.running
	s.stopLocked()
	if was {
		log.Printf("[video] 桥视频通道断开: %v", err)
		_, _ = motion.UtilsExec("vid.stop")
	}
}

// watchRotation 盯着屏幕朝向,稳定变化后【自己重开流】。
//
// 虚拟屏的尺寸在建流时就定死了,中途转屏不重开,画面会被等比塞进旧比例的框里
// —— 表现是大片黑边或被压扁。
//
// 两个关键点:
//
//	① 【只比真实尺寸】(SameScreen)。比编码尺寸会误判:编码尺寸随宽度上限变,
//	   而"屏幕转没转"只和真实尺寸有关。用非默认宽度起的流曾因此每隔几秒被误判一次。
//	② 【自己重开,不是停掉等上层】。上层只在"首个观众/重连"时发 video_start,
//	   没有"转屏了请重发"这条路 —— 停掉不重开就是转屏后画面永久停住。
//
// 去抖沿用 H264Stream 的做法:连续 stableHits 次读到同一个新朝向才动,
// 避开转屏过程中的瞬时中间态。
func (s *bridgeStream) watchRotation(cur ScreenSpec, stop <-chan struct{}) {
	if CurrentScreen == nil {
		return
	}
	var cand ScreenSpec
	var hits int
	for {
		select {
		case <-stop:
			return
		case <-time.After(rotationPollBridge):
		}
		if !s.Running() {
			return
		}
		now, ok := currentSpec(cur.TargetW)
		switch {
		case !ok || now.SameScreen(cur):
			cand, hits = ScreenSpec{}, 0 // 回到原朝向 → 刚才那下是抖动
		case !now.SameScreen(cand):
			cand, hits = now, 1
		default:
			hits++
			if hits < stableHits {
				continue
			}
			log.Printf("[video] 屏幕朝向稳定变化 %dx%d → %dx%d,重开桥编码流",
				cur.ScreenW, cur.ScreenH, now.ScreenW, now.ScreenH)
			s.restart(now)
			return // 新流有自己的 watchRotation,这条退出
		}
	}
}

// restart 用新朝向重开流,onChunk 沿用原来那个 —— 对上层完全无感。
func (s *bridgeStream) restart(spec ScreenSpec) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return // 用户已停流，转屏观察者不能复活它。
	}
	bitRate, onChunk := s.bitRate, s.onChunk
	s.stopLocked()

	// 出锁发 vid.stop(UtilsExec 会阻塞等回执),再重新起。
	_, _ = motion.UtilsExec("vid.stop")

	s.startLocked(spec, bitRate, onChunk)
	failed := !s.running
	if failed {
		// 重开失败(比如转屏瞬间编码器忙)。不在这里死循环重试 ——
		// running=false 之后,上层下次 Start 会重新探测,也可能直接回退 screenrecord。
		log.Printf("[video] 转屏后重开桥编码流失败(%s),等上层重试", s.lastErr)
	}
}

// currentSink 取当前帧回调(pump 每帧调用)。
func (s *bridgeStream) currentSink() ChunkFunc {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.onChunk
}

// Rewire 在【不重启编码器】的前提下把帧换给新的消费者(publisher)。
//
// 【为什么需要它】video_start 原来先 Stop 再 Start,靠 Java 侧 running 标志做幂等;
// 实测这条路上硬编码器起流后只吐约 20 帧就再也不出帧(Java 那边 start 命中幂等分支,
// 编码器其实已经在拆),观感就是"连上一秒然后黑屏/卡住"。
// Rewire 只换回调,编码器和虚拟屏一直活着,重订阅零中断。
func (s *bridgeStream) Rewire(onChunk ChunkFunc) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return false
	}
	s.onChunk = onChunk
	return true
}
