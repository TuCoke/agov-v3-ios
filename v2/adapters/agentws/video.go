package hub

import (
	"os"
	"strings"
	"sync"

	"autogov1/v2/protocol/compat"
)

// ICEServersFromEnv 从 env 读 STUN/TURN(WebRTC 兜底中继),供 video_start 下发给 agent、
// 以及 /api/rtcconfig 下发给浏览器。凭证只配在服务端这一处,客户端不硬编。
//
// 配法(见 coturn-docker.sh 输出):
//
//	AUTOGO_V2_TURN_URL=turn:公网IP:3478   AUTOGO_V2_TURN_USER=xxx   AUTOGO_V2_TURN_PASS=xxx
//
// 不配则返回 nil —— 客户端 iceServers 为空,只走直连(方案一),行为和现在一样。
var (
	iceOnce  sync.Once
	iceCache []proto.ICEServer
)

func ICEServersFromEnv() []proto.ICEServer {
	iceOnce.Do(func() {
		base := strings.TrimSpace(os.Getenv("AUTOGO_V2_TURN_URL"))
		if base == "" {
			return
		}
		user := strings.TrimSpace(os.Getenv("AUTOGO_V2_TURN_USER"))
		pass := strings.TrimSpace(os.Getenv("AUTOGO_V2_TURN_PASS"))
		stun := strings.Replace(base, "turn:", "stun:", 1) // 同主机的 STUN(无需账号)
		iceCache = []proto.ICEServer{
			{URLs: []string{stun}},
			{URLs: []string{base + "?transport=udp"}, Username: user, Credential: pass},
			{URLs: []string{base + "?transport=tcp"}, Username: user, Credential: pass},
		}
	})
	return iceCache
}

// GOP 缓存上限。超过就停止累积并标记截断 —— 只为兜住异常情况
// (码率过高 / 关键帧间隔过长),正常一组在 2 Mbps、1s 关键帧间隔下约 250KB。
// 不设上限的话,一台迟迟不出关键帧的设备能把服务端内存吃干净。
const maxGOPBytes = 4 << 20 // 4 MB

// defaultBitrate 投屏默认码率(bps)。
//
// 【为什么服务端也要有一份默认值,而不是发 0 让 agent 自己定】
// 界面上写着"1.5 Mbps(默认)",这句话必须是真的 —— 而设备上的 agent 版本参差不齐
// (热更新是逐台推的),某台还是旧版就会按它自己的 2.5 Mbps 跑,界面和现实不符。
// 由服务端把默认值钉死,新旧 agent 表现一致。当前默认 2 Mbps，显式配置优先。
//
// 【为什么是 1.5 Mbps】原来 1 Mbps 太糊(实测对比:同机 1 Mbps 摊到长边 1920 上,
// 一滚就花)。手机 UI 大部分时间静止(静止时编码器不出帧),码率只在滚动/转场那几秒
// 起作用;而观看端是公网、还可能多人同看,码率是成倍放大的成本。1.5M 是"清晰一点"
// 和"多人同看不炸带宽"之间的折中,要更清晰的人自己往上调(界面有档位)。
const defaultBitrate = 2000000

// defaultFPS 投屏默认帧率。【这里才是真正生效的帧率】—— video_start 带着它下发,
// 覆盖 agent 自己的默认值。所以调帧率改这一个常量,别去改 agent 的 capture.VideoFPS(白改)。
//
// 【2026-08 定档 30(省流档)】20fps 滚动肉眼可见顿;60fps 又要 ~5M 码率才不糊。
// 30fps 是平衡点:操控足够跟手,720×1600@30fps 配 2Mbps ≈ 89kbit/帧,清晰不糊。
// (硬解目标环境 30/60 都扛得住;卡不卡的主因是码率×帧率的匹配,不是帧率本身。)
//
// 【建流时定死,运行中改不了】MediaCodec 的 KEY_FRAME_RATE 在 configure 时生效。
const defaultFPS = 30

