// videoWorker.ts —— WebCodecs H.264 解码 + 绘制,跑在 Web Worker 里(OffscreenCanvas)。
//
// 【为什么搬进 worker】解码回调 + drawImage 原来在主线程,React 一重渲染就和视频抢主线程 →
// 掉帧顿。搬进 worker 后视频解码+绘制完全离开主线程,主线程再忙也不影响画面。
//
// 【帧率节拍器(pacer)】硬件解码器是【成批】输出帧的(解码流水线),立即画会忽高忽低 ——
// 这是 <video> 元素靠内部抖动缓冲替我们平滑的那件事。我们自己解码就得自己补:按帧的真实
// 时间戳(WebRTC RTP)排布呈现,加一个小 playout 缓冲,把成批输出摊平成匀速。
//
// 【谁走节拍器】WebRTC(RTCRtpScriptTransform,有真实 RTP 时间戳)→ 走节拍器;
// WS(postMessage feed,无时间戳、且走 TCP 本就匀速)→ 立即画。

/// <reference lib="webworker" />

let canvas: OffscreenCanvas | null = null
let ctx: OffscreenCanvasRenderingContext2D | null = null
let dec: VideoDecoder | null = null
let sps: Uint8Array | null = null
let pps: Uint8Array | null = null
let ready = false
let initing = false
let needKey = true
let pendingKey: Uint8Array | null = null
let pendingKeyTs = 0
let tsc = 0 // WS 无时间戳时的假计数器(仅喂解码器用,单调即可)
let errored = false

// 帧率计数(每秒回报):decoded=解码器输出帧率,drawn=真正画到屏幕帧率。
// 两者对比定位瓶颈:decoded 就低→解码卡(软解/太重);decoded 高但 drawn 低→绘制/节拍卡。
let decoded = 0
let drawn = 0
let drawMs = 0 // 每秒累计花在 drawImage 上的毫秒(接近 1000=绘制吃满 worker 循环)
let statT0 = 0
let lastOutputAt = 0
let maxOutputGapMs = 0

// ===== 帧率节拍器(playout / mini 抖动缓冲)=====
let pacing = false // 有真实时间戳(WebRTC)才开
const pq: VideoFrame[] = [] // 待呈现的已解码帧(时间戳有序)
let baseWall = 0 // playout 起点墙钟(ms);0=未起
let baseTs = 0 // playout 起点对应帧时间戳(µs)
let pTimer: ReturnType<typeof setTimeout> | null = null
const PLAYOUT_DELAY_MS = 60 // 缓冲深度:够摊平解码器成批输出,又不明显加延迟

const hex = (n: number) => n.toString(16).padStart(2, '0')
const rtpToUs = (rtp: number) => Math.round((rtp * 1000000) / 90000) // RTP 90kHz → µs

function post(msg: unknown, transfer?: Transferable[]) {
  ;(self as unknown as Worker).postMessage(msg, transfer || [])
}

// 独立定时回报，断帧时也必须显示零帧率，不能一直保留最后一次正常读数。
setInterval(() => {
  if (!ready || !canvas) return
  const now = performance.now()
  if (!statT0) { statT0 = now; return }
  const elapsed = now - statT0
  post({
    type: 'stat', fps: Math.round(drawn * 1000 / elapsed), dec: Math.round(decoded * 1000 / elapsed),
    drawMs: Math.round(drawMs), decodeQueue: dec?.decodeQueueSize ?? 0, renderQueue: pq.length,
    sinceOutputMs: lastOutputAt ? Math.round(now - lastOutputAt) : null,
    maxOutputGapMs: Math.round(Math.max(maxOutputGapMs, lastOutputAt ? now - lastOutputAt : 0)), needKey,
  })
  drawn = 0
  decoded = 0
  drawMs = 0
  maxOutputGapMs = 0
  statT0 = now
}, 1000)

function parseNALs(data: Uint8Array): Uint8Array[] {
  const out: Uint8Array[] = []
  let i = 0
  while (i + 3 < data.length) {
    let sc = 0
    if (data[i] === 0 && data[i + 1] === 0 && data[i + 2] === 1) sc = 3
    else if (data[i] === 0 && data[i + 1] === 0 && data[i + 2] === 0 && data[i + 3] === 1) sc = 4
    if (!sc) { i++; continue }
    const s = i + sc
    let j = s
    while (j + 3 < data.length) {
      if (data[j] === 0 && data[j + 1] === 0 && (data[j + 2] === 1 || (data[j + 2] === 0 && data[j + 3] === 1))) break
      j++
    }
    const e = j + 3 >= data.length ? data.length : j
    out.push(data.subarray(s, e))
    i = e
  }
  return out
}

function annexb(nals: Uint8Array[]): Uint8Array {
  const sc = [0, 0, 0, 1]
  let n = 0
  for (const x of nals) n += 4 + x.length
  const o = new Uint8Array(n)
  let p = 0
  for (const x of nals) { o.set(sc, p); p += 4; o.set(x, p); p += x.length }
  return o
}

