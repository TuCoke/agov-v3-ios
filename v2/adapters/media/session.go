package webrtc

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/pion/rtcp"
	pion "github.com/pion/webrtc/v4"

	"autogov1/v2/protocol/compat"
)

// ── 发布腿:server ↔ agent ───────────────────────────────────────────────
//
// 约定【谁拥有 track 谁 offer】:agent 是画面源,由它出 offer。server 收 offer→建
// 发布 PC(recvonly)→answer。OnTrack 拿到 agent 的 H.264 track 后,循环把 RTP 写进
// 该设备的转发 track,SFU 自动扇出给所有订阅 PC。

// HandleAgentOffer 处理 agent 发来的 webrtc_offer,建发布连接并回 answer。
func (g *Gateway) HandleAgentOffer(deviceID, sdp string, current func() bool) error {
	if current == nil || !current() {
		return fmt.Errorf("设备来源连接已失效")
	}
	ds, _, err := g.getOrMakeStream(deviceID)
	if err != nil {
		return err
	}

	pc, err := g.api.NewPeerConnection(g.pcConfig())
	if err != nil {
		return fmt.Errorf("建发布 PC 失败: %w", err)
	}
	// 只收视频。
	if _, err := pc.AddTransceiverFromKind(pion.RTPCodecTypeVideo,
		pion.RTPTransceiverInit{Direction: pion.RTPTransceiverDirectionRecvonly}); err != nil {
		_ = pc.Close()
		return fmt.Errorf("加收视频 transceiver 失败: %w", err)
	}

	// 收到 agent 的 track → 循环读 RTP 写进转发 track(扇出给所有订阅端)。
	pc.OnTrack(func(remote *pion.TrackRemote, _ *pion.RTPReceiver) {
		g.bridge.Logf(deviceID, "ok", "收到 agent 视频轨(%s),开始转发", remote.Codec().MimeType)
		var n int
		lastLog, lastN := time.Now(), 0
		for {
			pkt, _, rerr := remote.ReadRTP()
			if rerr != nil {
				g.bridge.Logf(deviceID, "warn", "agent 视频轨读断(转发 %d 包): %v", n, rerr)
				return // 发布连接断了,读循环退出
			}
			dsLock(ds)
			active := !ds.retired && ds.pubPC == pc
			ds.mu.Unlock()
			if !active || !current() {
				return
			}
			if werr := ds.forward.WriteRTP(pkt); werr != nil {
				g.bridge.Logf(deviceID, "warn", "SFU 视频转发失败（已转发 %d 包）: %v", n, werr)
				return
			}
			ds.mu.Lock()
			if !ds.retired && ds.pubPC == pc {
				ds.framesSent++
			}
			ds.mu.Unlock()
			if n == 0 {
				g.bridge.Logf(deviceID, "ok", "已转发首个 RTP 包(媒体在流)")
				lastLog, lastN = time.Now(), 0
			}
			n++
			// 每 5 秒报一次实际转发速率 —— 判断"卡"的唯一硬指标:
			// 手机出帧、网络丢包、浏览器解码,最终都体现在这个数上。
			if time.Since(lastLog) >= 5*time.Second {
				g.bridge.Logf(deviceID, "info", "转发速率: 近5秒 %d 包(累计 %d)", n-lastN, n)
				lastLog, lastN = time.Now(), n
			}
		}
	})

	// 本端 ICE 候选 → 经 agent WS 发给 agent。
	pc.OnICECandidate(func(c *pion.ICECandidate) {
		if c == nil {
			return
		}
		g.bridge.ToAgent(deviceID, proto.Cmd{Type: "cmd", Cmd: "webrtc_ice", ICE: marshalICE(c)})
	})

	// 发布连接状态:打真实 ICE 状态(connected 才是媒体真通)。
	// 【成熟 SFU:发布端可来去,观众持续存在】发布端挂了【只关发布端、保留所有观众 PC】,
	// 不拆流 —— agent 崩溃/重连不该让所有观众黑屏。agent 重连后由 hub.AddDevice 依据
	// HasViewers 重新 StartPublish,新发布端接上同一条转发 track,观众无感恢复(短暂冻结→关键帧)。
	pc.OnConnectionStateChange(func(st pion.PeerConnectionState) {
		g.bridge.Logf(deviceID, "info", "WebRTC 发布连接状态: %s", st.String())
		if st == pion.PeerConnectionStateConnected {
			ds.mu.Lock()
			active := !ds.retired && ds.pubPC == pc && len(ds.subs) > 0
			baseline := ds.framesSent
			ds.mu.Unlock()
			if active && current() {
				// 观看端可能先连上，首次催帧可能早于发布链路就绪。
				g.requestKeyFrame(ds)
				time.AfterFunc(3*time.Second, func() {
					ds.mu.Lock()
					waiting := !ds.retired && ds.pubPC == pc && len(ds.subs) > 0 && ds.framesSent == baseline
					ds.mu.Unlock()
					if waiting && pc.ConnectionState() == pion.PeerConnectionStateConnected && current() {
						g.bridge.Logf(deviceID, "warn", "安卓发布已连接但 3 秒未转发视频包，再次请求关键帧")
						g.requestKeyFrame(ds)
					}
				})
			}
		}
		if st == pion.PeerConnectionStateFailed || st == pion.PeerConnectionStateClosed {
			g.onPublisherGone(deviceID, pc)
		}
	})

	if err := pc.SetRemoteDescription(pion.SessionDescription{Type: pion.SDPTypeOffer, SDP: sdp}); err != nil {
		_ = pc.Close()
		return fmt.Errorf("设置 agent offer 失败: %w", err)
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		_ = pc.Close()
		return fmt.Errorf("生成 answer 失败: %w", err)
	}
	if err := pc.SetLocalDescription(answer); err != nil {
		_ = pc.Close()
		return fmt.Errorf("设置本端 answer 失败: %w", err)
	}

	if !current() {
		_ = pc.Close()
		return fmt.Errorf("设备来源连接已失效")
	}
	dsLock(ds)
	if ds.retired {
		ds.mu.Unlock()
		_ = pc.Close()
		return fmt.Errorf("媒体流已撤销")
	}
	old := ds.pubPC
	ds.pubPC = pc
	ds.mu.Unlock()
	if old != nil {
		_ = old.Close() // agent 重连:换掉旧的发布连接
	}

	// trickle:LocalDescription 立刻可用,不等 ICE 收集完。
	g.bridge.ToAgent(deviceID, proto.Cmd{Type: "cmd", Cmd: "webrtc_answer", SDP: answer.SDP})
	// 【真正连没连看 OnConnectionStateChange 的日志】—— 这里只是信令走完,不代表媒体通。
	g.bridge.Logf(deviceID, "info", "WebRTC 发布信令完成(answer 已回),等 ICE…")
	return nil
}

