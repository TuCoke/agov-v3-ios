// Dedicated Web Worker for off-main-thread WebCodecs H.264 decoding, OffscreenCanvas rendering,
// jitter guard (decodeQueueSize > 2 -> drop P-frame + PLI keyframe request), ABR telemetry,
// and zero-CPU screen-wall WebP thumbnail extraction from active big-screen H.264 frames.
// 独立视频解码 Web Worker：将 WebCodecs H.264 解码、JPEG/WebP 渲染、抗抖动丢帧+PLI 恢复、ABR 拥塞遥测
// 及大屏 H.264 帧复用导出 WebP 缩略图全部移出主线程，彻底消除 UI 卡顿。

const FLAG_KEYFRAME = 0x01
const FLAG_CONFIG = 0x02
const FLAG_WEBP = 0x40
const FLAG_JPEG = 0x80

const CTRL_REQ_KEYFRAME = 0x01
const CTRL_ABR_TELEMETRY = 0x02

interface InitMsg {
  type: 'init'
  canvas: OffscreenCanvas
  profile: 'wall' | 'control'
  wsUrl?: string
  wallThumbWidth?: number
  enableThumbRelay?: boolean
}

interface ImageFrameMsg {
  type: 'imageFrame'
  buffer: ArrayBuffer
  mime: 'image/jpeg' | 'image/webp'
}

interface StopMsg {
  type: 'stop'
}

type WorkerInMsg = InitMsg | ImageFrameMsg | StopMsg

let closed = false
let canvas: OffscreenCanvas | null = null
let ctx: OffscreenCanvasRenderingContext2D | null = null
let thumbCanvas: OffscreenCanvas | null = null
let thumbCtx: OffscreenCanvasRenderingContext2D | null = null
let profile: 'wall' | 'control' = 'control'
let wsUrl = ''
let wallThumbWidth = 240
let enableThumbRelay = false

let ws: WebSocket | null = null
let decoder: VideoDecoder | null = null
let configured = false
let waitingKey = true
let hwAccel: HardwareAcceleration = 'prefer-hardware'
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let reconnectAttempt = 0
let statsTimer: ReturnType<typeof setInterval> | null = null

let frameCount = 0
let bytesThisSec = 0
let droppedThisSec = 0
let totalThisSec = 0
let lastDrawAt = 0
let frameIntervalSum = 0
let frameIntervalCnt = 0
let curW = 0
let curH = 0
let lastMode = ''
let startedAt = Date.now()
let lastPLISentAt = 0
let lastThumbAt = 0
let thumbEncoding = false

// Single-flight image decode (latest-frame-wins) for wall cards
// 屏幕墙单飞行图像解码（后帧覆盖前帧），杜绝并发 createImageBitmap 积压
let imgDecoding = false
let pendingImg: { buffer: ArrayBuffer; mime: 'image/jpeg' | 'image/webp' } | null = null

function postMode(mode: string) {
  if (mode === lastMode) return
  lastMode = mode
  self.postMessage({ type: 'mode', mode })
}

function formatUptime(ms: number): string {
  const sec = Math.max(0, Math.floor(ms / 1000))
  const hh = String(Math.floor(sec / 3600)).padStart(2, '0')
  const mm = String(Math.floor((sec % 3600) / 60)).padStart(2, '0')
  const ss = String(sec % 60).padStart(2, '0')
  return `${hh}:${mm}:${ss}`
}

function formatRes(w: number, h: number): string {
  if (!w || !h) return ''
  const shortSide = Math.min(w, h)
  if (shortSide >= 1000) return '1080P'
  if (shortSide >= 700) return '720P'
  return `${w}x${h}`
}

function parseAVC1CodecFromSPS(data: Uint8Array): string {
  for (let i = 0; i + 7 < data.length; i++) {
    let offset = -1
    if (data[i] === 0 && data[i + 1] === 0 && data[i + 2] === 1) offset = i + 3
    else if (data[i] === 0 && data[i + 1] === 0 && data[i + 2] === 0 && data[i + 3] === 1) offset = i + 4
    if (offset > 0 && offset + 3 < data.length && (data[offset] & 0x1f) === 7) {
      const p = data[offset + 1].toString(16).padStart(2, '0').toUpperCase()
      const c = data[offset + 2].toString(16).padStart(2, '0').toUpperCase()
      const l = data[offset + 3].toString(16).padStart(2, '0').toUpperCase()
      return `avc1.${p}${c}${l}`
    }
  }
  return 'avc1.42E01F'
}

function requestKeyframePLI() {
  if (!ws || ws.readyState !== WebSocket.OPEN) return
  const now = performance.now()
  if (now - lastPLISentAt < 800) return
  lastPLISentAt = now
  try {
    ws.send(new Uint8Array([CTRL_REQ_KEYFRAME]))
  } catch {
    // ignore
  }
}