// 画面宽度【不再由人选】,一律 0 = 让 agent 按这块屏的长边自己算。
//
// 原因:一个固定宽度不可能同时适配竖屏(1080x1920)、超长屏(1080x2400)和横屏
// (1920x1080)—— 同一个"720 宽"在这三种屏上分别是合理、偏大、糊得没法看。
// 界面上给用户三个数字选,只是把一个他判断不了的问题推给他。
// agent 侧按长边限 1280(对标 scrcpy 的 --max-size),转屏时自动重算。
//
// 协议字段(proto.Cmd.VWidth)和 SetVideoCfg 的宽度分支都【保留】:
// agent 的 -vwidth 仍可手动压尺寸,排查问题时用得上;只是控制台不再往里传值。

// wakeForViewing 在开始投屏前把屏幕点亮。
//
// 【为什么必须点亮】Android 的屏幕采集(MediaProjection / 虚拟屏合成)在物理屏幕
// 熄灭时拿不到画面：SurfaceFlinger 停止合成，采集端只能拿到黑帧甚至完全不出帧。
// 控制台的表现是"画面一直是黑的、统计 0 fps、顶部一直显示连接中" ——
// 而 WebRTC 信令其实早就 connected 了，看起来像连接问题，实际是设备熄屏。
// 真机复现：内核热更新后设备自动息屏，客户打开设备只看到黑屏 + 0 fps。
//
// 唤醒是幂等的(醒来再点一次只是亮一下)，失败也不影响投屏本身，所以只发不管回执。
func (h *Hub) wakeForViewing(conn *SafeConn) {
	if conn == nil {
		return
	}
	_ = conn.WriteJSON(proto.Cmd{Type: "cmd", Cmd: "wake"})
}

// Subscribe 客户端订阅某设备视频流。首个观看者触发 Agent 开始编码;
// 中途加入者补发缓存的整组 GOP —— 秒开且不花屏。
func (h *Hub) Subscribe(c *Client, deviceID string) {
	// 租户隔离:只能看自己名下设备的画面。
	//
	// 这一关必须在这里把,不能只靠"设备列表里看不到别人的" —— 设备 id 是可猜的
	// (xiaomi14 这种),前端拿不到不等于攻击者发不出这条订阅命令。
	if !c.visibleTo(deviceID) {
		return
	}
	h.mu.Lock()
	d := h.devices[deviceID]
	if d == nil || (d.AuthTenant != "" && d.AuthTenant != c.tenantID) {
		h.mu.Unlock()
		return
	}
	wasEmpty := len(d.subscribers) == 0
	d.subscribers[c] = true
	c.subs[deviceID] = true
	conn := d.conn
	// 【在锁内取快照】。VidBitrate/VidWidth 会被 SetVideoCfg 并发改,
	// 出了锁再读就是数据竞争(go test -race 会抓,线上表现是偶发发出错的码率)。
	startCmd := h.videoStartCmd(deviceID)
	h.mu.Unlock()

	if wasEmpty {
		h.Logf(deviceID, "info", "开始投屏")
		h.wakeForViewing(conn)
		if err := conn.WriteJSONTimeout(startCmd, deviceWriteTimeout); err != nil {
			conn.Close()
		}
		return
	}

	// 已经有人在看:催一个关键帧,让新观众立刻有画面。
	//
	// 【和下面的 GOP 补发是互补的,不是重复】GOP 缓存能让他"立刻出画面",
	// 但那一组可能是被截断的(gopCut);而静止画面下编码器压根不出新帧,
	// 缓存也可能是空的。主动催一帧把这两种情况都兜住。
	// 桥编码器支持;screenrecord 会回"不支持",fire-and-forget 无害。
	_ = conn.WriteJSONTimeout(proto.Cmd{Type: "cmd", Cmd: "video_key"}, deviceWriteTimeout)

	// 已经有人在看:把当前这一组 GOP 整个补给新观众。
	// 只发孤立的 SPS+IDR 是不够的 —— 那样他解完 IDR 接到的是当前时刻的 P 帧,
	// 中间整段缺失,会一直花屏到下一个关键帧。
	//
	// 关键:补发必须走和实时帧同一条队列。此刻该客户端已在 subscribers 里,
	// RelayVideo 随时会往它的队列推新帧;如果这里直接写连接,两边并发写同一条
	// WebSocket —— 写锁只保证不交错,不保证顺序,结果可能是
	// 「GOP第1块 → 实时帧 → GOP第2块」,解码直接乱掉。走队列由 videoPump 串行发出。
	d.vidMu.Lock()
	sps := d.vidSPS
	gop := make([][]byte, len(d.gop))
	copy(gop, d.gop)
	cut := d.gopCut
	d.vidMu.Unlock()

	c.resetVideo() // 清掉上一次订阅可能残留的积压/等关键帧状态

	if len(gop) == 0 {
		// 还没等到关键帧,先把 SPS 给他,等 agent 的下一个 IDR
		if sps != nil {
			c.pushVideo(packBinary(proto.BinVideo, deviceID, sps), false)
		}
		return
	}

	// GOP 第一块通常自带 SPS/PPS;万一没带就用单独缓存的补上,否则解码器起不来
	if hasSPS, _ := scanNAL(gop[0]); !hasSPS && sps != nil {
		c.pushVideo(packBinary(proto.BinVideo, deviceID, sps), false)
	}
	send := gop
	if cut {
		// 这一组被截断了,后面接不上。只给关键帧那块,让他先出画面,
		// 下一个 IDR 到了自然就正常了 —— 别把不连续的片段当完整组发过去。
		send = gop[:1]
	}
	for _, f := range send {
		_, isKey := scanNAL(f)
		c.pushVideo(packBinary(proto.BinVideo, deviceID, f), isKey)
	}
}