// 统一成 Annex-B。WS 二进制本就是;WebRTC 帧基本也是,个别给 AVCC(长度前缀)则转。防黑屏。
function normalizeToAnnexB(d: Uint8Array): Uint8Array {
  if (d.length >= 4 && d[0] === 0 && d[1] === 0 && (d[2] === 1 || (d[2] === 0 && d[3] === 1))) return d
  const parts: Uint8Array[] = []
  let i = 0
  while (i + 4 <= d.length) {
    const len = (d[i] << 24) | (d[i + 1] << 16) | (d[i + 2] << 8) | d[i + 3]
    i += 4
    if (len <= 0 || i + len > d.length) return d
    parts.push(d.subarray(i, i + len))
    i += len
  }
  return parts.length ? annexb(parts) : d
}

// draw 把一帧画到画布 + 记渲染帧率(不 close,调用方负责)。
function draw(f: VideoFrame) {
  if (canvas && ctx) {
    if (canvas.width !== f.displayWidth || canvas.height !== f.displayHeight) {
      canvas.width = f.displayWidth
      canvas.height = f.displayHeight
      post({ type: 'frame', w: f.displayWidth, h: f.displayHeight })
    }
    const t0 = performance.now()
    ctx.drawImage(f, 0, 0)
    drawMs += performance.now() - t0
    drawn++
  }
}

// ---- 节拍器 ----
function frameTargetMs(f: VideoFrame): number {
  return baseWall + (f.timestamp - baseTs) / 1000 // µs 差 → ms
}
function enqueueFrame(f: VideoFrame) {
  pq.push(f)
  if (baseWall === 0) {
    baseWall = performance.now() + PLAYOUT_DELAY_MS // 首帧延迟 PLAYOUT_DELAY 再开播
    baseTs = f.timestamp
  }
  // 这里只处理已解码帧，不破坏 H.264 的参考帧依赖。
  // 旧逻辑把时钟重置到最旧帧却没丢积压，后台恢复时会继续播放旧画面。
  const now = performance.now()
  if (pq.length > 3 || frameTargetMs(pq[0]) < now - 120 || frameTargetMs(f) > now + 250) {
    while (pq.length > 1) pq.shift()!.close()
    baseWall = now
    baseTs = f.timestamp
    if (pTimer != null) { clearTimeout(pTimer); pTimer = null }
  }
  scheduleTick()
}
function scheduleTick() {
  if (pTimer != null || pq.length === 0) return
  const dt = Math.max(0, frameTargetMs(pq[0]) - performance.now())
  pTimer = setTimeout(playoutTick, dt)
}
function playoutTick() {
  pTimer = null
  const now = performance.now()
  let toDraw: VideoFrame | null = null
  // 到点的帧都取出,但只画最后一个(丢中间的追上),避免一个刷新周期画多帧。
  while (pq.length && frameTargetMs(pq[0]) <= now + 2) {
    const f = pq.shift()!
    if (toDraw) toDraw.close()
    toDraw = f
  }
  if (toDraw) { draw(toDraw); toDraw.close() }
  scheduleTick()
}
function clearPlayout() {
  if (pTimer != null) { clearTimeout(pTimer); pTimer = null }
  for (const f of pq) f.close()
  pq.length = 0
  baseWall = 0
  baseTs = 0
}

function resetDecoder() {
  try { if (dec && dec.state !== 'closed') dec.close() } catch { /* ignore */ }
  clearPlayout()
  dec = null
  sps = null
  pps = null
  ready = false
  initing = false
  needKey = true
  pendingKey = null
  pendingKeyTs = 0
  tsc = 0
  errored = false
  decoded = 0
  drawn = 0
  drawMs = 0
  statT0 = 0
  lastOutputAt = 0
  maxOutputGapMs = 0
  pacing = false
}

async function initDecoder() {
  if (initing || ready || !sps) return
  initing = true
  const codec = `avc1.${hex(sps[1])}${hex(sps[2])}${hex(sps[3])}`
  const base: VideoDecoderConfig = { codec, optimizeForLatency: true }
  const candidates: VideoDecoderConfig[] = [
    { ...base, hardwareAcceleration: 'prefer-hardware' },
    { ...base },
    { ...base, hardwareAcceleration: 'prefer-software' },
  ]
  let chosen: VideoDecoderConfig | null = null
  for (const cfg of candidates) {
    try {
      const r = await VideoDecoder.isConfigSupported(cfg)
      if (r && r.supported) { chosen = r.config || cfg; break }
    } catch { /* 试下一个 */ }
  }
  if (!chosen) {
    initing = false
    errored = true
    post({ type: 'hint', msg: '此设备视频编码不受支持(' + codec + '):硬/软解都不行,建议降编码或换机型' })
    return
  }
  try {
    const d = new VideoDecoder({
      output: (f) => {
        const now = performance.now()
        if (lastOutputAt) maxOutputGapMs = Math.max(maxOutputGapMs, now - lastOutputAt)
        lastOutputAt = now
        if (!statT0) statT0 = now
        decoded++
        if (pacing) enqueueFrame(f) // WebRTC:进节拍器,按时间戳匀速呈现
        else { draw(f); f.close() } // WS:立即画
        post({ type: 'hint', msg: '' })
      },
      error: (e) => { errored = true; post({ type: 'hint', msg: '解码错误: ' + e.message }) },
    })
    d.configure(chosen)
    dec = d
    ready = true
    needKey = true
    if (pendingKey) {
      try {
        d.decode(new EncodedVideoChunk({ type: 'key', timestamp: pendingKeyTs, data: pendingKey }))
        needKey = false
      } catch { /* ignore */ }
      pendingKey = null
    }
  } catch (e) {
    errored = true
    post({ type: 'hint', msg: '初始化解码器失败(' + codec + '): ' + (e as Error).message })
  } finally {
    initing = false
  }
}

