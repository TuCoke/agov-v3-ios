// Package webrtc 是 server 端的 WebRTC SFU 网关(方案 A2)。
//
// 拓扑:agent 作为【发布端】把 H.264 通过 WebRTC 推给 server,server 作为【SFU】
// 转发给 N 个浏览器【观看端】。信令走已有的两条 WS(agent WS / client WS),
// 媒体走 WebRTC/UDP。server 是公网 IP 的中心点,agent 和观看端都只是连它的客户端,
// 因此【不需要 TURN】。
//
// 【为什么用 Bridge 接口而不 import hub】本包只依赖 pion + proto。所有与 hub 的
// 交互(发信令给 agent/观看端、租户校验)都经 Bridge 回调 —— 避免 webrtc↔hub 循环依赖,
// 也让本包可单测。hub 实现 Bridge。
package webrtc

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/pion/interceptor"
	pion "github.com/pion/webrtc/v4"

	"autogov1/v2/protocol/compat"
)

// Viewer 是观看端的不透明句柄(实际是 hub.*Client)。SFU 只拿它做 map key + 回传,
// 不解析内部。要求可比较(*Client 是指针,天然可比较)。
type Viewer interface {
	ViewerID() string // 稳定唯一标识,仅日志/诊断用
}

// Bridge 是 SFU 回调 hub 的窄接口。hub 实现它。
type Bridge interface {
	// ToAgent 把一条命令/信令下发给某设备的 agent(走 agent WS)。
	ToAgent(deviceID string, cmd proto.Cmd)
	// ToViewer 把一条信令发给某观看端(走 client WS)。
	ToViewer(v Viewer, msg proto.ServerMsg)
	// VisibleTo 租户闸:该观看端能否看这台设备。SFU 在建订阅 PC 前必须过这关。
	VisibleTo(v Viewer, deviceID string) bool
	// StartPublish 通知某设备的 agent 用 WebRTC 开始发布(hub 据自己的码率/帧率参数下发
	// video_start mode=webrtc)。由 SFU 在【首个观看端】订阅、创建流时回调。
	StartPublish(deviceID string)
	// Logf 记一条事件日志(deviceID 可空)。
	Logf(deviceID, level, format string, args ...any)
}

// Config 是网关配置(从 env 读)。
type Config struct {
	// PublicIP 服务器公网 IP。非空则用 SetNAT1To1IPs 广播为 host 候选 —— 免 STUN/TURN。
	PublicIP string
	// UDPPort 所有 PeerConnection 共用的单个 UDP 端口(单端口 mux)。
	// 【为什么单端口】每 PC 各占端口会在多租户规模下耗尽端口;单端口 mux 让 VPS 防火墙
	// 只需放行这一个 UDP 端口。0 = 不启用 mux(每 PC 临时端口,仅本地调试用)。
	UDPPort int
	// ICEServers 可选 STUN/TURN(带凭证)。
	// 【为什么 SFU 自己也要 TURN】frp/NAT 后端(server 跑在内网 PC)只能广播内网 host 候选,
	// 远端 agent/观看端够不到 → 发布腿永远连不上。给 SFU 配 TURN,让它在 coturn 上也分配一个
	// relay 候选,两条腿都经中继就能接上(代价=走中继有延迟,但不再 failed)。
	ICEServers []proto.ICEServer
}

// Gateway 是 SFU 网关。每台设备一个 deviceStream(发布端 + 转发 track + 订阅集合)。
type Gateway struct {
	api    *pion.API
	cfg    Config
	bridge Bridge

	mu      sync.Mutex
	streams map[string]*deviceStream // deviceID -> 流
}

// deviceStream 是一台设备的媒体流:agent 发布 PC + 一条转发 track + 若干观看端。
type deviceStream struct {
	deviceID string
	retired  bool // 由 mu 保护；撤销后禁止迟到的发布和订阅重新挂入

	mu      sync.Mutex
	pubPC   *pion.PeerConnection      // 与 agent 的发布连接(收 agent 的 track)
	forward *pion.TrackLocalStaticRTP // 收到的 RTP 写进它,再 AddTrack 给每个订阅 PC
	subs    map[Viewer]*subscriber    // 观看端 -> 订阅

	lastKeyReq time.Time // 关键帧请求去抖(多观众加入不刷屏 agent)
	framesSent int64     // 已从 agent 收到的视频包数;新观众据此判断"到底有没有画面"
	lastPubReq time.Time // 发布端(video_start)请求去抖:见 Subscribe / publishDebounce
}

// publishDebounce:补发 video_start 的去抖窗口。video_start 已发、agent 还没回 offer
// (pubPC 仍 nil)的这段时间里,并发/连点订阅不重复催,免得 agent 一次建出好几个发布端。
// 取 3s:够 agent 建 offer + 服务端 HandleAgentOffer 把 pubPC 置上;真超时了也只是多催一次、自愈。
const publishDebounce = 3 * time.Second