// videoStartCmd 组装 video_start 命令,带上这台设备当前的投屏参数。
//
// 【所有下发 video_start 的地方都必须走这个函数】—— 现在有两处(首个观众、重连补发),
// 各自手写就迟早漏一处,而漏掉的那处表现是"配置莫名其妙回默认",极难联想。
//
// 【参数取自 h.videoCfg 而不是 Device】—— Device 随连接重建,重连就丢(见 Hub.videoCfg)。
// 调用方必须持 h.mu。
func (h *Hub) videoStartCmd(deviceID string) proto.Cmd {
	c := h.videoCfg[deviceID]
	br := c.bitrate
	if br <= 0 {
		br = defaultBitrate // 没人调过 → 用服务端钉死的默认值(不留给 agent 自己定,见常量注释)
	}
	return proto.Cmd{
		Type: "cmd", Cmd: "video_start",
		Bitrate:    br,
		VWidth:     c.width, // 恒为 0(自动);控制台不再提供这一项,见文件头注释
		VFps:       defaultFPS,
		ICEServers: ICEServersFromEnv(), // WebRTC 发布端的 STUN/TURN(封 UDP 网络靠它中继);未配则 nil
	}
}

// SetVideoCfg 改这台设备的投屏参数。
//
// 【码率改动不重开流】:桥编码器支持 MediaCodec.setParameters,下发 video_cfg 即可,
// 画面不断。这正是换掉 screenrecord 的首要动机 —— 它的 --bit-rate 是启动参数,
// 改一次就要重开流、断 1~2 秒。
//
// 【分辨率改动必须重开流】:虚拟屏的尺寸在建流时定死,只能 stop→start,画面会断一下。
// 所以两者分开处理,而不是一律重开。
func (h *Hub) SetVideoCfg(deviceID string, bitrate, width int) bool {
	// 【什么都没带就别发命令】。只改宽度但宽度没变、bitrate 又是 0 时,
	// 老写法会发一条 video_cfg bitrate=0 出去,agent 只能回"缺 bitrate" —— 纯噪声。
	if bitrate <= 0 && width <= 0 {
		return false
	}
	h.mu.Lock()
	d := h.devices[deviceID]
	if d == nil {
		h.mu.Unlock()
		return false
	}
	cur := h.videoCfg[deviceID]
	sizeChanged := width > 0 && width != cur.width
	if bitrate > 0 {
		cur.bitrate = bitrate
	}
	if width > 0 {
		cur.width = width
	}
	h.videoCfg[deviceID] = cur
	watching := len(d.subscribers) > 0
	conn := d.conn
	startCmd := h.videoStartCmd(deviceID)
	h.mu.Unlock()

	if !watching {
		// 没人在看,不用动流 —— 配置已经存下,下次 video_start 自然带上。
		return true
	}
	if sizeChanged {
		// 分辨率改动只能重开流:虚拟屏的尺寸在建流时就定死了。
		h.Logf(deviceID, "info", "投屏分辨率改为宽 %d,重开流(画面会断一下)", width)
		_ = conn.WriteJSONTimeout(proto.Cmd{Type: "cmd", Cmd: "video_stop"}, deviceWriteTimeout)
		return conn.WriteJSONTimeout(startCmd, deviceWriteTimeout) == nil
	}
	if bitrate <= 0 {
		return true // 只带了宽度而且没变,不用发任何东西
	}
	h.Logf(deviceID, "info", "投屏码率改为 %d bps(不断流)", bitrate)
	return conn.WriteJSONTimeout(proto.Cmd{Type: "cmd", Cmd: "video_cfg", Bitrate: bitrate}, deviceWriteTimeout) == nil
}

