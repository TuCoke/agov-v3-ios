import React, { useEffect, useRef, useState } from 'react'
import { WallImageMime, wallMux } from '../utils/wallMux'

interface VideoPlayerProps {
  deviceId: string
  displayId?: number
  profile: 'wall' | 'control'
  active: boolean
  interactive?: boolean
  // Real-time binary touch stream callbacks (<20ms scrcpy-level pointer streaming)
  // 实时二进制触控流回调（按下/移动/抬起/滚轮直通持久化 WebSocket，实现 <20ms scrcpy 级跟手）
  onTouchDown?: (x: number, y: number) => boolean
  onTouchMove?: (x: number, y: number) => boolean
  onTouchUp?: (x: number, y: number) => boolean
  onScroll?: (deltaY: number) => boolean
  // Legacy high-level callbacks (used for script recording, anti-bot jitter sync, or fallback)
  // 兼容高层回调（用于操作录制、防风控随机延迟同步或兜底）
  onTap?: (x: number, y: number) => void
  onSwipe?: (x1: number, y1: number, x2: number, y2: number, durationMs: number) => void
  onText?: (text: string) => void
  onKey?: (key: string) => void
}

const FLAG_KEYFRAME = 0x01
const FLAG_CONFIG = 0x02
const FLAG_WEBP = 0x40
const FLAG_JPEG = 0x80
const CTRL_REQ_KEYFRAME = 0x01
const CTRL_ABR_TELEMETRY = 0x02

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