function sendABRTelemetry(dropped: number, queueDepth: number, fps: number) {
  if (profile !== 'control' || !ws || ws.readyState !== WebSocket.OPEN) return
  const buf = new ArrayBuffer(8)
  const view = new DataView(buf)
  view.setUint8(0, CTRL_ABR_TELEMETRY)
  view.setUint16(1, Math.min(65535, dropped), false)
  view.setUint8(3, Math.min(255, queueDepth))
  view.setUint8(4, Math.min(255, fps))
  view.setUint16(5, 0, false)
  view.setUint8(7, 0)
  try {
    ws.send(buf)
  } catch {
    // ignore
  }
}

// Relay a lightweight WebP thumbnail to the Screen Wall every 250ms (4 FPS) directly from
// the decoded H.264 big-screen canvas -> 0 extra phone screenshot CPU & 0 extra network traffic!
// 大屏 H.264 活跃时，每 250ms 直接从已解码画面离线编码 WebP 缩略图喂给屏幕墙，手机端 0 额外截屏 CPU 与 0 额外流量。
function maybeRelayWallThumb(srcW: number, srcH: number) {
  if (!enableThumbRelay || profile !== 'control' || !canvas || thumbEncoding || srcW <= 0 || srcH <= 0) return
  const now = performance.now()
  if (now - lastThumbAt < 250) return
  lastThumbAt = now
  thumbEncoding = true

  const tw = Math.min(wallThumbWidth, srcW)
  const th = Math.max(2, Math.round((srcH * tw) / srcW))
  if (!thumbCanvas || thumbCanvas.width !== tw || thumbCanvas.height !== th) {
    thumbCanvas = new OffscreenCanvas(tw, th)
    thumbCtx = thumbCanvas.getContext('2d', { alpha: false })
  }
  if (!thumbCtx || !thumbCanvas) {
    thumbEncoding = false
    return
  }
  thumbCtx.drawImage(canvas, 0, 0, tw, th)
  thumbCanvas
    .convertToBlob({ type: 'image/webp', quality: 0.65 })
    .then((blob) => blob.arrayBuffer())
    .then((buf) => {
      if (!closed) {
        ;(self as unknown as Worker).postMessage({ type: 'wallThumb', buffer: buf, mime: 'image/webp' }, [buf])
      }
    })
    .catch(() => {
      // ignore if WebP convertToBlob unavailable
    })
    .finally(() => {
      thumbEncoding = false
    })
}

function drawSource(source: CanvasImageSource, w: number, h: number) {
  if (!canvas) return
  curW = w
  curH = h
  if (canvas.width !== w || canvas.height !== h) {
    canvas.width = w
    canvas.height = h
    ctx = null
  }
  if (!ctx) {
    ctx = canvas.getContext('2d', { alpha: false, desynchronized: true })
    if (!ctx) return
    ctx.imageSmoothingEnabled = true
    ctx.imageSmoothingQuality = profile === 'control' ? 'high' : 'low'
  }
  ctx.drawImage(source, 0, 0, w, h)

  const now = performance.now()
  if (lastDrawAt > 0) {
    const dt = now - lastDrawAt
    if (dt > 0 && dt < 5000) {
      frameIntervalSum += dt
      frameIntervalCnt++
    }
  }
  lastDrawAt = now
  frameCount++

  if (profile === 'control') {
    maybeRelayWallThumb(w, h)
  }
}

function drainPendingImage() {
  if (closed || imgDecoding || !pendingImg) return
  const next = pendingImg
  pendingImg = null
  imgDecoding = true
  const blob = new Blob([next.buffer], { type: next.mime })
  createImageBitmap(blob)
    .then((bmp) => {
      try {
        if (!closed) drawSource(bmp, bmp.width, bmp.height)
      } finally {
        bmp.close()
      }
    })
    .catch(() => {
      // ignore corrupted frame
    })
    .finally(() => {
      imgDecoding = false
      if (!closed && pendingImg) drainPendingImage()
    })
}

function ensureDecoder(codec: string): boolean {
  if (typeof VideoDecoder === 'undefined') {
    postMode('浏览器不支持 WebCodecs')
    return false
  }
  if (decoder && decoder.state !== 'closed') {
    try {
      decoder.close()
    } catch {
      // ignore
    }
  }
  decoder = new VideoDecoder({
    output: (frame) => {
      try {
        drawSource(frame, frame.displayWidth, frame.displayHeight)
      } finally {
        frame.close()
      }
    },
    error: () => {
      configured = false
      waitingKey = true
      if (hwAccel === 'prefer-hardware') {
        hwAccel = 'no-preference'
      }
      requestKeyframePLI()
    },
  })
  try {
    decoder.configure({
      codec,
      hardwareAcceleration: hwAccel,
      optimizeForLatency: true,
    })
  } catch {
    hwAccel = 'no-preference'
    decoder.configure({
      codec,
      hardwareAcceleration: 'no-preference',
      optimizeForLatency: true,
    })
  }
  configured = true
  waitingKey = true
  postMode(hwAccel === 'prefer-hardware' ? 'H.264 硬解 (Worker)' : 'H.264 软解 (Worker)')
  return true
}