// VideoCfg 读回这台设备当前的投屏参数,给控制台回显(0 = agent 默认值)。
func (h *Hub) VideoCfg(deviceID string) (bitrate, width int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.videoCfg[deviceID]
	return c.bitrate, c.width
}

// Unsubscribe 退订;观看者归零则通知 Agent 停止编码并清空 GOP 缓存。
func (h *Hub) Unsubscribe(c *Client, deviceID string) {
	h.mu.Lock()
	d := h.devices[deviceID]
	if d == nil {
		delete(c.subs, deviceID)
		h.mu.Unlock()
		return
	}
	delete(d.subscribers, c)
	delete(c.subs, deviceID)
	nowEmpty := len(d.subscribers) == 0
	conn := d.conn
	h.mu.Unlock()

	if nowEmpty {
		h.Logf(deviceID, "info", "停止投屏")
		if err := conn.WriteJSONTimeout(proto.Cmd{Type: "cmd", Cmd: "video_stop"}, deviceWriteTimeout); err != nil {
			conn.Close()
		}
		d.vidMu.Lock()
		d.vidSPS, d.gop, d.gopSize, d.gopCut, d.gopFrames = nil, nil, 0, false, 0
		d.vidMu.Unlock()
	}
}

// RelayVideo 把某设备的 H.264 负载转发给正在看它的客户端,并维护 GOP 缓存。
//
// 这里绝不能做阻塞的网络写:本函数是在 agent 的 WebSocket 读循环里调的,
// 一旦卡住,这台设备的日志/命令回执/心跳全部堵在后面,严重时会被判离线。
// 所以只往每个客户端的有界队列里塞,慢的自己丢帧。
func (h *Hub) RelayVideo(deviceID string, payload []byte) {
	h.mu.RLock()
	d := h.devices[deviceID]
	var targets []*Client
	if d != nil {
		targets = make([]*Client, 0, len(d.subscribers))
		for c := range d.subscribers {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()

	hasSPS, hasIDR := scanNAL(payload)

	if d != nil {
		cp := make([]byte, len(payload))
		copy(cp, payload)

		d.vidMu.Lock()
		if hasSPS {
			d.vidSPS = cp
		}
		if hasIDR {
			// 新一组开始:旧的整组作废(这也是"丢就丢整组"的边界)
			d.gop = d.gop[:0]
			d.gopSize, d.gopCut, d.gopFrames = 0, false, 0
		}
		// 只有在已经见过 IDR(组已开头)之后才累积,否则缓存的是无法独立解码的片段
		if hasIDR || len(d.gop) > 0 {
			if d.gopSize+len(cp) <= maxGOPBytes {
				d.gop = append(d.gop, cp)
				d.gopSize += len(cp)
				d.gopFrames++
			} else {
				d.gopCut = true
			}
		}
		d.vidMu.Unlock()
	}

	frame := packBinary(proto.BinVideo, deviceID, payload)
	for _, c := range targets {
		if !c.visibleTo(deviceID) {
			continue
		}
		c.pushVideo(frame, hasIDR)
	}
}

// scanNAL 在 Annex-B 负载里探测是否含 SPS(7)/ IDR(5)。
func scanNAL(b []byte) (hasSPS, hasIDR bool) {
	for i := 0; i+3 < len(b); i++ {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			t := b[i+3] & 0x1f
			if t == 7 {
				hasSPS = true
			} else if t == 5 {
				hasIDR = true
			}
			i += 3
		}
	}
	return
}