// feed 收一段编码数据 + 可选时间戳(µs)。给了 tsUs = WebRTC 真实时刻;没给 = WS,用假计数器。
function feed(raw: Uint8Array, tsUs?: number) {
  if (errored) return
  const chunkTs = tsUs != null ? tsUs : tsc++ * 33333
  const data = normalizeToAnnexB(raw)
  for (const nal of parseNALs(data)) {
    const t = nal[0] & 0x1f
    if (t === 7) sps = nal
    else if (t === 8) pps = nal
    else if (t === 5 || t === 1) {
      if (!ready) {
        if (t === 5 && sps && pps) {
          pendingKey = annexb([sps, pps, nal])
          pendingKeyTs = chunkTs
          void initDecoder()
        }
        continue
      }
      const key = t === 5
      if (needKey && !key) continue
      // 【绝不丢单个 P 帧】——这是"滑动撕裂"的根。H.264 的 P 帧互相引用,丢掉一个,后面每一个
      // P 帧都会引用到解码器没有的参考帧 → 解出撕裂/花屏,而且一路烂到下一个关键帧才好
      // (insertable streams 旁路了浏览器解码器,丢帧不会自动触发 PLI 自愈)。
      // 解码器真扛不住(队列积压)时,按【关键帧边界】丢:置 needKey 冻在最后一张好帧上
      // (冻结远好过撕裂),等下一个关键帧干净重启。服务端 WS 那条(hub.go)本来就是这么丢的,
      // 这里跟它对齐。阈值给到 8,给滑动那几秒的码率尖峰留足缓冲,别一抖就丢。
      if (!key && dec && dec.decodeQueueSize > 8) {
        needKey = true
        post({ type: 'needkey' }) // 主线程可据此催一个关键帧、加快恢复(见 DeviceDetail 接线)
        continue
      }
      const d = key && sps && pps ? annexb([sps, pps, nal]) : annexb([nal])
      try {
        dec!.decode(new EncodedVideoChunk({ type: key ? 'key' : 'delta', timestamp: chunkTs, data: d }))
        if (key) needKey = false
      } catch (e) {
        post({ type: 'hint', msg: '解码异常: ' + (e as Error).message })
      }
    }
  }
}

self.onmessage = (e: MessageEvent) => {
  const m = e.data as { type: string; canvas?: OffscreenCanvas; data?: ArrayBuffer }
  if (m.type === 'canvas' && m.canvas) {
    canvas = m.canvas
    ctx = canvas.getContext('2d')
  } else if (m.type === 'feed' && m.data) {
    feed(new Uint8Array(m.data)) // WS:无时间戳,立即画
  } else if (m.type === 'reset') {
    resetDecoder()
  }
}

// 【RTCRtpScriptTransform:取帧也在 worker 里】WebRTC 接收端把 transform 设成本 worker 后,
// 编码帧【直接】在这里到达(readable),不经主线程 → 取帧不受 React 拖累。每帧带真实 RTP
// 时间戳,交给节拍器匀速呈现。
interface RtcEncodedFrame {
  data?: ArrayBuffer
  timestamp?: number
}
interface RtcTransformer {
  readable: ReadableStream
}
;(self as unknown as { onrtctransform: (e: { transformer: RtcTransformer }) => void }).onrtctransform = (event) => {
  pacing = true // WebRTC 路径:开节拍器
  const reader = event.transformer.readable.getReader()
  const pump = (): void => {
    reader
      .read()
      .then(({ value, done }) => {
        if (done) return
        const f = value as unknown as RtcEncodedFrame
        try {
          if (f?.data) feed(new Uint8Array(f.data), f.timestamp != null ? rtpToUs(f.timestamp) : undefined)
        } catch {
          /* 单帧异常不影响后续 */
        }
        pump()
      })
      .catch(() => {
        /* 流被关(切设备/断连),正常结束 */
      })
  }
  pump()
}