// HandleAgentICE 把 agent 发来的 ICE 候选加进发布 PC。
func (g *Gateway) HandleAgentICE(deviceID string, raw json.RawMessage, current func() bool) error {
	ds := g.findStream(deviceID)
	if ds == nil {
		return nil // 流已不在,忽略迟到候选
	}
	dsLock(ds)
	if current == nil || !current() {
		ds.mu.Unlock()
		return fmt.Errorf("设备来源连接已失效")
	}
	pc := ds.pubPC
	ds.mu.Unlock()
	if pc == nil {
		return nil
	}
	init, err := unmarshalICE(raw)
	if err != nil {
		return err
	}
	return pc.AddICECandidate(init)
}

// ── 订阅腿:server ↔ 观看端 ──────────────────────────────────────────────
//
// 约定【谁拥有 track 谁 offer】:server 拥有转发 track,由 server 出 offer,观看端 answer。

// Subscribe 观看端订阅某设备。租户闸在这里把(建订阅 PC 前)。
// 注意:是否让 agent 开始发布(video_start mode=webrtc)由 hub 负责 —— hub 有码率/帧率参数。
func (g *Gateway) Subscribe(v Viewer, deviceID string) error {
	return g.subscribe(v, deviceID, 0)
}

// subscribe 是 Subscribe 的实现,attempt 记录这是第几次协商(ICE 重试用)。
func (g *Gateway) subscribe(v Viewer, deviceID string, attempt int) error {
	// 【多租户红线】建订阅 PC 前必须过租户闸,否则 B 租户能订到 A 租户设备的实时流。
	if !g.bridge.VisibleTo(v, deviceID) {
		return fmt.Errorf("无权观看该设备")
	}
	ds, created, err := g.getOrMakeStream(deviceID)
	if err != nil {
		return err
	}
	// 确保这台有【活着的发布端】:新建流,或旧流的发布端已死(pubPC==nil)。
	//
	// 【为什么不能只看 created】长时间闲置后,上一轮的流常常残留:发布端 PC 因媒体空闲超时挂了
	// → onPublisherGone 把 pubPC 置 nil、但流和观众留着(有意的"发布端瞬态、观众持久")。
	// 这时再订阅,getOrMakeStream 返回旧流 created=false —— 只认 created 就【永远不再 StartPublish】,
	// 没人往转发 track 喂 RTP,新观众连上也全黑。这正是"闲久了再点经常连不上"的服务端半。
	// (agent 那边还得配合:video_start 进来先停旧源再起,否则新发布端拿不到帧,见 capture_cmds.go。)
	//
	// 去抖(publishDebounce):video_start 刚发出、agent 还没回 offer(pubPC 仍 nil)的窗口里,
	// 后续/并发订阅不重复催,免得 agent 一次建出好几个发布端。
	dsLock(ds)
	startPub := created || (ds.pubPC == nil && time.Since(ds.lastPubReq) > publishDebounce)
	if startPub {
		ds.lastPubReq = time.Now()
	}
	ds.mu.Unlock()
	if startPub {
		// 让 agent 用 WebRTC 开始/重新发布(hub 带上码率/帧率参数)。
		g.bridge.StartPublish(deviceID)
	}

	pc, err := g.api.NewPeerConnection(g.pcConfig())
	if err != nil {
		return fmt.Errorf("建订阅 PC 失败: %w", err)
	}
	// 把该设备的转发 track 加进这个订阅 PC —— 同一条 track 加到多个 PC,pion 负责按各自
	// SSRC 重写,一条 track 服务所有观看端。
	sender, err := pc.AddTrack(ds.forward)
	if err != nil {
		_ = pc.Close()
		return fmt.Errorf("加转发 track 失败: %w", err)
	}
	// 【新观众一进来就催一个关键帧】。浏览器要等到 IDR 才能出画,而桥的 GOP 是 10 秒:
	// 不催的话,新观众最长要黑 10 秒才看到画面(控制台切一次设备黑一次,体感就是"黑屏")。
	// 浏览器自己也会发 PLI,但那要等协商 + 首个包到达之后;这里在 AddTrack 后立刻催一次,
	// requestKeyFrame 有 300ms 去抖,多观众/连点不会把 agent 刷爆。
	g.requestKeyFrame(ds)

	// 读该订阅端的 RTCP:遇到 PLI(要关键帧)→ 去抖后请求 agent 出关键帧。
	go func() {
		buf := make([]byte, 1500)
		for {
			n, _, rerr := sender.Read(buf)
			if rerr != nil {
				return
			}
			pkts, perr := rtcp.Unmarshal(buf[:n])
			if perr != nil {
				continue
			}
			for _, p := range pkts {
				if _, ok := p.(*rtcp.PictureLossIndication); ok {
					g.requestKeyFrame(ds)
				}
			}
		}
	}()

	pc.OnICECandidate(func(c *pion.ICECandidate) {
		if c == nil {
			return
		}
		g.bridge.ToViewer(v, proto.ServerMsg{Type: "webrtc_ice", DeviceID: deviceID, ICE: marshalICE(c)})
	})

	pc.OnConnectionStateChange(func(st pion.PeerConnectionState) {
		g.bridge.Logf(deviceID, "info", "WebRTC 观看连接状态: %s", st.String())
		// 【连上之后再催关键帧】。AddTrack 那一刻这条 PC 还没连上,agent 重启编码器
		// 产出的 IDR 会全部丢掉 —— 现象就是"进去有时有画面、有时黑"。
		// 连上先催一次;之后按【有没有真的收到包】每 900ms 再催,最多 4 次:
		// agent 那边要重起编码器才编得出 IDR,那段空窗里这一路仍是空的,只看"催过没有"不够。
		if st == pion.PeerConnectionStateConnected {
			g.requestKeyFrame(ds)
			g.retryKeyFrameUntilFrames(ds, pc, 4)
		}
		if st == pion.PeerConnectionStateFailed || st == pion.PeerConnectionStateClosed {
			// 【只有 map 里仍是这个 pc 才退订】—— 否则同一观看端重复订阅时,关旧 PC 的
			// 这个回调会把刚被 Subscribe 换上的新 PC 也误退掉,级联黑屏。
			dsLock(ds)
			cur := ds.subs[v]
			mine := cur != nil && cur.pc == pc
			ds.mu.Unlock()
			if mine {
				g.Unsubscribe(v, deviceID)
			}
		}
	})

	offer, err := pc.CreateOffer(nil)
	if err != nil {
		_ = pc.Close()
		return fmt.Errorf("生成 offer 失败: %w", err)
	}
	if err := pc.SetLocalDescription(offer); err != nil {
		_ = pc.Close()
		return fmt.Errorf("设置本端 offer 失败: %w", err)
	}

	// 建连可能耗时，提交订阅前再次检查当前权限。
	if !g.bridge.VisibleTo(v, deviceID) {
		_ = pc.Close()
		return fmt.Errorf("观看权限已撤销")
	}
	dsLock(ds)
	if ds.retired {
		ds.mu.Unlock()
		_ = pc.Close()
		return fmt.Errorf("媒体流已撤销")
	}
	old := ds.subs[v]
	// 记下此刻已转发多少包:看门狗用它判断这一路到底有没有媒体在流。
	ds.subs[v] = &subscriber{pc: pc, v: v, baseFrames: ds.framesSent, retried: attempt > 0}
	ds.mu.Unlock()
	if old != nil {
		_ = old.pc.Close()
	}

	g.bridge.ToViewer(v, proto.ServerMsg{Type: "webrtc_offer", DeviceID: deviceID, SDP: offer.SDP})
	// 新观看端进来先催一帧,免得等到下个自然关键帧才出画面。
	g.requestKeyFrame(ds)
	// 【ICE 失败必须能重来】实测线上"有时进去没画面"就是 ICE 偶发连不上:
	// 双方候选都在、候选也补加了,但配对就是不成功,状态永远停在 connecting。
	// ICE 本来就是"尽力而为",成熟做法是失败重协商(换一条新 PC),而不是让观众对着黑屏等。
	go g.watchViewerICE(v, deviceID, pc, attempt)
	return nil
}

