//go:build ignore

// rtcprobe —— 用程序充当"观看端",把服务端转发的 RTP 抓下来做诊断。
//
// 目的:不依赖浏览器,直接回答"黑屏/卡顿"到底是
//   - 没收到包(媒体没下来)
//   - 收到了但缺 SPS/PPS/IDR(解不出画面)
//   - 包间隔过大(卡顿)
//   - payload type 与 SDP 不一致(浏览器会丢包)
//
// 用法: go run rtcprobe.go <ws地址> <token> <设备id> [秒数]
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/rtp/codecs"
	"github.com/pion/webrtc/v4"
)

type clientMsg struct {
	Type     string          `json:"type"`
	DeviceID string          `json:"deviceId,omitempty"`
	SDP      string          `json:"sdp,omitempty"`
	ICE      json.RawMessage `json:"ice,omitempty"`
}

type serverMsg struct {
	Type     string          `json:"type"`
	DeviceID string          `json:"deviceId,omitempty"`
	SDP      string          `json:"sdp,omitempty"`
	ICE      json.RawMessage `json:"ice,omitempty"`
}

func main() {
	ws := os.Args[1]
	token := os.Args[2]
	device := os.Args[3]
	secs := 15
	if len(os.Args) > 4 {
		secs, _ = strconv.Atoi(os.Args[4])
	}

	dialer := websocket.Dialer{HandshakeTimeout: 8 * time.Second}
	c, resp, err := dialer.Dial(ws+"?token="+token, nil)
	if err != nil {
		fmt.Println("连接失败:", err)
		if resp != nil {
			fmt.Println("  HTTP:", resp.Status)
		}
		return
	}
	defer c.Close()
	fmt.Println("已连接:", ws)

	var writeMu sync.Mutex
	send := func(m clientMsg) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		return c.WriteJSON(m)
	}

	answerSent := make(chan struct{}, 1)
	iceIn := make(chan webrtc.ICECandidateInit, 16)

	// ---- 统计 ----
	var mu sync.Mutex
	var pkts, bytes int
	ptSeen := map[uint8]int{}
	ssrcSeen := map[uint32]int{}
	nalSeen := map[uint8]int{}
	var lastArrival time.Time
	var maxGap, sumGap time.Duration
	gapCount := 0
	depack := &codecs.H264Packet{}
	firstIDR := time.Time{}

	// 端到端延迟:用 RTP 时间戳(来自手机采集时刻)对比实际到达时刻。
	// 采集时刻 T 的帧到 T+D 才收到 → D = 编码 + 网络 + 中继(不含浏览器解码渲染)。
	var tsBase uint32
	var tArriveBase time.Time
	var latMin, latMax, latSum time.Duration
	var latN int
	go func() {
		for {
			_, data, rerr := c.ReadMessage()
			if rerr != nil {
				return
			}
			var m serverMsg
			if json.Unmarshal(data, &m) != nil {
				continue
			}
			switch m.Type {
			case "webrtc_offer":
				fmt.Println("收到 offer,建 PC 并回 answer")
				for _, line := range splitSDP(m.SDP) {
					fmt.Println("    offer:", line)
				}
				pc, perr := newPC(iceIn)
				if perr != nil {
					fmt.Println("  建 PC 失败:", perr)
					return
				}
				pc.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
					fmt.Println("收到视频轨:", track.Codec().MimeType, "PT=", track.PayloadType(), "SSRC=", track.SSRC())
					for {
						p, _, rerr2 := track.ReadRTP()
						if rerr2 != nil {
							return
						}
						now := time.Now()
						mu.Lock()
						pkts++
						bytes += len(p.Payload)
						ptSeen[uint8(p.PayloadType)]++
						ssrcSeen[p.SSRC]++
						if !lastArrival.IsZero() {
							gap := now.Sub(lastArrival)
							if gap > maxGap {
								maxGap = gap
							}
							sumGap += gap
							gapCount++
						}
						lastArrival = now
						// 端到端延迟:RTP 时间戳(90kHz)算出应当到达的时刻,与实际到达相减。
						if tArriveBase.IsZero() {
							tsBase, tArriveBase = p.Timestamp, now
						} else {
							elapsed := time.Duration(int64(p.Timestamp-tsBase)/90) * time.Millisecond
							d := now.Sub(tArriveBase) - elapsed
							if latN == 0 || d < latMin {
								latMin = d
							}
							if d > latMax {
								latMax = d
							}
							latSum += d
							latN++
						}
						mu.Unlock()
						// H264 解包:统计 NAL 类型(7=SPS 8=PPS 5=IDR 1=非IDR)
						// pion v4 的 Unmarshal 返回【一个】NAL 单元(内部已做 FU-A 重组),
						// 分片的中间包返回空,最后一包才给出完整 NAL。
						if len(p.Payload) > 0 {
							// 【必须先剥起始码】pion 对"单 NALU"包原样返回发送端写进负载的字节,
							// 而我们的发送端写的是 Annex-B(带 00 00 00 01)。不剥就会把 0x00 当 NAL 头,
							// 统计出来全是 type 0、看起来"没有 IDR",其实流是好的(实测踩过)。
							var nal []byte
							if got, derr := depack.Unmarshal(p.Payload); derr == nil && len(got) > 0 {
								nal = got
								for len(nal) >= 3 && nal[0] == 0 && nal[1] == 0 {
									if nal[2] == 1 {
										nal = nal[3:]
										continue
									}
									if len(nal) >= 4 && nal[2] == 0 && nal[3] == 1 {
										nal = nal[4:]
										continue
									}
									break
								}
							}
							if len(nal) > 0 {
								kind := nal[0] & 0x1F
								mu.Lock()
								nalSeen[kind]++
								if kind == 5 && firstIDR.IsZero() {
									firstIDR = now
								}
								mu.Unlock()
							}
						}
					}
				})
				pc.OnICECandidate(func(cand *webrtc.ICECandidate) {
					if cand == nil {
						return
					}
					raw, _ := json.Marshal(cand.ToJSON())
					_ = send(clientMsg{Type: "webrtc_ice", DeviceID: device, ICE: raw})
				})
				if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: m.SDP}); err != nil {
					fmt.Println("  SetRemoteDescription 失败:", err)
					return
				}
				ans, aerr := pc.CreateAnswer(nil)
				if aerr != nil {
					fmt.Println("  CreateAnswer 失败:", aerr)
					return
				}
				gather := webrtc.GatheringCompletePromise(pc)
				if err := pc.SetLocalDescription(ans); err != nil {
					fmt.Println("  SetLocalDescription 失败:", err)
					return
				}
				<-gather
				_ = send(clientMsg{Type: "webrtc_answer", DeviceID: device, SDP: pc.LocalDescription().SDP})
				fmt.Println("已回 answer")
				for _, line := range splitSDP(pc.LocalDescription().SDP) {
					fmt.Println("    answer:", line)
				}
				answerSent <- struct{}{}
			case "webrtc_ice":
				var cand webrtc.ICECandidateInit
				if json.Unmarshal(m.ICE, &cand) == nil {
					fmt.Println("  服务端候选:", cand.Candidate)
					select {
					case iceIn <- cand:
					default:
					}
				}
			}
		}
	}()

	if err := send(clientMsg{Type: "webrtc_start", DeviceID: device}); err != nil {
		fmt.Println("发 webrtc_start 失败:", err)
		return
	}
	fmt.Println("已请求订阅:", device)

	select {
	case <-answerSent:
	case <-time.After(10 * time.Second):
		fmt.Println("[!] 10 秒内没收到 offer")
		return
	}

	deadline := time.Now().Add(time.Duration(secs) * time.Second)
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for time.Now().Before(deadline) {
		<-tick.C
		mu.Lock()
		fmt.Printf("  t+%2.0fs 包=%d 字节=%d 平均间隔=%.1fms 最大间隔=%dms\n",
			time.Since(deadline.Add(-time.Duration(secs)*time.Second)).Seconds(),
			pkts, bytes, float64(sumGap.Milliseconds())/float64(max(gapCount, 1)), maxGap.Milliseconds())
		mu.Unlock()
	}

	mu.Lock()
	fmt.Println("---- 汇总 ----")
	fmt.Printf("  包数=%d 字节=%d\n", pkts, bytes)
	fmt.Printf("  payload type: %v\n", ptSeen)
	fmt.Printf("  SSRC: %v\n", ssrcSeen)
	fmt.Printf("  NAL 类型(7=SPS 8=PPS 5=IDR 1=P): %v\n", nalSeen)
	if latN > 0 {
		fmt.Printf("  端到端延迟(采集→到达): 最小 %dms 平均 %dms 最大 %dms (样本 %d)\n",
			latMin.Milliseconds(), (latSum / time.Duration(latN)).Milliseconds(), latMax.Milliseconds(), latN)
	} else {
		fmt.Println("  端到端延迟: 样本不足")
	}
	if !firstIDR.IsZero() {
		fmt.Println("  首个 IDR 时间:", firstIDR.Format("15:04:05.000"))
	} else {
		fmt.Println("  [!] 没有收到任何 IDR —— 浏览器会一直黑屏")
	}
	mu.Unlock()
	_ = send(clientMsg{Type: "webrtc_stop", DeviceID: device})
}

