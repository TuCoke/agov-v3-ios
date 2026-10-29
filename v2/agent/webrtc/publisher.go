// Package webrtc 是 agent 端的 WebRTC 发布端(方案 A2)。
//
// agent 照旧用 MediaCodec/screenrecord 出 H.264(采集/编码链一行不改),只是把
// "onChunk → WS 二进制上传"换成"onChunk → WriteSample 推进 WebRTC track"。
// server 是 SFU,agent 只管把画面推给它;信令走已有的 agent WS。
//
// 【谁 offer】agent 是画面源,由它出 offer(见 NewPublisher)。answer/ice 由 server
// 经 WS 下发(webrtc_answer / webrtc_ice 命令),交给 HandleAnswer / HandleICE。
package webrtc

import (
	"log"
	"sync/atomic"
	"encoding/json"
	"time"

	pion "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"

	"autogov1/v2/agent/core"
	"autogov1/v2/agent/transport"
)

// Publisher 一条到 server 的发布连接 + 一条 H.264 track。
type Publisher struct {
	pc    *pion.PeerConnection
	track *pion.TrackLocalStaticSample
	conn  *transport.Conn
	fps   int
	sentOnce bool
	errOnce  bool
	frames    int64
	sentBytes int64

	// H.264 access-unit(帧)累积。
	// 【为什么必须按帧切】pion 的 WriteSample 要求每个 sample 是【一个完整帧】——它据此
	// 定 RTP 时间戳、并在最后一个包置 marker 位。而采集层给的 chunk 不保证正好一帧
	// (可能半帧/多帧),直接喂进去 → 一个时间戳里塞了多帧、marker 位错位 → 浏览器凑不出
	// 完整 access unit → 一帧都解不出来(videoWidth=0 全黑,实测)。
	// 这里按 NAL 累积:遇到 VCL(图像切片 type 1~5)即认为该帧完整,flush 一个 sample。
	// (假设单 slice/帧,手机编码器普遍如此;多 slice 帧留待后续)。
	au                 []byte
	sps, pps           []byte // 缓存最近的 SPS/PPS(含起始码),给只发 IDR 不发参数集的关键帧补上
	auHasIDR, auHasSPS bool   // 当前累积 AU 是否含 IDR / 是否已带 SPS

	// 帧时间戳:curPTS=当前 chunk 的采集时刻(微秒),lastPTS=上一帧 flush 时的 PTS。
	// 【为什么用真实 PTS 而不是固定 1/fps】变帧率(120Hz 源、限帧丢帧、静止 repeat)下,
	// 固定间隔会让 RTP 时钟和墙钟脱节 → 画面落后/顿。用编码器给的真实 PTS 打时间戳,时间轴才真。
	// 【并发】这三个字段和上面的 au/sps 一样,只在 WriteSample/flushAU 内被采集单 goroutine 访问,不跨线程。
	curPTS, lastPTS int64
}