// subscriber 是一个观看端对本设备的订阅。
type subscriber struct {
	pc *pion.PeerConnection
	v  Viewer
	// pending 暂存 remote description 还没设好时先到的 ICE 候选。
	// 浏览器会在 answer 之前就发候选,pion 那时会报 remote description is not set 并丢弃,
	// 丢掉的候选回不来,ICE 就只能一直 connecting(线上表现就是进详情一直黑)。
	pmu       sync.Mutex
	pending   []pion.ICECandidateInit
	remoteSet bool
	// baseFrames / retried 给 ICE 看门狗用:只有【真的没有媒体在流】才重协商;
	// 同一次订阅最多重试一次。之前只看 PC 状态,ICE 停在 connecting 但媒体已在流,
	// 看门狗会把好会话拆了重建 —— 那个周期性抖动就是这么来的。
	baseFrames int64
	retried    bool
}

// NewGateway 按配置建 API:H.264 编解码 + 默认 interceptor(NACK/TWCC) +
// 单端口 mux + 公网 IP 广播。
func NewGateway(cfg Config, bridge Bridge) (*Gateway, error) {
	m := &pion.MediaEngine{}
	// 只注册视频(H.264)——我们不投音频。RegisterDefaultCodecs 也行,但精简到 H.264
	// 能避免和 agent 编码器 profile 协商时引入无关候选。
	if err := m.RegisterDefaultCodecs(); err != nil {
		return nil, fmt.Errorf("注册编解码失败: %w", err)
	}

	// 默认 interceptor:NACK 重传 + RTCP 报告 + TWCC 反馈(拥塞估计的基础)。
	// 这一步把"丢包重传/拥塞反馈"这套从手搓交给 WebRTC 栈。
	ir := &interceptor.Registry{}
	if err := pion.RegisterDefaultInterceptors(m, ir); err != nil {
		return nil, fmt.Errorf("注册 interceptor 失败: %w", err)
	}

	s := pion.SettingEngine{}
	// 单端口 mux:所有 PC 共用一个 UDP 端口。多租户规模下必须这么做(否则端口耗尽)。
	if cfg.UDPPort > 0 {
		udp, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero, Port: cfg.UDPPort})
		if err != nil {
			return nil, fmt.Errorf("监听 UDP :%d 失败: %w", cfg.UDPPort, err)
		}
		s.SetICEUDPMux(pion.NewICEUDPMux(nil, udp))
	}
	// 公网 IP 广播为 host 候选:观看端/agent 直接连它,免 STUN/TURN。
	if cfg.PublicIP != "" {
		s.SetNAT1To1IPs([]string{cfg.PublicIP}, pion.ICECandidateTypeHost)
	}

	api := pion.NewAPI(
		pion.WithMediaEngine(m),
		pion.WithInterceptorRegistry(ir),
		pion.WithSettingEngine(s),
	)
	return &Gateway{
		api:     api,
		cfg:     cfg,
		bridge:  bridge,
		streams: make(map[string]*deviceStream),
	}, nil
}

// pcConfig 组装 PeerConnection 配置(带凭证的 STUN/TURN)。
func (g *Gateway) pcConfig() pion.Configuration {
	var c pion.Configuration
	for _, s := range g.cfg.ICEServers {
		c.ICEServers = append(c.ICEServers, pion.ICEServer{
			URLs:       s.URLs,
			Username:   s.Username,
			Credential: s.Credential,
		})
	}
	return c
}

// getOrMakeStream 取/建某设备的流,并保证转发 track 存在。
// created=true 表示这次是新建(= 首个观看端),调用方据此触发 agent 开始发布。
func (g *Gateway) getOrMakeStream(deviceID string) (*deviceStream, bool, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if ds := g.streams[deviceID]; ds != nil {
		return ds, false, nil
	}
	// 转发 track:H.264;发布端收到的 RTP 写进它,每个订阅 PC AddTrack 它,pion 负责
	// 按各自 PC 的 SSRC 重写。一条 track 服务所有观看端 = 标准 SFU 扇出。
	forward, err := pion.NewTrackLocalStaticRTP(
		pion.RTPCodecCapability{MimeType: pion.MimeTypeH264}, "video", "dev-"+deviceID)
	if err != nil {
		return nil, false, fmt.Errorf("建转发 track 失败: %w", err)
	}
	ds := &deviceStream{
		deviceID: deviceID,
		forward:  forward,
		subs:     make(map[Viewer]*subscriber),
	}
	g.streams[deviceID] = ds
	return ds, true, nil
}

// streamIdleGrace:最后一个观看端退订后,流先留着,过了这个宽限期还无人订阅才真拆。
//
// 【为什么要留】实测:控制台切设备 / 刷页面时,前端会先发 webrtc_stop 再发 webrtc_start,
// 两次相差不到 1 秒。以前立刻拆流 → agent 收到 video_stop → 手机上的硬编码器要重开,
// 老机型重开一次 1~2 秒,画面先黑一下再恢复;连着切就一直是卡的。
// 留 15 秒后,快速重订直接复用同一条转发 track,手机端的编码器完全不用动。
const streamIdleGrace = 15 * time.Second

