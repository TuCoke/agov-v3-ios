import { useCallback, useEffect, useRef, useState } from 'react'
import { onServerMsg, useStore } from '../../app/store'

// WebRTC 订阅端(方案 A2:观看端 ↔ server SFU)。
// 画面走 WebRTC/UDP;信令(offer/answer/ice)走已有的 client WS(store.send / onServerMsg)。
// server 拥有转发 track,由【server 出 offer】、浏览器 answer(见 useWebRTC 里的 webrtc_offer 分支)。
//
// 【只在安全上下文可用】RTCPeerConnection 和 WebCodecs 一样要 localhost / HTTPS。
// 局域网 http 打开时 hasWebRTC=false,DeviceDetail 会自动退回 WS(useH264)。

export const hasWebRTC =
  typeof RTCPeerConnection !== 'undefined' &&
  (typeof window === 'undefined' || window.isSecureContext)

// PREFER_NATIVE_VIDEO:true=WebRTC 走浏览器原生 <video>(硬解 + 原生平滑呈现,自带抖动缓冲/
// vsync 对齐,最简单也最稳);false=走 worker(WebCodecs 硬解 + 离主线程,但没有原生平滑呈现,
// 硬解器成批输出会忽高忽低)。多数机型 WebRTC H.264 本就硬解,原生路通常更优。
const PREFER_NATIVE_VIDEO = false

// getIceServers 拉一次 /api/rtcconfig(server 从 env 下发的 STUN/TURN),缓存。
// fetch 会被 store 的拦截器自动带上 token。没配 TURN 时返回 [],纯直连(行为同现在)。
let iceServersP: Promise<RTCIceServer[]> | undefined
function getIceServers(): Promise<RTCIceServer[]> {
  if (!iceServersP) {
    iceServersP = fetch('/api/rtcconfig')
      .then((r) => (r.ok ? r.json() : { iceServers: [] }))
      .then((d) => (d.iceServers || []) as RTCIceServer[])
      .catch(() => [])
  }
  return iceServersP
}

// forceRelay:调试用,强制媒体走 TURN 中继(iceTransportPolicy:'relay')——本地直连本会赢,
// 置真才能逼流量走公网 coturn,验证中继是否真通。开:localStorage['autogov.forcerelay']='1'。
function forceRelay(): boolean {
  try {
    return localStorage.getItem('autogov.forcerelay') === '1'
  } catch {
    return false
  }
}

// useWebRTC 订阅某设备的 WebRTC 画面。deviceId 变化即重连;null=不连。
//
// 【onEncoded:硬解快车道】给了它,就把 WebRTC 收到的【编码 H.264 帧】直接交出去
// (走 Encoded Transform / insertable streams),让上层用 WebCodecs 硬解画到 canvas ——
// 绕开 Chrome 内置 WebRTC 的软解(桌面版 H.264 常年软解,864×1920@60 扛不住会丢帧顿)。
// 浏览器不支持 insertable streams 时自动回退 <video>(内置软解),codecMode 返回 false。
// WebRTCStats 是传输侧实时统计,叠在画面上看(OBS 风格)。
export type WebRTCStats = {
  conn: string // "UDP relay"(走 TURN 中继)/ "UDP direct"(直连)/ "TCP relay" …
  fps: number
  mbps: number // 接收码率
  rttMs: number // 候选对往返延迟
  jitterMs: number // 接收抖动(帧到达平稳度)
  lossPct: number // 区间丢包率
  w: number
  h: number // 画面分辨率
}