// NewPublisher 建发布连接:H.264 track → CreateOffer → 经 WS 发 webrtc_offer 给 server。
// iceServers:server 下发的 STUN/TURN。多数情况直连即可(server 公网 IP),但手机在封 UDP 的
// 网络下,靠这里的 TURN 中继才能连上 SFU。为空则纯直连。
func NewPublisher(conn *transport.Conn, iceServers []core.ICEServer, fps int) (*Publisher, error) {
	cfg := pion.Configuration{}
	for _, s := range iceServers {
		cfg.ICEServers = append(cfg.ICEServers, pion.ICEServer{
			URLs:       s.URLs,
			Username:   s.Username,
			Credential: s.Credential,
		})
	}
	// 默认 API:自带默认编解码(含 H.264)+ 默认 interceptor(NACK 等)。
	pc, err := pion.NewPeerConnection(cfg)
	if err != nil {
		return nil, err
	}
	track, err := pion.NewTrackLocalStaticSample(
		pion.RTPCodecCapability{MimeType: pion.MimeTypeH264}, "video", "agent")
	if err != nil {
		_ = pc.Close()
		return nil, err
	}
	if _, err := pc.AddTrack(track); err != nil {
		_ = pc.Close()
		return nil, err
	}

	if fps <= 0 {
		fps = 20
	}
	p := &Publisher{pc: pc, track: track, conn: conn, fps: fps}

	// 本端 ICE 候选 → 经 WS 发给 server(trickle)。
	pc.OnICECandidate(func(c *pion.ICECandidate) {
		if c == nil {
			return
		}
		b, err := json.Marshal(c.ToJSON())
		if err != nil {
			return
		}
		_ = conn.WriteJSON(map[string]any{"type": "webrtc_ice", "ice": json.RawMessage(b)})
	})

	offer, err := pc.CreateOffer(nil)
	if err != nil {
		_ = pc.Close()
		return nil, err
	}
	if err := pc.SetLocalDescription(offer); err != nil {
		_ = pc.Close()
		return nil, err
	}
	// trickle:LocalDescription 立刻可用,不等 ICE 收集完。
	_ = conn.WriteJSON(map[string]any{"type": "webrtc_offer", "sdp": offer.SDP})
	// 每 5 秒报一次:连接状态 + 已送帧数。用于判断"送了但没发出去"和"根本没送"。
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		var last int64
		for range t.C {
			cur := atomic.LoadInt64(&p.frames)
			log.Printf("[video] 发布状态=%s 已送帧=%d(近5秒 +%d) 字节=%d",
				p.pc.ConnectionState().String(), cur, cur-last, atomic.LoadInt64(&p.sentBytes))
			last = cur
			if p.pc.ConnectionState() == pion.PeerConnectionStateClosed {
				return
			}
		}
	}()

	return p, nil
}

// HandleAnswer 收 server 的 answer。
func (p *Publisher) HandleAnswer(sdp string) error {
	return p.pc.SetRemoteDescription(pion.SessionDescription{Type: pion.SDPTypeAnswer, SDP: sdp})
}

// HandleICE 收 server 的 ICE 候选。
func (p *Publisher) HandleICE(raw json.RawMessage) error {
	var init pion.ICECandidateInit
	if err := json.Unmarshal(raw, &init); err != nil {
		return err
	}
	return p.pc.AddICECandidate(init)
}

// WriteSample 收一段 Annex-B H.264(采集层的 chunk),按 access unit(帧)切开后逐帧喂 track。
// chunk 里每个 NAL 都是完整的(采集层在 NAL 边界切),但一个 chunk 可能含 0~多帧;
// 按 NAL 累积,遇到 VCL 图像切片就 flush 一个完整帧的 sample —— 这是 pion 正确出 RTP 的前提。
func (p *Publisher) WriteSample(chunk []byte, ptsUs int64) {
	// 记下本 chunk 的 PTS;flush 由 VCL 触发,而 VCL 就在这个 chunk 里(参数集配置块 PTS 无所谓,
	// 它不触发 flush)。所以 flushAU 用 curPTS 即为该帧的真实采集时刻。
	p.curPTS = ptsUs
	for _, nal := range splitNALs(chunk) {
		t := nalType(nal)
		switch t {
		case 7: // SPS:缓存(含起始码),供后续只发 IDR 的帧补上;并标记本 AU 已带 SPS
			p.sps = append(p.sps[:0], nal...)
			p.auHasSPS = true
		case 8: // PPS:缓存
			p.pps = append(p.pps[:0], nal...)
		case 5: // IDR 关键帧
			p.auHasIDR = true
		}
		p.au = append(p.au, nal...)
		if t >= 1 && t <= 5 { // VCL:一帧的图像切片 → 该帧完整
			p.flushAU()
		}
	}
}

