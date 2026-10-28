// 无头 WebRTC 订阅端:程序化订阅某设备、收视频轨、落盘 + 统计 —— 替代浏览器做端到端验证,
// 稳定不重载不误关,用来定位"浏览器黑屏"到底是链路问题还是浏览器侧问题。
//
// 用法(在 server 目录):go run ./cmd/headless -secs 15
package main

import (
	_ "autogov1/v2/adapters/models"
	_ "autogov1/v2/business/workflows"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media/h264writer"
)

var nalCount [32]int64  // 订阅端实收各 NAL 类型计数(5=IDR 关键帧,1=P,7=SPS,8=PPS)
var frameGaps []float64 // 相邻两帧(marker 包)到达的间隔(ms),用来量流到观看端的原始抖动

// RTP 时间戳 vs 墙钟:验证时间戳是否"真"。firstTS/firstWall 在收到首包时记,末包时算比值。
var (
	firstTS, lastTS      uint32
	haveTS               bool
	firstWall, lastWallT time.Time
)

func main() {
	server := flag.String("server", "ws://127.0.0.1:9091/client?token=b1094ecb01424756801e5f045c6d3d5c", "client WS")
	device := flag.String("device", "63dfa249", "设备 id")
	secs := flag.Int("secs", 15, "观看秒数")
	relay := flag.Bool("relay", false, "强制走 TURN 中继(iceTransportPolicy=relay),验证公网 coturn 是否真通")
	flag.Parse()

	ws, _, err := websocket.DefaultDialer.Dial(*server, nil)
	if err != nil {
		fmt.Println("连 client WS 失败:", err)
		os.Exit(1)
	}
	defer ws.Close()
	fmt.Println("已连 client WS")

	m := &webrtc.MediaEngine{}
	if err := m.RegisterDefaultCodecs(); err != nil {
		fmt.Println("codec:", err)
		return
	}
	api := webrtc.NewAPI(webrtc.WithMediaEngine(m))

	// 从 server 拉 STUN/TURN(和浏览器一样,验证下发链路)。token 从 -server 的 query 取。
	cfg := webrtc.Configuration{}
	tok := ""
	if u, e := url.Parse(*server); e == nil {
		tok = u.Query().Get("token")
	}
	if resp, e := http.Get("http://127.0.0.1:9091/api/rtcconfig?token=" + tok); e == nil {
		var rc struct {
			ICEServers []struct {
				URLs       []string `json:"urls"`
				Username   string   `json:"username"`
				Credential string   `json:"credential"`
			} `json:"iceServers"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&rc)
		_ = resp.Body.Close()
		for _, s := range rc.ICEServers {
			cfg.ICEServers = append(cfg.ICEServers, webrtc.ICEServer{URLs: s.URLs, Username: s.Username, Credential: s.Credential})
		}
		fmt.Printf("拉到 %d 个 ICE server(STUN/TURN)\n", len(rc.ICEServers))
	} else {
		fmt.Println("拉 rtcconfig 失败:", e)
	}
	if *relay {
		cfg.ICETransportPolicy = webrtc.ICETransportPolicyRelay
		fmt.Println("★ 强制中继(relay-only):媒体必须走 TURN → 验证公网 coturn 是否真通")
	}
	pc, err := api.NewPeerConnection(cfg)
	if err != nil {
		fmt.Println("建 PC 失败:", err)
		return
	}
	defer pc.Close()

	var pkts int64
	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		fmt.Println("PC 状态:", s.String())
	})
	pc.OnTrack(func(tr *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		fmt.Println("★ OnTrack 收到轨:", tr.Codec().MimeType, "PT=", tr.PayloadType())
		// 【关键】像真浏览器一样周期发 PLI 请求关键帧 —— 否则 agent 只发 P 帧,
		// h264writer 拿不到 IDR 就不落盘(0 字节),浏览器也永远黑。
		go func() {
			ssrc := uint32(tr.SSRC())
			// 开头催一次(拿首个关键帧),之后 5 秒兜底一次 —— 别每秒催,那会人为制造每秒一个
			// 大 IDR 的带宽尖峰、放大抖动,不像真浏览器(真浏览器只在加入/丢包时催)。
			_ = pc.WriteRTCP([]rtcp.Packet{&rtcp.PictureLossIndication{MediaSSRC: ssrc}})
			t := time.NewTicker(5 * time.Second)
			defer t.Stop()
			for range t.C {
				if err := pc.WriteRTCP([]rtcp.Packet{&rtcp.PictureLossIndication{MediaSSRC: ssrc}}); err != nil {
					return
				}
			}
		}()
		f, _ := os.Create("headless_recv.h264")
		var w *h264writer.H264Writer
		if f != nil {
			w = h264writer.NewWith(f)
		}
		var lastFrameT time.Time // 上一帧(marker 包)到达时刻,量帧间隔抖动
		for {
			pkt, _, rerr := tr.ReadRTP()
			if rerr != nil {
				if w != nil {
					_ = w.Close()
				}
				return
			}
			atomic.AddInt64(&pkts, 1)
			// RTP 时间戳推进速率:应≈墙钟(90kHz 按真实时间走)。假时间戳(固定1/fps但真帧率更低)会 <1。
			if !haveTS {
				firstTS = pkt.Timestamp
				firstWall = time.Now()
				haveTS = true
			}
			lastTS = pkt.Timestamp
			lastWallT = time.Now()
			// marker 位 = 一帧的最后一个包 → 用它量"帧到达间隔"。无缓冲直收,
			// 这个间隔的方差就是流到观看端时的原始抖动(浏览器的 jitter buffer 要盖住的就是它)。
			if pkt.Marker {
				now := time.Now()
				if !lastFrameT.IsZero() {
					frameGaps = append(frameGaps, float64(now.Sub(lastFrameT).Microseconds())/1000.0)
				}
				lastFrameT = now
			}
			if w != nil {
				_ = w.WriteRTP(pkt)
			}
			// 直接从 RTP payload 数 NAL 类型(不靠 h264writer)——精确看订阅端收到啥。
			p := pkt.Payload
			if len(p) < 1 {
				continue
			}
			switch nt := p[0] & 0x1f; {
			case nt >= 1 && nt <= 23: // 单 NAL
				atomic.AddInt64(&nalCount[nt], 1)
			case nt == 24: // STAP-A(聚合):首个 NAL 类型在偏移 3
				if len(p) >= 4 {
					atomic.AddInt64(&nalCount[p[3]&0x1f], 1)
				}
			case nt == 28: // FU-A(分片):真实类型在第 2 字节,只在起始分片计一次
				if len(p) >= 2 && p[1]&0x80 != 0 {
					atomic.AddInt64(&nalCount[p[1]&0x1f], 1)
				}
			}
		}
	})
	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		b, _ := json.Marshal(c.ToJSON())
		_ = ws.WriteJSON(map[string]any{"type": "webrtc_ice", "deviceId": *device, "ice": json.RawMessage(b)})
	})

	// 读 WS:处理 server 出的 offer / ice
	go func() {
		for {
			_, data, err := ws.ReadMessage()
			if err != nil {
				return
			}
			var raw map[string]json.RawMessage
			if json.Unmarshal(data, &raw) != nil {
				continue
			}
			var typ string
			_ = json.Unmarshal(raw["type"], &typ)
			switch typ {
			case "webrtc_offer":
				var sdp string
				_ = json.Unmarshal(raw["sdp"], &sdp)
				if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: sdp}); err != nil {
					fmt.Println("setRemote 失败:", err)
					continue
				}
				ans, err := pc.CreateAnswer(nil)
				if err != nil {
					fmt.Println("createAnswer 失败:", err)
					continue
				}
				_ = pc.SetLocalDescription(ans)
				_ = ws.WriteJSON(map[string]any{"type": "webrtc_answer", "deviceId": *device, "sdp": ans.SDP})
				fmt.Println("收到 offer,已回 answer")
			case "webrtc_ice":
				var init webrtc.ICECandidateInit
				if json.Unmarshal(raw["ice"], &init) == nil {
					_ = pc.AddICECandidate(init)
				}
			}
		}
	}()

	_ = ws.WriteJSON(map[string]any{"type": "webrtc_start", "deviceId": *device})
	fmt.Printf("已发 webrtc_start,观看 %d 秒...\n", *secs)

	time.Sleep(time.Duration(*secs) * time.Second)
	n := atomic.LoadInt64(&pkts)
	fmt.Printf("=== 结果:收到 RTP 包 %d ===\n", n)
	fmt.Printf("订阅端实收 NAL: IDR关键帧(5)=%d  P帧(1)=%d  SPS(7)=%d  PPS(8)=%d  SEI(6)=%d\n",
		nalCount[5], nalCount[1], nalCount[7], nalCount[8], nalCount[6])
	reportJitter()
	switch {
	case n == 0:
		fmt.Println("❌ 一个包都没收到 → 媒体没到订阅端(ICE/转发问题)")
	case nalCount[5] > 0:
		fmt.Println("✅ 订阅端收到 IDR 关键帧 → 转发正常,链路完全通。黑屏是浏览器解码/连接侧。")
	case nalCount[1] > 0 && nalCount[5] == 0:
		fmt.Println("❌ 收到 P 帧但【一个 IDR 都没收到】→ 服务端转发丢了关键帧,或订阅端加入太晚/时序问题。这就是黑屏根因。")
	default:
		fmt.Println("⚠️ 收到包但没识别出 VCL —— 看 payload 结构。")
	}
}

// reportJitter 统计帧到达间隔:均值(→有效FPS)、最大、p95、抖动(标准差),以及
// 卡顿次数(间隔 >100ms 算一次小顿、>200ms 算一次明显卡)。这是"卡不卡"的客观量化:
// 间隔越均匀越顺;方差大 = 帧忽快忽慢 = 观看端若无缓冲就会顿。
func reportJitter() {
	if len(frameGaps) < 3 {
		fmt.Println("帧间隔样本太少,不统计抖动(可能画面全程静止)")
		return
	}
	sorted := make([]float64, len(frameGaps))
	copy(sorted, frameGaps)
	sort.Float64s(sorted)
	var sum, sumSq float64
	for _, g := range frameGaps {
		sum += g
		sumSq += g * g
	}
	n := float64(len(frameGaps))
	mean := sum / n
	std := math.Sqrt(sumSq/n - mean*mean)
	p95 := sorted[int(0.95*float64(len(sorted)-1))]
	max := sorted[len(sorted)-1]
	hitch, freeze := 0, 0
	for _, g := range frameGaps {
		if g > 200 {
			freeze++
		} else if g > 100 {
			hitch++
		}
	}
	fmt.Printf("帧到达间隔: 均值 %.1fms(≈%.1f fps) 抖动σ %.1fms  p95 %.1fms  最大 %.1fms\n",
		mean, 1000.0/mean, std, p95, max)
	fmt.Printf("卡顿计数: 小顿(>100ms) %d 次  明显卡(>200ms) %d 次 / 共 %d 帧\n", hitch, freeze, len(frameGaps))
	// RTP 时钟 vs 墙钟:比值≈1.0 = 时间戳真;明显 <1 = 时间戳假(画面会持续落后)。
	if haveTS {
		if wall := lastWallT.Sub(firstWall).Seconds(); wall > 0.5 {
			rtpSec := float64(lastTS-firstTS) / 90000.0
			ratio := rtpSec / wall
			verdict := "✅ 时间戳真(RTP 时钟跟墙钟对齐)"
			if ratio < 0.9 || ratio > 1.1 {
				verdict = "❌ 时间戳假/漂移(画面会持续落后或时快时慢)"
			}
			fmt.Printf("RTP时钟/墙钟 = %.3f  (%s)\n", ratio, verdict)
		}
	}
	switch {
	case std < 15 && freeze == 0:
		fmt.Println("✅ 流本身很顺(抖动小、无卡)—— 若浏览器仍卡,是渲染/缓冲设置侧。")
	case freeze > 0:
		fmt.Printf("⚠️ 流层面有 %d 次明显卡(>200ms 间隔)—— 编码器/网络在丢帧或憋帧。\n", freeze)
	default:
		fmt.Printf("⚠️ 流有抖动(σ=%.1fms)—— 观看端需要 ~%.0fms 缓冲才能盖住抖动、播放才顺。\n", std, math.Min(200, p95))
	}
}