func splitSDP(sdp string) []string {
	out := []string{}
	for _, l := range strings.Split(sdp, "\r\n") {
		if strings.HasPrefix(l, "m=video") || strings.HasPrefix(l, "a=sendonly") ||
			strings.HasPrefix(l, "a=recvonly") || strings.HasPrefix(l, "a=inactive") ||
			strings.HasPrefix(l, "a=rtpmap:") || strings.HasPrefix(l, "a=fmtp:") ||
			strings.HasPrefix(l, "a=setup:") {
			out = append(out, l)
		}
	}
	return out
}

func newPC(iceIn chan webrtc.ICECandidateInit) (*webrtc.PeerConnection, error) {
	cfg := webrtc.Configuration{
		// PROBE_NOTURN=1:不带 TURN,只测"直连(host/srflx)"这条腿通不通。
		ICETransportPolicy: icePolicy(),
		// 环境变量 PROBE_RELAY=1 时强制只走 TURN 中继:
		// 用来单独判定"中继端口段通不通"——直连被云安全组挡掉时,只有中继能用。
		ICEServers: []webrtc.ICEServer{
			// 和浏览器拿到的 /api/rtcconfig 保持一致(stun + turn/udp + turn/tcp)。
			// 只配 turn/udp 会把"UDP 中继端口段没全开"这种环境问题误当成产品问题:
			// 那种环境下 UDP 中继偶尔才通,浏览器因为有 turn/tcp 兜底反而正常。
			{URLs: []string{"stun:49.235.187.13:3478"}},
			{URLs: []string{"turn:49.235.187.13:3478?transport=udp"}, Username: "autogov", Credential: "eQ5ZE7Kj4UGpThC1b0SC"},
			{URLs: []string{"turn:49.235.187.13:3478?transport=tcp"}, Username: "autogov", Credential: "eQ5ZE7Kj4UGpThC1b0SC"},
		},
	}
	if os.Getenv("PROBE_NOTURN") == "1" {
		cfg.ICEServers = nil
	}
	pc, err := webrtc.NewPeerConnection(cfg)
	if err != nil {
		return nil, err
	}
	// 把服务端下发的候选塞进来
	go func() {
		for cand := range iceIn {
			_ = pc.AddICECandidate(cand)
		}
	}()
	pc.OnConnectionStateChange(func(st webrtc.PeerConnectionState) {
		fmt.Println("  PC 状态:", st)
		if st != webrtc.PeerConnectionStateConnected {
			return
		}
		// 打印选中的候选对:能看出走的是直连还是 TURN 中继,以及对端地址
		report := pc.GetStats()
		for _, stats := range report {
			switch v := stats.(type) {
			case webrtc.ICECandidatePairStats:
				if v.State == "succeeded" {
					fmt.Printf("  选中候选对: local=%s remote=%s state=%s\n", v.LocalCandidateID, v.RemoteCandidateID, v.State)
				}
			case webrtc.ICECandidateStats:
				fmt.Printf("    候选 %s type=%s proto=%s addr=%s:%d\n", v.ID, v.CandidateType, v.Protocol, v.IP, v.Port)
			}
		}
	})
	return pc, nil
}

func icePolicy() webrtc.ICETransportPolicy {
	if os.Getenv("PROBE_RELAY") == "1" {
		return webrtc.ICETransportPolicyRelay
	}
	return webrtc.ICETransportPolicyAll
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