// watchViewerICE 在连接尚未建立且设备流未推进时，最多重协商一次。
func (g *Gateway) watchViewerICE(v Viewer, deviceID string, pc *pion.PeerConnection, attempt int) {
	time.Sleep(6 * time.Second)
	st := pc.ConnectionState()
	if st == pion.PeerConnectionStateConnected || st == pion.PeerConnectionStateClosed || attempt >= 1 {
		return
	}
	ds := g.findStream(deviceID)
	if ds == nil {
		return
	}
	// 【判据是"有没有媒体",不是 PC 状态】。
	// 之前只看 pc.ConnectionState():ICE 常常停在 connecting 而媒体其实已经在流
	// (探针同一时刻在收包),看门狗于是把好会话拆了重建 —— 日志里每 25 秒一条
	// "重协商 1/3",用户看到的就是周期性卡顿。现在:
	//   ① 已经收到过新包 → 什么都不做
	//   ② 同一次订阅只允许重试一次 → 不会无限重建
	//
	// 【这里曾经漏了 Unlock,把整个媒体网关锁死过一次】
	// 之前写成 "ds.mu.Lock() … if !mine { return }",return 时没解锁。
	// 持锁的协程随后退出,于是这把锁永远没人释放,而且协程栈里【看不到持有者】
	// (持有者已经没了)——线上表现:第一次订阅正常,6 秒后看门狗一跑就永久卡死,
	// 之后所有 subscribe 全部堵在 ds.mu 上,只有重启服务才恢复。
	//
	// 现在用带 defer 的独立函数读取,结构上不可能再漏。
	// 一次取全:是不是当前订阅、有没有收到新包、是否已经重试过。
	dsLock(ds)
	cur := ds.subs[v]
	mine := cur != nil && cur.pc == pc
	advanced := cur != nil && ds.framesSent > cur.baseFrames
	already := cur != nil && cur.retried
	if mine && cur != nil && !advanced && !already {
		cur.retried = true
	}
	ds.mu.Unlock()
	if !mine || advanced || already {
		return
	}
	g.bridge.Logf(deviceID, "warn", "观看连接尚未建立且设备流未推进(状态 %s)，仅重协商一次", st.String())
	_ = g.subscribe(v, deviceID, attempt+1)
}