function connectControlWS() {
  if (closed || !wsUrl) return
  ws = new WebSocket(wsUrl)
  ws.binaryType = 'arraybuffer'

  ws.onopen = () => {
    reconnectAttempt = 0
  }

  ws.onmessage = (ev) => {
    if (closed || !(ev.data instanceof ArrayBuffer) || ev.data.byteLength <= 12) return
    const buf = new Uint8Array(ev.data)
    const flags = buf[0]
    const payload = buf.subarray(12)
    bytesThisSec += payload.byteLength
    totalThisSec++

    if (flags & FLAG_JPEG) {
      // Only wall or legacy fallback ever sends image frames; control stays pure H.264.
      const mime: 'image/webp' | 'image/jpeg' = flags & FLAG_WEBP ? 'image/webp' : 'image/jpeg'
      postMode(mime === 'image/webp' ? 'WebP 帧流' : '实时帧流')
      if (pendingImg) droppedThisSec++
      pendingImg = { buffer: payload.slice().buffer, mime }
      drainPendingImage()
      return
    }

    if (flags & FLAG_CONFIG) {
      const codec = parseAVC1CodecFromSPS(payload)
      ensureDecoder(codec)
      return
    }

    const isKey = (flags & FLAG_KEYFRAME) !== 0
    if (!configured) {
      if (!isKey) {
        postMode('等待关键帧…')
        requestKeyframePLI()
        return
      }
      const codec = parseAVC1CodecFromSPS(payload)
      if (!ensureDecoder(codec)) return
    }
    if (waitingKey && !isKey) return
    if (isKey) waitingKey = false

    if (decoder && decoder.state === 'configured') {
      // Strict jitter guard (scrcpy/WebRTC style): when decodeQueueSize > 2, drop P-frame
      // immediately and fire PLI (0x01) so the phone emits a fresh IDR within ~100ms.
      // 极致低延迟抗抖动：当解码队列超过 2 帧时立即丢弃 P 帧并向手机发送 PLI 关键帧请求，实现百毫秒级秒恢复。
      if (!isKey && decoder.decodeQueueSize > 2) {
        droppedThisSec++
        waitingKey = true
        requestKeyframePLI()
        return
      }
      try {
        const chunk = new EncodedVideoChunk({
          type: isKey ? 'key' : 'delta',
          timestamp: Math.round(performance.now() * 1000),
          data: payload,
        })
        decoder.decode(chunk)
      } catch {
        waitingKey = true
        requestKeyframePLI()
      }
    }
  }

  ws.onclose = () => {
    if (!closed) {
      postMode('重连中…')
      const base = Math.min(10000, 800 * Math.pow(2, Math.min(reconnectAttempt, 4)))
      const jitter = Math.floor(Math.random() * 400)
      reconnectAttempt++
      reconnectTimer = setTimeout(connectControlWS, base + jitter)
    }
  }
}

function cleanup() {
  closed = true
  pendingImg = null
  if (statsTimer !== null) {
    clearInterval(statsTimer)
    statsTimer = null
  }
  if (reconnectTimer !== null) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
  if (ws) {
    try {
      ws.close()
    } catch {
      // ignore
    }
    ws = null
  }
  if (decoder && decoder.state !== 'closed') {
    try {
      decoder.close()
    } catch {
      // ignore
    }
    decoder = null
  }
}

self.onmessage = (ev: MessageEvent<WorkerInMsg>) => {
  const msg = ev.data
  if (!msg) return
  if (msg.type === 'init') {
    canvas = msg.canvas
    profile = msg.profile
    wsUrl = msg.wsUrl || ''
    wallThumbWidth = msg.wallThumbWidth || 240
    enableThumbRelay = Boolean(msg.enableThumbRelay)
    startedAt = Date.now()
    closed = false

    statsTimer = setInterval(() => {
      const f = frameCount
      const kbps = Number(((bytesThisSec * 8) / 1000).toFixed(1))
      const frameMs = frameIntervalCnt > 0 ? Math.round(frameIntervalSum / frameIntervalCnt) : 0
      const lossPct = totalThisSec > 0 ? Number(((droppedThisSec * 100) / totalThisSec).toFixed(1)) : 0
      const qDepth = decoder ? decoder.decodeQueueSize : 0

      if (profile === 'control') {
        sendABRTelemetry(droppedThisSec, qDepth, f)
      }

      frameCount = 0
      bytesThisSec = 0
      droppedThisSec = 0
      totalThisSec = 0
      frameIntervalSum = 0
      frameIntervalCnt = 0

      self.postMessage({
        type: 'stats',
        fps: f,
        kbps,
        frameMs,
        lossPct,
        resLabel: formatRes(curW, curH),
        uptime: formatUptime(Date.now() - startedAt),
      })
    }, 1000)

    if (profile === 'control' && wsUrl) {
      connectControlWS()
    }
  } else if (msg.type === 'imageFrame') {
    if (closed) return
    postMode(msg.mime === 'image/webp' ? 'WebP 复用' : '复用帧流')
    bytesThisSec += msg.buffer.byteLength
    totalThisSec++
    if (pendingImg) droppedThisSec++
    pendingImg = { buffer: msg.buffer, mime: msg.mime }
    drainPendingImage()
  } else if (msg.type === 'stop') {
    cleanup()
  }
}