function VideoPlayerInner({
  deviceId,
  displayId = 0,
  profile,
  active,
  interactive = false,
  onTouchDown,
  onTouchMove,
  onTouchUp,
  onScroll,
  onTap,
  onSwipe,
  onText,
  onKey,
}: VideoPlayerProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const canvasRef = useRef<HTMLCanvasElement | null>(null)
  const ctxRef = useRef<CanvasRenderingContext2D | null>(null)
  const dragStart = useRef<{ x: number; y: number; realtime: boolean } | null>(null)
  const cbRef = useRef({ onTouchDown, onTouchMove, onTouchUp, onScroll, onTap, onSwipe, onText, onKey })
  cbRef.current = { onTouchDown, onTouchMove, onTouchUp, onScroll, onTap, onSwipe, onText, onKey }

  // Increment canvasEpoch whenever a transferred OffscreenCanvas needs a fresh DOM <canvas> element.
  // 每次重建 OffscreenCanvas Worker 时递增 canvasEpoch，确保重新挂载全新 <canvas>（同一 canvas 不可重复 transfer）。
  const [canvasEpoch, setCanvasEpoch] = useState(0)
  const transferredCanvasRef = useRef<HTMLCanvasElement | null>(null)

  const [visible, setVisible] = useState(true)
  const [pageVisible, setPageVisible] = useState(() =>
    typeof document === 'undefined' ? true : document.visibilityState !== 'hidden',
  )
  // Visual touch ripple feedback for instant tactile confirmation over cross-network P2P
  // 点击涟漪视觉反馈：跨网 P2P 操作时立即给出触点反馈，提升大屏交互手感
  const [ripple, setRipple] = useState<{ x: number; y: number; id: number } | null>(null)
  const rippleTimerRef = useRef<number | null>(null)
  const triggerRipple = (clientX: number, clientY: number) => {
    const box = containerRef.current
    if (!box) return
    const rect = box.getBoundingClientRect()
    setRipple({ x: clientX - rect.left, y: clientY - rect.top, id: Date.now() })
    if (rippleTimerRef.current !== null) window.clearTimeout(rippleTimerRef.current)
    rippleTimerRef.current = window.setTimeout(() => setRipple(null), 260)
  }

  // Default hidden so the screen stays clean; click the bottom-right pill to toggle the P2P/bitrate HUD.
  // 默认不显示 HUD 浮窗保持画面干净；点击右下角按钮即可按需展开/收起 P2P 与码率诊断信息。
  const [showHud, setShowHud] = useState(false)
  // 诊断 HUD 关闭时跳过每秒 setStats：否则屏幕墙上每张卡片每秒都会触发一次 React 重渲染，
  // 设备数多时会造成明显掉帧甚至界面卡顿（HUD 打开时才需要这些统计值）。
  const showHudRef = useRef(false)
  useEffect(() => {
    showHudRef.current = showHud
  }, [showHud])
  const [stats, setStats] = useState({
    fps: 0,
    mode: '连接中…',
    kbps: 0,
    frameMs: 0,
    lossPct: 0,
    resLabel: '',
    uptime: '00:00:00',
    linkType: '',
    isP2P: true,
    rttMs: -1,
  })

  // Pause wall streams automatically when the desktop window is minimized/hidden
  // 窗口最小化或切到后台时自动暂停小屏墙拉流，释放带宽与 GPU/CPU
  useEffect(() => {
    if (profile === 'control') {
      setPageVisible(true)
      return
    }
    const onVis = () => setPageVisible(document.visibilityState !== 'hidden')
    document.addEventListener('visibilitychange', onVis)
    return () => document.removeEventListener('visibilitychange', onVis)
  }, [profile])

  // Viewport culling for Screen Wall cards
  useEffect(() => {
    if (profile === 'control' || !containerRef.current) {
      setVisible(true)
      return
    }
    const obs = new IntersectionObserver(
      (entries) => {
        if (entries[0]) setVisible(entries[0].isIntersecting)
      },
      { threshold: 0.05 },
    )
    obs.observe(containerRef.current)
    return () => obs.disconnect()
  }, [profile])

  // Poll real-time link type (UDP P2P XTCP vs IPv6 vs STCP relay vs LAN) & RTT only when HUD is toggled on.
  // 仅在用户主动打开 HUD 诊断开关时每 3 秒探测真实通道类型（IPv6/P2P/STCP/LAN）与 RTT，默认关闭零额外开销。
  useEffect(() => {
    if (!active || !visible || !pageVisible || !showHud) return
    let stopped = false
    const poll = async () => {
      try {
        const res = await fetch(`/api/devices/${encodeURIComponent(deviceId)}/net-stats`)
        if (!res.ok || stopped) return
        const data = await res.json()
        if (stopped) return
        setStats((s) => ({
          ...s,
          linkType: data.linkType || s.linkType,
          isP2P: data.isP2P !== false,
          rttMs: typeof data.rttMs === 'number' ? data.rttMs : -1,
        }))
      } catch {
        // ignore transient network errors
      }
    }
    poll()
    const timer = window.setInterval(poll, 3000)
    return () => {
      stopped = true
      window.clearInterval(timer)
    }
  }, [active, visible, pageVisible, profile, showHud, deviceId])

  useEffect(() => {
    if (!active || !visible || !pageVisible) return

    let closed = false
    const wallKey = `${deviceId}:${displayId}`

    // -------------------------------------------------------------------------
    // 1. Screen Wall path: shared multiplexed WebSocket (/ws/wall) supporting WebP & JPEG
    //    Uses browser-native background createImageBitmap decoding (zero extra Worker memory per card).
    // 1. 屏幕墙路径：单条多路复用 WebSocket（/ws/wall），支持 WebP/JPEG 与 0ms LRU 缩略图秒显。
    // -------------------------------------------------------------------------
    if (profile === 'wall') {
      let frameCount = 0
      let bytesThisSec = 0
      let droppedThisSec = 0
      let totalThisSec = 0
      let lastDrawAt = 0
      let frameIntervalSum = 0
      let frameIntervalCnt = 0
      let curW = 0
      let curH = 0
      const startedAt = Date.now()
      let lastMode = ''
      let imgDecoding = false
      let pendingImg: { payload: Uint8Array<ArrayBuffer>; mime: WallImageMime } | null = null

      const setModeOnce = (mode: string) => {
        if (mode === lastMode) return
        lastMode = mode
        setStats((s) => (s.mode === mode ? s : { ...s, mode }))
      }

      const fpsTimer = window.setInterval(() => {
        const f = frameCount
        const kbps = Number(((bytesThisSec * 8) / 1000).toFixed(1))
        const frameMs = frameIntervalCnt > 0 ? Math.round(frameIntervalSum / frameIntervalCnt) : 0
        const lossPct = totalThisSec > 0 ? Number(((droppedThisSec * 100) / totalThisSec).toFixed(1)) : 0
        const sec = Math.max(0, Math.floor((Date.now() - startedAt) / 1000))
        const uptime = `${String(Math.floor(sec / 3600)).padStart(2, '0')}:${String(Math.floor((sec % 3600) / 60)).padStart(2, '0')}:${String(sec % 60).padStart(2, '0')}`
        const resLabel = curW && curH ? `${curW}x${curH}` : ''

        frameCount = 0
        bytesThisSec = 0
        droppedThisSec = 0
        totalThisSec = 0
        frameIntervalSum = 0
        frameIntervalCnt = 0
        // HUD 关闭时不更新统计 state，避免每卡每秒重渲染
        if (showHudRef.current) {
          setStats((s) => ({ ...s, fps: f, kbps, frameMs, lossPct, resLabel, uptime }))
        }
      }, 1000)

      const drawBmp = (bmp: ImageBitmap) => {
        const canvas = canvasRef.current
        if (!canvas) return
        curW = bmp.width
        curH = bmp.height
        if (canvas.width !== bmp.width || canvas.height !== bmp.height) {
          canvas.width = bmp.width
          canvas.height = bmp.height
          ctxRef.current = null
        }
        let ctx = ctxRef.current
        if (!ctx) {
          ctx = canvas.getContext('2d', { alpha: false, desynchronized: true })
          if (!ctx) return
          ctx.imageSmoothingEnabled = true
          ctx.imageSmoothingQuality = 'low'
          ctxRef.current = ctx
        }
        ctx.drawImage(bmp, 0, 0, bmp.width, bmp.height)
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
      }

      const drainImg = () => {
        if (closed || imgDecoding || !pendingImg) return
        const next = pendingImg
        pendingImg = null
        imgDecoding = true
        const blob = new Blob([next.payload], { type: next.mime })
        createImageBitmap(blob)
          .then((bmp) => {
            try {
              if (!closed) drawBmp(bmp)
            } finally {
              bmp.close()
            }
          })
          .catch(() => {
            // ignore corrupted frame
          })
          .finally(() => {
            imgDecoding = false
            if (!closed && pendingImg) drainImg()
          })
      }

      const unsub = wallMux.subscribe(wallKey, (payload, mime) => {
        if (closed) return
        setModeOnce(mime === 'image/webp' ? 'WebP 复用' : '复用帧流')
        bytesThisSec += payload.byteLength
        totalThisSec++
        if (pendingImg) droppedThisSec++
        pendingImg = { payload, mime }
        drainImg()
      })

      return () => {
        closed = true
        pendingImg = null
        window.clearInterval(fpsTimer)
        unsub()
      }
    }

    // -------------------------------------------------------------------------
    // 2. Big-screen control path: off-main-thread WebCodecs Worker + OffscreenCanvas
    //    + zero-CPU WebP thumbnail relay back to Screen Wall (pauses phone wall capture).
    // 2. 大屏控屏路径：独立 Web Worker + OffscreenCanvas 硬件解码，零主线程阻塞，
    //    并自动复用已解码 H.264 帧导出 WebP 缩略图喂给屏幕墙（手机端 0 额外截屏 CPU）。
    // -------------------------------------------------------------------------
    // 防死循环守卫：如果当前 <canvas> 已经被 transferControlToOffscreen 过，
    // 说明本次 effect 不能复用它（OffscreenCanvas 只能 transfer 一次），必须先换一个新的 canvas 再重跑。
    // 注意：绝不能在 cleanup 里 setState（曾经在 cleanup 里 setCanvasEpoch，导致
    // canvasEpoch 变化 → effect 重跑 → cleanup 再次 setState 的无限循环：
    // 每秒上千次重建 Worker/WebSocket/建流拆流，直接把界面卡死、虚屏黑屏）。
    const currentCanvas = canvasRef.current
    if (profile === 'control' && currentCanvas && transferredCanvasRef.current === currentCanvas) {
      setCanvasEpoch((n) => n + 1)
      return
    }

    const releaseWallReuse = wallMux.acquireH264Reuse(wallKey)
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${proto}//${window.location.host}/ws/video/${encodeURIComponent(deviceId)}?displayId=${displayId}&profile=control`

    const canvas = canvasRef.current
    const canOffscreen =
      typeof Worker !== 'undefined' &&
      typeof OffscreenCanvas !== 'undefined' &&
      canvas !== null &&
      typeof canvas.transferControlToOffscreen === 'function' &&
      transferredCanvasRef.current !== canvas

    if (canOffscreen && canvas) {
      let worker: Worker | null = null
      try {
        const offscreen = canvas.transferControlToOffscreen()
        transferredCanvasRef.current = canvas
        worker = new Worker(new URL('../workers/videoDecoder.worker.ts', import.meta.url), { type: 'module' })
        worker.onmessage = (ev) => {
          if (closed) return
          const msg = ev.data
          if (!msg) return
          if (msg.type === 'mode') {
            setStats((s) => (s.mode === msg.mode ? s : { ...s, mode: msg.mode }))
          } else if (msg.type === 'stats') {
            setStats((s) => ({
              ...s,
              fps: msg.fps,
              kbps: msg.kbps,
              frameMs: msg.frameMs,
              lossPct: msg.lossPct,
              resLabel: msg.resLabel,
              uptime: msg.uptime,
            }))
          } else if (msg.type === 'wallThumb' && msg.buffer instanceof ArrayBuffer) {
            wallMux.injectLocalFrame(wallKey, new Uint8Array(msg.buffer) as Uint8Array<ArrayBuffer>, msg.mime || 'image/webp')
          }
        }
        worker.postMessage(
          {
            type: 'init',
            canvas: offscreen,
            profile: 'control',
            wsUrl,
            wallThumbWidth: 240,
            enableThumbRelay: true,
          },
          [offscreen],
        )
        return () => {
          closed = true
          releaseWallReuse()
          if (worker) {
            try {
              worker.postMessage({ type: 'stop' })
              worker.terminate()
            } catch {
              // ignore
            }
          }
          // 重置 transferredCanvasRef 由下一次 effect 的守卫逻辑处理并换新 canvas；
          // 这里禁止 setState，否则会触发 canvasEpoch 自增 → effect 重跑 → 无限重建（界面卡死）。
        }
      } catch (err) {
        console.warn('[VideoPlayer] OffscreenCanvas worker init failed, falling back to main thread:', err)
        if (worker) {
          try {
            worker.terminate()
          } catch {
            // ignore
          }
        }
      }
    }

    // Main-thread fallback (for browsers without OffscreenCanvas transfer) with full jitter guard + PLI + ABR.
    // 主线程兜底路径（仅在浏览器不支持 OffscreenCanvas 时启用），同样具备抗抖动丢帧 + PLI + ABR。
    let ws: WebSocket | null = null
    let decoder: VideoDecoder | null = null
    let configured = false
    let waitingKey = true
    let hwAccel: HardwareAcceleration = 'prefer-hardware'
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
    let lastPLISentAt = 0
    const startedAt = Date.now()
    let reconnectTimer: number | null = null
    let reconnectAttempt = 0

    const setModeOnce = (mode: string) => {
      if (mode === lastMode) return
      lastMode = mode
      setStats((s) => (s.mode === mode ? s : { ...s, mode }))
    }

    const requestPLI = () => {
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

    const fpsTimer = window.setInterval(() => {
      const f = frameCount
      const kbps = Number(((bytesThisSec * 8) / 1000).toFixed(1))
      const frameMs = frameIntervalCnt > 0 ? Math.round(frameIntervalSum / frameIntervalCnt) : 0
      const lossPct = totalThisSec > 0 ? Number(((droppedThisSec * 100) / totalThisSec).toFixed(1)) : 0
      const sec = Math.max(0, Math.floor((Date.now() - startedAt) / 1000))
      const uptime = `${String(Math.floor(sec / 3600)).padStart(2, '0')}:${String(Math.floor((sec % 3600) / 60)).padStart(2, '0')}:${String(sec % 60).padStart(2, '0')}`
      const shortSide = Math.min(curW, curH)
      const resLabel = shortSide >= 1000 ? '1080P' : shortSide >= 700 ? '720P' : curW && curH ? `${curW}x${curH}` : ''

      if (ws && ws.readyState === WebSocket.OPEN) {
        const ab = new ArrayBuffer(8)
        const dv = new DataView(ab)
        dv.setUint8(0, CTRL_ABR_TELEMETRY)
        dv.setUint16(1, Math.min(65535, droppedThisSec), false)
        dv.setUint8(3, Math.min(255, decoder ? decoder.decodeQueueSize : 0))
        dv.setUint8(4, Math.min(255, f))
        dv.setUint16(5, 0, false)
        try {
          ws.send(ab)
        } catch {
          // ignore
        }
      }

      frameCount = 0
      bytesThisSec = 0
      droppedThisSec = 0
      totalThisSec = 0
      frameIntervalSum = 0
      frameIntervalCnt = 0
      // HUD 关闭时不更新统计 state（ABR 遥测仍然照常发送，不影响自适应码率）
      if (showHudRef.current) {
        setStats((s) => ({ ...s, fps: f, kbps, frameMs, lossPct, resLabel, uptime }))
      }
    }, 1000)

    const drawToCanvas = (source: CanvasImageSource, w: number, h: number) => {
      const c = canvasRef.current
      if (!c) return
      curW = w
      curH = h
      if (c.width !== w || c.height !== h) {
        c.width = w
        c.height = h
        ctxRef.current = null
      }
      let ctx = ctxRef.current
      if (!ctx) {
        ctx = c.getContext('2d', { alpha: false, desynchronized: true })
        if (!ctx) return
        ctx.imageSmoothingEnabled = true
        ctx.imageSmoothingQuality = 'high'
        ctxRef.current = ctx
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
    }

    const ensureDecoder = (codec: string) => {
      if (typeof VideoDecoder === 'undefined') {
        setModeOnce('浏览器不支持 WebCodecs')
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
            drawToCanvas(frame, frame.displayWidth, frame.displayHeight)
          } finally {
            frame.close()
          }
        },
        error: () => {
          configured = false
          waitingKey = true
          if (hwAccel === 'prefer-hardware') hwAccel = 'no-preference'
          requestPLI()
        },
      })
      try {
        decoder.configure({ codec, hardwareAcceleration: hwAccel, optimizeForLatency: true })
      } catch {
        hwAccel = 'no-preference'
        decoder.configure({ codec, hardwareAcceleration: 'no-preference', optimizeForLatency: true })
      }
      configured = true
      waitingKey = true
      setModeOnce(hwAccel === 'prefer-hardware' ? 'H.264 硬解' : 'H.264 软解')
      return true
    }

    const connect = () => {
      if (closed) return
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
        if (flags & FLAG_JPEG) return
        if (flags & FLAG_CONFIG) {
          ensureDecoder(parseAVC1CodecFromSPS(payload))
          return
        }
        const isKey = (flags & FLAG_KEYFRAME) !== 0
        if (!configured) {
          if (!isKey) {
            setModeOnce('等待关键帧…')
            requestPLI()
            return
          }
          if (!ensureDecoder(parseAVC1CodecFromSPS(payload))) return
        }
        if (waitingKey && !isKey) return
        if (isKey) waitingKey = false
        if (decoder && decoder.state === 'configured') {
          if (!isKey && decoder.decodeQueueSize > 2) {
            droppedThisSec++
            waitingKey = true
            requestPLI()
            return
          }
          try {
            decoder.decode(
              new EncodedVideoChunk({
                type: isKey ? 'key' : 'delta',
                timestamp: Math.round(performance.now() * 1000),
                data: payload,
              }),
            )
          } catch {
            waitingKey = true
            requestPLI()
          }
        }
      }
      ws.onclose = () => {
        if (!closed) {
          setModeOnce('重连中…')
          const base = Math.min(10000, 1000 * Math.pow(2, Math.min(reconnectAttempt, 4)))
          reconnectAttempt++
          reconnectTimer = window.setTimeout(connect, base + Math.floor(Math.random() * 400))
        }
      }
    }

    connect()
    return () => {
      closed = true
      releaseWallReuse()
      window.clearInterval(fpsTimer)
      if (reconnectTimer) window.clearTimeout(reconnectTimer)
      if (ws) ws.close()
      if (decoder && decoder.state !== 'closed') {
        try {
          decoder.close()
        } catch {
          // ignore
        }
      }
    }
  }, [deviceId, displayId, profile, active, visible, pageVisible, canvasEpoch])

  const getNormalizedCoords = (e: React.PointerEvent | React.MouseEvent) => {
    const canvas = canvasRef.current
    if (!canvas) return null
    const rect = canvas.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return null
    const x = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width))
    const y = Math.max(0, Math.min(1, (e.clientY - rect.top) / rect.height))
    return { x, y }
  }

  return (
    <div
      ref={containerRef}
      tabIndex={interactive ? 0 : undefined}
      style={{
        width: '100%',
        height: '100%',
        position: 'relative',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        outline: 'none',
      }}
      onKeyDown={(e) => {
        if (!interactive) return
        if (e.key === 'Backspace') {
          e.preventDefault()
          cbRef.current.onKey?.('del')
        } else if (e.key === 'Enter') {
          e.preventDefault()
          cbRef.current.onKey?.('enter')
        } else if (e.key === 'Escape') {
          e.preventDefault()
          cbRef.current.onKey?.('back')
        } else if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
          e.preventDefault()
          cbRef.current.onText?.(e.key)
        }
      }}
      onWheel={(e) => {
        if (!interactive) return
        e.preventDefault()
        if (cbRef.current.onScroll?.(e.deltaY)) return
        if (!cbRef.current.onSwipe) return
        if (e.deltaY > 0) {
          cbRef.current.onSwipe(0.5, 0.72, 0.5, 0.32, 220)
        } else {
          cbRef.current.onSwipe(0.5, 0.32, 0.5, 0.72, 220)
        }
      }}
    >
      <canvas
        key={`${deviceId}:${displayId}:${profile}:${canvasEpoch}`}
        ref={canvasRef}
        style={{
          maxWidth: '100%',
          maxHeight: '100%',
          objectFit: 'contain',
          display: 'block',
          userSelect: 'none',
          touchAction: 'none',
          cursor: interactive ? 'crosshair' : 'pointer',
        }}
        onContextMenu={(e) => {
          // Right-click triggers Android Back key (scrcpy ergonomics) and suppresses browser context menu.
          // 大屏右键直接触发手机返回键（对齐 scrcpy 顺手交互），同时屏蔽浏览器默认右键菜单。
          if (!interactive) return
          e.preventDefault()
          triggerRipple(e.clientX, e.clientY)
          cbRef.current.onKey?.('back')
        }}
        onPointerDown={(e) => {
          if (!interactive || e.button !== 0) return
          const pt = getNormalizedCoords(e)
          if (!pt) return
          triggerRipple(e.clientX, e.clientY)
          try {
            e.currentTarget.setPointerCapture(e.pointerId)
          } catch {
            // ignore
          }
          const realtime = Boolean(cbRef.current.onTouchDown?.(pt.x, pt.y))
          dragStart.current = { x: pt.x, y: pt.y, realtime }
        }}
        onPointerMove={(e) => {
          if (!interactive || !dragStart.current || !dragStart.current.realtime) return
          const pt = getNormalizedCoords(e)
          if (pt) {
            cbRef.current.onTouchMove?.(pt.x, pt.y)
          }
        }}
        onPointerUp={(e) => {
          if (!interactive || !dragStart.current) return
          const end = getNormalizedCoords(e)
          const start = dragStart.current
          dragStart.current = null
          try {
            if (e.currentTarget.hasPointerCapture(e.pointerId)) {
              e.currentTarget.releasePointerCapture(e.pointerId)
            }
          } catch {
            // ignore
          }
          if (!end) return
          if (start.realtime) {
            cbRef.current.onTouchUp?.(end.x, end.y)
            return
          }
          const dist = Math.hypot(end.x - start.x, end.y - start.y)
          if (dist < 0.02) {
            cbRef.current.onTap?.(start.x, start.y)
          } else {
            cbRef.current.onSwipe?.(start.x, start.y, end.x, end.y, 260)
          }
        }}
        onPointerCancel={(e) => {
          if (!dragStart.current) return
          const start = dragStart.current
          dragStart.current = null
          if (start.realtime) {
            const pt = getNormalizedCoords(e) || start
            cbRef.current.onTouchUp?.(pt.x, pt.y)
          }
        }}
      />
      {ripple && (
        <span
          key={ripple.id}
          style={{
            position: 'absolute',
            left: ripple.x - 14,
            top: ripple.y - 14,
            width: 28,
            height: 28,
            borderRadius: '50%',
            border: '2px solid rgba(96, 165, 250, 0.9)',
            background: 'rgba(59, 130, 246, 0.25)',
            pointerEvents: 'none',
            zIndex: 6,
          }}
        />
      )}
      {showHud && (
        <div
          onClick={(e) => {
            e.stopPropagation()
            setShowHud(false)
          }}
          title="点击收起网络诊断浮窗"
          style={{
            position: 'absolute',
            left: 8,
            top: 8,
            background: 'rgba(8, 10, 14, 0.78)',
            color: '#e6edf7',
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
            fontSize: profile === 'control' ? 12 : 10,
            lineHeight: 1.45,
            padding: profile === 'control' ? '8px 10px' : '5px 7px',
            borderRadius: 6,
            border: '1px solid rgba(255,255,255,0.08)',
            cursor: 'pointer',
            userSelect: 'none',
            zIndex: 5,
            minWidth: profile === 'control' ? 118 : 96,
          }}
        >
          <div>{stats.uptime}</div>
          <div style={{ color: stats.isP2P ? '#5ad488' : '#f5a623', fontWeight: 600 }}>
            {stats.linkType || stats.mode}
          </div>
          <div>{stats.fps} fps</div>
          <div>{stats.kbps.toFixed(1)} Kbps</div>
          <div>{stats.rttMs >= 0 ? `${Math.round(stats.rttMs)} ms` : '-- ms'}</div>
          <div>{stats.frameMs > 0 ? `${stats.frameMs} ms frm.` : '-- ms frm.'}</div>
          <div>{stats.lossPct.toFixed(1)}% loss</div>
          {stats.resLabel && <div>{stats.resLabel}</div>}
        </div>
      )}
      <button
        type="button"
        onClick={(e) => {
          e.stopPropagation()
          setShowHud((v) => !v)
        }}
        title={showHud ? '点击关闭 P2P/码率诊断浮窗' : '点击打开 P2P/码率诊断浮窗'}
        style={{
          position: 'absolute',
          right: 6,
          bottom: 6,
          background: showHud ? 'rgba(34,197,94,0.22)' : 'rgba(10,12,16,0.72)',
          color: showHud ? '#9be7b5' : '#b8c4d9',
          border: showHud ? '1px solid rgba(90,212,136,0.45)' : '1px solid rgba(255,255,255,0.08)',
          fontSize: 10,
          padding: '2px 6px',
          borderRadius: 4,
          cursor: 'pointer',
          userSelect: 'none',
          zIndex: 5,
        }}
      >
        {showHud && stats.linkType ? stats.linkType : stats.mode} {stats.fps > 0 ? `· ${stats.fps} FPS` : ''}
      </button>
    </div>
  )
}

const VideoPlayer = React.memo(
  VideoPlayerInner,
  (prev, next) =>
    prev.deviceId === next.deviceId &&
    prev.displayId === next.displayId &&
    prev.profile === next.profile &&
    prev.active === next.active &&
    prev.interactive === next.interactive,
)

export default VideoPlayer