// isCurrentSub 判断该观看端当前的订阅 PC 是否仍是 pc。
// 【为什么单独抽出来】锁必须成对出现,任何"在锁内 return"的写法都可能漏解锁;
// 抽成小函数 + defer,读代码时一眼能确认解锁不会丢。
func (g *Gateway) isCurrentSub(ds *deviceStream, v Viewer, pc *pion.PeerConnection) bool {
	dsLock(ds)
	defer ds.mu.Unlock()
	cur := ds.subs[v]
	return cur != nil && cur.pc == pc
}

// HandleViewerAnswer 把观看端的 answer 设进对应订阅 PC。
func (g *Gateway) HandleViewerAnswer(v Viewer, deviceID, sdp string) error {
	if !g.bridge.VisibleTo(v, deviceID) {
		g.Unsubscribe(v, deviceID)
		return fmt.Errorf("观看权限已撤销")
	}
	sub := g.findSub(v, deviceID)
	if sub == nil {
		return nil
	}
	if err := sub.pc.SetRemoteDescription(pion.SessionDescription{Type: pion.SDPTypeAnswer, SDP: sdp}); err != nil {
		return err
	}
	// answer 生效后把之前暂存的候选一次性补上 —— 不补的话这批候选永久丢失,ICE 停在 connecting。
	sub.pmu.Lock()
	sub.remoteSet = true
	queued := sub.pending
	sub.pending = nil
	sub.pmu.Unlock()
	for _, cand := range queued {
		if err := sub.pc.AddICECandidate(cand); err != nil {
			g.bridge.Logf(deviceID, "warn", "暂存候选补加失败: %v", err)
		}
	}
	if len(queued) > 0 {
		g.bridge.Logf(deviceID, "info", "已补加 %d 个先到的观看端候选", len(queued))
	}
	return nil
}