export function useWebRTC(
  deviceId: string | null,
  workerRef?: React.RefObject<Worker | null>,
  onEncoded?: (data: Uint8Array) => void,
) {
  const videoRef = useRef<HTMLVideoElement>(null)
  const pcRef = useRef<RTCPeerConnection | null>(null)
  const rvfcRef = useRef<number | null>(null)
  const encReaderRef = useRef<ReadableStreamDefaultReader | null>(null)
  const onEncRef = useRef(onEncoded)
  onEncRef.current = onEncoded
  // codecMode:true=正在走 WebCodecs 硬解(canvas);false=回退 <video>。DeviceDetail 据此选渲染元素。
  const [codecMode, setCodecMode] = useState(false)
  const [hint, setHint] = useState(hasWebRTC ? '连接视频…' : '此访问方式不支持 WebRTC(需 HTTPS / localhost)')
  // frame 当前画面尺寸(朝向判断用,和 useH264 一致):横屏时宽>高。
  const [frame, setFrame] = useState<{ w: number; h: number } | null>(null)
  // 渲染侧统计(屏上角标显示,免开 F12 —— F12 本身会拖慢渲染污染测量)。
  const [rstat, setRstat] = useState<{ fps: number; dropped: number } | null>(null)
  // WebRTC 传输侧统计(getStats):连接类型(relay/direct 一眼看出走没走 TURN)、码率、RTT、抖动、丢包、分辨率。
  const [rtcStats, setRtcStats] = useState<WebRTCStats | null>(null)

  const send = useStore((s) => s.send)

  const cleanup = useCallback(() => {
    try {
      pcRef.current?.close()
    } catch {
      /* ignore */
    }
    pcRef.current = null
    if (videoRef.current) videoRef.current.srcObject = null
  }, [])

  const reset = useCallback(() => {
    cleanup()
    setHint(hasWebRTC ? '连接视频…' : '此访问方式不支持 WebRTC(需 HTTPS / localhost)')
    setFrame(null)
  }, [cleanup])

  useEffect(() => {
    if (!deviceId || !hasWebRTC) return
    let cancelled = false
    let conn: RTCPeerConnection | null = null
    let offSignal: (() => void) | null = null
    let statTimer: ReturnType<typeof setInterval> | undefined

    // 尺寸(朝向):video 元数据/尺寸变化时读 videoWidth/Height。回退 <video> 路径用。
    const onMeta = () => {
      const v = videoRef.current
      if (v && v.videoWidth > 0) setFrame({ w: v.videoWidth, h: v.videoHeight })
    }
    const v0 = videoRef.current
    v0?.addEventListener('loadedmetadata', onMeta)
    v0?.addEventListener('resize', onMeta)

    // server 出 offer → 我们 answer。抽成函数,给"同步处理器"和"PC 建好后补发缓存 offer"两处共用。
    const answerOffer = async (pc: RTCPeerConnection, sdp: string) => {
      try {
        await pc.setRemoteDescription({ type: 'offer', sdp })
        const answer = await pc.createAnswer()
        await pc.setLocalDescription(answer)
        send({ type: 'webrtc_answer', deviceId, sdp: answer.sdp })
      } catch (e) {
        setHint('协商失败: ' + (e as Error).message)
      }
    }

    // 【信令处理器必须【同步】注册,不能等 getIceServers】——这是"手机浏览器一直连接中、很难连上"的根。
    // openDetail 一改 openId 就发了 webrtc_start,server 立刻回 offer;而 offer 走 msgBus 派发、
    // 【没有处理器就被直接丢弃】(store 里 msgBus.forEach,没有缓存/重放)。若把 onServerMsg 放进
    // getIceServers().then 里(那要一次 /api/rtcconfig 的来回),offer 常常先到→丢掉→浏览器永远
    // 等不到 offer、也永远收不到 server 再发一遍(server 只发一次)→ 卡死在"连接视频中"。
    // 手机 fetch/渲染更慢,窗口更大,所以手机上尤其频繁。
    // 修法:处理器【同步】注册;PC 还没建好时先把 offer/ICE 存下,PC 一建好立刻补上(见 .then 末尾)。
    let pendingOffer: string | null = null
    const pendingIce: RTCIceCandidateInit[] = []
    offSignal = onServerMsg((m: any) => {
      if (m.deviceId !== deviceId) return
      if (m.type === 'webrtc_offer') {
        if (conn) void answerOffer(conn, m.sdp)
        else pendingOffer = m.sdp
      } else if (m.type === 'webrtc_ice' && m.ice) {
        if (conn) conn.addIceCandidate(m.ice).catch(() => {})
        else pendingIce.push(m.ice)
      }
    })

    // 【先取 iceServers 再建 PC】STUN/TURN 从 server 下发(封 UDP 的网靠 TURN 中继)。
    // 拉配置是异步的,建 PC 必须等它 —— 否则 PC 用空 iceServers,封 UDP 的网就连不上。
    getIceServers().then((iceServers) => {
      if (cancelled) return
      // encodedInsertableStreams:从接收端取编码帧走 WebCodecs 硬解(见文件头)。非标准字段,Chrome 认。
      const cfg = { iceServers, encodedInsertableStreams: true } as RTCConfiguration
      if (forceRelay()) (cfg as unknown as { iceTransportPolicy: string }).iceTransportPolicy = 'relay'
      const pc = new RTCPeerConnection(cfg)
      conn = pc
      pcRef.current = pc

      // ── 传输侧统计轮询(getStats,每秒一次)。连接类型/码率/RTT/抖动/丢包/分辨率,叠在画面上看。 ──
      // 尤其【连接类型】能一眼看出走的是 TURN 中继(relay)还是直连(host/srflx),方便排查。
      let lastBytes = 0
      let lastTs = 0
      let lastLost = 0
      let lastRecv = 0
      const pollStats = async () => {
        const p = pcRef.current
        if (!p) return
        let reports: RTCStatsReport
        try {
          reports = await p.getStats()
        } catch {
          return
        }
        let inbound: any = null
        let pair: any = null
        const cands: Record<string, any> = {}
        reports.forEach((r: any) => {
          if (r.type === 'inbound-rtp' && r.kind === 'video') inbound = r
          else if (r.type === 'candidate-pair' && (r.selected || (r.nominated && r.state === 'succeeded'))) pair = r
          else if (r.type === 'local-candidate' || r.type === 'remote-candidate') cands[r.id] = r
        })
        // 有些浏览器不给 selected 标记,退而取任一 succeeded 的候选对。
        if (!pair) reports.forEach((r: any) => { if (!pair && r.type === 'candidate-pair' && r.state === 'succeeded') pair = r })
        let conn2 = '—'
        if (pair) {
          const lc = cands[pair.localCandidateId]
          const rc = cands[pair.remoteCandidateId]
          const proto = String(lc?.protocol || 'udp').toUpperCase()
          const relay = lc?.candidateType === 'relay' || rc?.candidateType === 'relay'
          conn2 = `${proto} ${relay ? 'relay' : 'direct'}`
        }
        const now = performance.now()
        let mbps = 0
        if (inbound && lastTs) {
          const dBytes = (inbound.bytesReceived ?? 0) - lastBytes
          const dt = (now - lastTs) / 1000
          if (dt > 0) mbps = (dBytes * 8) / dt / 1e6
        }
        lastBytes = inbound?.bytesReceived ?? 0
        let lossPct = 0
        if (inbound) {
          const lost = inbound.packetsLost ?? 0
          const recv = inbound.packetsReceived ?? 0
          const dLost = lost - lastLost
          const dRecv = recv - lastRecv
          if (dLost + dRecv > 0) lossPct = (dLost / (dLost + dRecv)) * 100
          lastLost = lost
          lastRecv = recv
        }
        lastTs = now
        setRtcStats({
          conn: conn2,
          fps: Math.round(inbound?.framesPerSecond ?? 0),
          mbps: Math.round(mbps * 10) / 10,
          rttMs: pair?.currentRoundTripTime != null ? Math.round(pair.currentRoundTripTime * 1000) : 0,
          jitterMs: inbound?.jitter != null ? Math.round(inbound.jitter * 1000) : 0,
          lossPct: Math.round(lossPct * 10) / 10,
          w: inbound?.frameWidth ?? 0,
          h: inbound?.frameHeight ?? 0,
        })
      }
      statTimer = setInterval(pollStats, 1000)

      pc.onicecandidate = (e) => {
        if (e.candidate) send({ type: 'webrtc_ice', deviceId, ice: e.candidate.toJSON() })
      }
      pc.ontrack = (e) => {
      // 【最优:RTCRtpScriptTransform —— 取帧+解码+绘制全在 worker】编码帧直接在 worker 里到达,
      // 主线程完全不碰视频 → React 再忙也不拖累,能吃满 60fps。这是彻底的硬解 + 离主线程方案。
      // 但它绕过了 <video> 元素自带的"抖动缓冲 + 按显示器刷新对齐呈现"平滑机制,硬件解码器成批
      // 输出时立即画会忽高忽低。【PREFER_NATIVE_VIDEO】置 true 则改走 <video>(硬解 + 原生平滑呈现),
      // 多数机型 WebRTC H.264 就是硬解,原生路更简单也更稳 —— 对比测试用。
      const worker = workerRef?.current
      const RtcTransform = (self as unknown as { RTCRtpScriptTransform?: new (w: Worker, o?: unknown) => unknown })
        .RTCRtpScriptTransform
      if (!PREFER_NATIVE_VIDEO && worker && typeof RtcTransform === 'function') {
        try {
          ;(e.receiver as unknown as { transform: unknown }).transform = new RtcTransform(worker, {
            op: 'decode-video',
            deviceId,
          })
          setCodecMode(true)
          setHint('')
          return
        } catch {
          /* 建 transform 失败 → 落到 createEncodedStreams / <video> */
        }
      }

      // 【次选:createEncodedStreams —— 取帧在主线程,解码+绘制在 worker】老 Chrome 没有
      // RTCRtpScriptTransform 时用。取帧受主线程负载影响(高帧率下可能吃不满),但仍是硬解。
      const rcv = e.receiver as unknown as { createEncodedStreams?: () => { readable: ReadableStream } }
      if (!PREFER_NATIVE_VIDEO && onEncRef.current && typeof rcv.createEncodedStreams === 'function') {
        try {
          const { readable } = rcv.createEncodedStreams()
          const reader = readable.getReader()
          encReaderRef.current = reader
          setCodecMode(true)
          let framed = 0
          let t0 = performance.now()
          const pump = (): void => {
            reader
              .read()
              .then(({ value, done }) => {
                if (done) return
                const f = value as unknown as { data: ArrayBuffer }
                try {
                  if (f?.data) onEncRef.current?.(new Uint8Array(f.data))
                } catch {
                  /* 单帧解码异常不影响后续 */
                }
                // 角标:硬解链路每秒喂进的帧数(≈流帧率,~60 说明满速喂上了)。
                framed++
                const now = performance.now()
                if (now - t0 >= 1000) {
                  setRstat({ fps: Math.round((framed * 1000) / (now - t0)), dropped: 0 })
                  framed = 0
                  t0 = now
                }
                pump()
              })
              .catch(() => {
                /* 流被关(切设备/断连),正常结束 */
              })
          }
          pump()
          setHint('')
          return // 走硬解 canvas,不再挂 <video>
        } catch {
          /* 建编码流失败 → 落到下面 <video> 回退 */
        }
      }

      // 【回退:<video> 内置(软)解】—— 浏览器不支持 insertable streams 时。
      setCodecMode(false)
      // 【抖动缓冲:低但非零】纯 0 在有抖动的网络上会顿挫;给 ~100ms 盖住 WiFi 抖动(远程桌面标准折中)。
      try {
        const r = e.receiver as unknown as { playoutDelayHint?: number; jitterBufferTarget?: number | null }
        if (r) {
          if ('jitterBufferTarget' in r) r.jitterBufferTarget = 100
          else if ('playoutDelayHint' in r) r.playoutDelayHint = 0.1
        }
      } catch {
        /* 不支持就算了 */
      }
      const v = videoRef.current
      if (v && e.streams[0]) {
        v.srcObject = e.streams[0]
        void v.play?.().catch(() => {
          /* 自动播放被拦截:muted+playsInline 已设,通常不会到这;忽略 */
        })
        // 渲染侧测量(角标):真实屏幕帧率 + 浏览器丢帧数。
        const vAny = v as unknown as {
          requestVideoFrameCallback?: (cb: () => void) => number
          getVideoPlaybackQuality?: () => { droppedVideoFrames: number; totalVideoFrames: number }
        }
        if (typeof vAny.requestVideoFrameCallback === 'function') {
          let framed = 0
          let t0 = performance.now()
          const tick = () => {
            framed++
            const now = performance.now()
            if (now - t0 >= 1000) {
              const q = vAny.getVideoPlaybackQuality?.()
              setRstat({ fps: Math.round((framed * 1000) / (now - t0)), dropped: q?.droppedVideoFrames ?? 0 })
              framed = 0
              t0 = now
            }
            rvfcRef.current = vAny.requestVideoFrameCallback!(tick)
          }
          rvfcRef.current = vAny.requestVideoFrameCallback(tick)
        }
      }
      setHint('')
    }
      pc.oniceconnectionstatechange = () => {
        switch (pc.iceConnectionState) {
          case 'connected':
          case 'completed':
            setHint('')
            break
          case 'disconnected':
            setHint('视频连接中断,重连中…')
            break
          case 'failed':
            // 【不回退 WS(运行时)】—— 显式报错 + 尝试 ICE 重启(见 webrtc-video-migration 记忆)。
            setHint('视频连接失败(检查网络 / 是否 HTTPS)')
            try {
              pc.restartIce?.()
            } catch {
              /* ignore */
            }
            break
        }
      }

      // 补上在 PC 建好【之前】就到达的信令(上面同步处理器先存下来的)。
      // conn 此时已 = pc,之后再来的 offer/ICE 会走同步处理器直接应用,不再进缓存。
      if (pendingOffer) {
        void answerOffer(pc, pendingOffer)
        pendingOffer = null
      }
      while (pendingIce.length) {
        const c = pendingIce.shift()
        if (c) pc.addIceCandidate(c).catch(() => {})
      }
    })

    // 订阅的起/停由 openDetail 按模式统一发(webrtc_start / webrtc_stop),
    // 这里只负责建 PC + 收发信令 —— 和 useH264 靠外部 subscribe 的路子一致,避免双发。
    return () => {
      cancelled = true
      if (statTimer) clearInterval(statTimer)
      offSignal?.()
      v0?.removeEventListener('loadedmetadata', onMeta)
      v0?.removeEventListener('resize', onMeta)
      try {
        conn?.close()
      } catch {
        /* ignore */
      }
      pcRef.current = null
      try {
        encReaderRef.current?.cancel()
      } catch {
        /* ignore */
      }
      encReaderRef.current = null
      const vc = videoRef.current as unknown as { cancelVideoFrameCallback?: (h: number) => void } | null
      if (rvfcRef.current != null && vc?.cancelVideoFrameCallback) vc.cancelVideoFrameCallback(rvfcRef.current)
      rvfcRef.current = null
      if (videoRef.current) videoRef.current.srcObject = null
      setRstat(null)
      setRtcStats(null)
      setCodecMode(false)
    }
  }, [deviceId, send])

  return { videoRef, reset, hint, frame, rstat, rtcStats, codecMode }
}