// flushAU 把累积的一个 access unit 作为一个 sample 发出(时长按 fps)。
func (p *Publisher) flushAU() {
	if len(p.au) == 0 {
		return
	}
	// 【兜底:IDR 没带参数集就补上缓存的 SPS+PPS】。
	// 主力机制在编码器侧:VideoEncoder 设了 KEY_PREPEND_HEADER_TO_SYNC_FRAMES,让 MediaCodec
	// 原生给每个 IDR 前置 SPS/PPS(平台级正规解)。但少数编码器不认这个 key,仍会只在流首
	// 发一次参数集,之后的 IDR 都裸奔 —— 而 WebRTC 观众随时加入,拿到不带 SPS/PPS 的 IDR 就
	// 解不了码(videoWidth=0 全黑)。这里作为兜底:编码器已带则 auHasSPS=true 不会重复补。
	var data []byte
	if p.auHasIDR && !p.auHasSPS && len(p.sps) > 0 && len(p.pps) > 0 {
		data = make([]byte, 0, len(p.sps)+len(p.pps)+len(p.au))
		data = append(data, p.sps...)
		data = append(data, p.pps...)
		data = append(data, p.au...)
	} else {
		data = make([]byte, len(p.au))
		copy(data, p.au)
	}
	// 时长 = 本帧 PTS − 上帧 PTS(真实采集间隔);pion 据此把 RTP 时间戳按真实时间推进。
	// 兜底:没有 PTS(screenrecord 传 0)、首帧、或 PTS 跳变/回绕时,退回固定 1/fps。
	dur := time.Second / time.Duration(p.fps)
	if p.curPTS > 0 && p.lastPTS > 0 && p.curPTS > p.lastPTS {
		if d := time.Duration(p.curPTS-p.lastPTS) * time.Microsecond; d >= time.Millisecond && d <= 500*time.Millisecond {
			dur = d // 只认合理区间(1ms~500ms),挡住 PTS 异常把时间戳打飞
		}
	}
	if p.curPTS > 0 {
		p.lastPTS = p.curPTS
	}
	// 只在第一次成功/失败时打一行:20fps 下每帧都打会把日志刷爆。
	werr := p.track.WriteSample(media.Sample{Data: data, Duration: dur})
	if werr == nil {
		atomic.AddInt64(&p.frames, 1)
		atomic.AddInt64(&p.sentBytes, int64(len(data)))
	}
	if !p.sentOnce && werr == nil {
		p.sentOnce = true
		log.Printf("[video] 首帧已送进 WebRTC track(%d 字节)%s", len(data), frameKind(data))
	}
	if werr != nil && !p.errOnce {
		p.errOnce = true
		log.Printf("[video] 送样失败(%d 字节): %v —— 协商还没完成时会这样,若一直报就是真问题", len(data), werr)
	}
	p.au = p.au[:0]
	p.auHasIDR, p.auHasSPS = false, false
}

// splitNALs 把 Annex-B 数据按起始码切成一个个 NAL(每个含其前导起始码,拼回去仍是合法 Annex-B)。
func splitNALs(b []byte) [][]byte {
	var starts []int
	for i := 0; i+2 < len(b); i++ {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			s := i
			if s > 0 && b[s-1] == 0 { // 4 字节起始码:把前导 0 也归进来
				s--
			}
			starts = append(starts, s)
			i += 2
		}
	}
	out := make([][]byte, 0, len(starts))
	for k, s := range starts {
		e := len(b)
		if k+1 < len(starts) {
			e = starts[k+1]
		}
		out = append(out, b[s:e])
	}
	return out
}

// nalType 取 NAL 头的类型(跳过起始码后的第一个字节 & 0x1f)。
func nalType(nal []byte) byte {
	i := 0
	for i+2 < len(nal) && !(nal[i] == 0 && nal[i+1] == 0 && nal[i+2] == 1) {
		i++
	}
	i += 3
	if i < len(nal) {
		return nal[i] & 0x1f
	}
	return 0
}

// Close 关闭发布连接。
func (p *Publisher) Close() {
	if p.pc != nil {
		_ = p.pc.Close()
	}
}

// 帧类型:诊断日志用,一眼看出送出去的是不是关键帧。
func frameKind(b []byte) string {
	for _, nal := range splitNALs(b) {
		switch nalType(nal) {
		case 5:
			return "(IDR 关键帧)"
		case 7:
			return "(SPS 打头)"
		}
	}
	return "(非关键帧)"
}

// Samples 已送进 track 的帧数(frameKind/自愈逻辑用)。
func (p *Publisher) Samples() int64 { return atomic.LoadInt64(&p.frames) }