// HandleViewerICE 把观看端的 ICE 候选加进对应订阅 PC。
func (g *Gateway) HandleViewerICE(v Viewer, deviceID string, raw json.RawMessage) error {
	if !g.bridge.VisibleTo(v, deviceID) {
		g.Unsubscribe(v, deviceID)
		return fmt.Errorf("观看权限已撤销")
	}
	sub := g.findSub(v, deviceID)
	if sub == nil {
		return nil
	}
	init, err := unmarshalICE(raw)
	if err != nil {
		return err
	}
	sub.pmu.Lock()
	if !sub.remoteSet {
		// answer 还没到:pion 此时 AddICECandidate 会直接报 remote description is not set
		// 并把候选丢掉,丢了就再也补不回来 —— 先存着,等 answer 应用后再加。
		sub.pending = append(sub.pending, init)
		sub.pmu.Unlock()
		return nil
	}
	sub.pmu.Unlock()
	return sub.pc.AddICECandidate(init)
}

// Unsubscribe 观看端退订某设备;末位观看端会拆掉整台流并通知 agent 停止发布。
func (g *Gateway) Unsubscribe(v Viewer, deviceID string) {
	ds := g.findStream(deviceID)
	if ds == nil {
		return
	}
	dsLock(ds)
	sub := ds.subs[v]
	delete(ds.subs, v)
	ds.mu.Unlock()
	if sub != nil {
		_ = sub.pc.Close()
	}
	g.dropStreamIfEmpty(ds)
}