// dropStreamIfEmpty 无观看端时【延迟】拆流:宽限期内有人重新订阅就原地复用。
func (g *Gateway) dropStreamIfEmpty(ds *deviceStream) {
	if !g.stillCurrentAndIdle(ds) {
		return
	}
	time.AfterFunc(streamIdleGrace, func() { g.teardownIfStillIdle(ds) })
}

// stillCurrentAndIdle 判断这条流现在是否仍是 map 里那条、且没有观众。
//
// 【锁纪律:分两次加锁,绝不嵌套】先拿 ds.mu 看观众数,放掉,再拿 g.mu 确认身份。
// 嵌套(g.mu→ds.mu)会和"先 ds.mu 再需要 g.mu"的路径互等 —— 那正是把整个媒体网关卡死的原因
// (线上症状:点开设备永远没画面,只有重启服务才恢复;协程栈抓到 g.mu 被 PruneUnauthorized 持着等 ds.mu)。
// 这里中间的空窗无害:它只是"要不要动手"的门槛,真拆的时候 teardownIfStillIdle 还会再确认一次。
func (g *Gateway) stillCurrentAndIdle(ds *deviceStream) bool {
	dsLock(ds)
	empty := len(ds.subs) == 0 && !ds.retired
	ds.mu.Unlock()
	if !empty {
		return false
	}
	g.mu.Lock()
	cur := g.streams[ds.deviceID] == ds
	g.mu.Unlock()
	return cur
}

// teardownIfStillIdle 宽限期到了再看一眼:这期间没人回来才真拆。
func (g *Gateway) teardownIfStillIdle(ds *deviceStream) {
	g.mu.Lock()
	if g.streams[ds.deviceID] != ds {
		g.mu.Unlock()
		return
	}
	delete(g.streams, ds.deviceID)
	g.mu.Unlock()

	dsLock(ds)
	if len(ds.subs) > 0 || ds.retired {
		// 【宽限期内有人回来了】把流放回 map,让它继续用 —— 不放回去的话,
		// 新观众手里是一条已经不在 map 里的流,画面永远出不来。
		ds.mu.Unlock()
		g.mu.Lock()
		if _, exists := g.streams[ds.deviceID]; !exists {
			g.streams[ds.deviceID] = ds
		}
		g.mu.Unlock()
		return
	}
	ds.retired = true
	pub := ds.pubPC
	ds.pubPC = nil
	ds.mu.Unlock()
	if pub != nil {
		_ = pub.Close()
	}
	g.bridge.ToAgent(ds.deviceID, proto.Cmd{Type: "cmd", Cmd: "video_stop"})
}

// requestKeyFrame 去抖后请求 agent 出一个关键帧(复用现有 video_key)。
// 多观看端加入/丢包会各自发 PLI,不去抖会把 agent 刷爆、上行码率尖峰。
func (g *Gateway) requestKeyFrame(ds *deviceStream) {
	dsLock(ds)
	if time.Since(ds.lastKeyReq) < 300*time.Millisecond {
		ds.mu.Unlock()
		return
	}
	ds.lastKeyReq = time.Now()
	ds.mu.Unlock()
	g.bridge.ToAgent(ds.deviceID, proto.Cmd{Type: "cmd", Cmd: "video_key"})
}

// RequestKeyFrame 观看端【主动】催一个关键帧(WebRTC 硬解路径按关键帧边界丢帧后,靠它 ~1 个 RTT
// 恢复,不用等下一个自然关键帧——桥的 GOP 有 10s)。过租户闸 + 复用 requestKeyFrame 的 300ms 去抖
// (挡住多观众/连点把 agent 刷爆)。流不在(还没开始发布)就无声忽略。
func (g *Gateway) RequestKeyFrame(v Viewer, deviceID string) {
	if !g.bridge.VisibleTo(v, deviceID) {
		return // 租户红线:不能给看不到的设备催帧
	}
	if ds := g.findStream(deviceID); ds != nil {
		g.requestKeyFrame(ds)
	}
}

// marshalICE 把 pion 候选序列化成给对端 WS 传的 JSON(webrtc.ICECandidateInit)。
func marshalICE(c *pion.ICECandidate) json.RawMessage {
	if c == nil {
		return nil
	}
	b, err := json.Marshal(c.ToJSON())
	if err != nil {
		return nil
	}
	return b
}

// unmarshalICE 把对端 WS 传来的候选 JSON 还原成 pion 可加的结构。
func unmarshalICE(raw json.RawMessage) (pion.ICECandidateInit, error) {
	var init pion.ICECandidateInit
	err := json.Unmarshal(raw, &init)
	return init, err
}