// CloseViewer 观看端 WS 断开时调:退掉它对所有设备的订阅。
func (g *Gateway) CloseViewer(v Viewer) {
	g.mu.Lock()
	streams := make([]*deviceStream, 0, len(g.streams))
	for _, ds := range g.streams {
		streams = append(streams, ds)
	}
	g.mu.Unlock()
	for _, ds := range streams {
		g.Unsubscribe(v, ds.deviceID)
	}
}

// onPublisherGone agent 发布连接断开时调:【只关发布 PC,保留订阅端与转发 track、不删流】。
// 这是成熟 SFU 的"发布端瞬态、订阅端持久"模型 —— agent 重连后 hub 会重新 StartPublish,
// 新发布端的 OnTrack 继续往同一条 ds.forward 写,已有观众无感恢复。
//
// 【只在仍是这个 pc 时才清】agent 快速重连时,新发布端可能已经把 ds.pubPC 换成新的,
// 此时旧 pc 的这个回调不能把新发布端误清掉(否则刚接上又断)。
func (g *Gateway) onPublisherGone(deviceID string, pc *pion.PeerConnection) {
	ds := g.findStream(deviceID)
	if ds == nil {
		return
	}
	dsLock(ds)
	if ds.pubPC != pc {
		ds.mu.Unlock()
		_ = pc.Close() // 已被新发布端顶替,关掉自己就好
		return
	}
	ds.pubPC = nil
	n := len(ds.subs)
	ds.mu.Unlock()
	_ = pc.Close()
	g.bridge.Logf(deviceID, "warn", "WebRTC 发布端断开(保留 %d 个观看端,等 agent 重连恢复)", n)
}

// HasViewers 该设备当前是否有 WebRTC 观看端。hub 在 agent 重连(AddDevice)时据此决定
// 是否让新 agent 重新用 WebRTC 发布 —— 因为 WebRTC 观众不走 c.subs,WS 那套 resub 看不到它们。
func (g *Gateway) HasViewers(deviceID string) bool {
	ds := g.findStream(deviceID)
	if ds == nil {
		return false
	}
	dsLock(ds)
	defer ds.mu.Unlock()
	return len(ds.subs) > 0
}

// findStream / findSub 只读查找(短锁)。
func (g *Gateway) findStream(deviceID string) *deviceStream {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.streams[deviceID]
}

func (g *Gateway) findSub(v Viewer, deviceID string) *subscriber {
	ds := g.findStream(deviceID)
	if ds == nil {
		return nil
	}
	dsLock(ds)
	defer ds.mu.Unlock()
	return ds.subs[v]
}

// retryKeyFrameUntilFrames 在观看端连上后,直到真有 RTP 进来之前,每隔 900ms 再催一次关键帧。
//
// 【为什么需要】画面静止时编码器没有输入帧,agent 只能靠"重起一次编码器"来产出 IDR,
// 这一下要 1 秒左右。如果第一次催帧刚好落在这段空窗里(或推送丢了),观众就一直黑着 ——
// 线上"多点几次有时有画面有时没有"就是这么来的。按【是否真的收到包】重试,把偶发变成确定。
func (g *Gateway) retryKeyFrameUntilFrames(ds *deviceStream, pc *pion.PeerConnection, tries int) {
	ds.mu.Lock()
	var expected *subscriber
	for _, sub := range ds.subs {
		if sub.pc == pc {
			expected = sub
			break
		}
	}
	baseline := ds.framesSent
	ds.mu.Unlock()
	if expected == nil {
		return
	}
	for i := 0; i < tries; i++ {
		time.AfterFunc(time.Duration(900*(i+1))*time.Millisecond, func() {
			dsLock(ds)
			cur := false
			for _, sub := range ds.subs {
				if sub == expected && sub.pc == pc {
					cur = true
					break
				}
			}
			got := ds.framesSent
			ds.mu.Unlock()
			if !cur || pc.ConnectionState() != pion.PeerConnectionStateConnected {
				return
			}
			if got > baseline {
				return // 本次连接后设备流已推进；不把它宣称为观看端解码成功。
			}
			g.requestKeyFrame(ds)
		})
	}
}
