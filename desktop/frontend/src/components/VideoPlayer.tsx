import React, { useEffect, useRef, useState } from 'react'

interface VideoPlayerProps {
  deviceId: string
  displayId?: number
  profile: 'wall' | 'control'
  active: boolean
  interactive?: boolean
  onTap?: (x: number, y: number) => void
  onSwipe?: (x1: number, y1: number, x2: number, y2: number, durationMs: number) => void
  onText?: (text: string) => void
  onKey?: (key: string) => void
}

const FLAG_KEYFRAME = 0x01
const FLAG_CONFIG = 0x02
const FLAG_JPEG = 0x80

function parseAVC1CodecFromSPS(data: Uint8Array): string {
  // Locate SPS NAL (type 7) after 00 00 00 01 or 00 00 01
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

export default function VideoPlayer({
  deviceId,
  displayId = 0,
  profile,
  active,
  interactive = false,
  onTap,
  onSwipe,
  onText,
  onKey,
}: VideoPlayerProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const canvasRef = useRef<HTMLCanvasElement | null>(null)
  const dragStart = useRef<{ x: number; y: number } | null>(null)
  const [visible, setVisible] = useState(true)
  const [stats, setStats] = useState<{ fps: number; mode: string }>({ fps: 0, mode: '连接中…' })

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

  useEffect(() => {
    if (!active || !visible) return

    let closed = false
    let ws: WebSocket | null = null
    let decoder: VideoDecoder | null = null
    let configured = false
    let waitingKey = true
    let frameCount = 0
    let reconnectTimer: number | null = null

    const fpsTimer = window.setInterval(() => {
      setStats((s) => ({ ...s, fps: frameCount }))
      frameCount = 0
    }, 1000)

    const drawToCanvas = (source: CanvasImageSource, w: number, h: number) => {
      const canvas = canvasRef.current
      if (!canvas) return
      if (canvas.width !== w || canvas.height !== h) {
        canvas.width = w
        canvas.height = h
      }
      const ctx = canvas.getContext('2d')
      if (!ctx) return
      ctx.imageSmoothingEnabled = true
      ctx.imageSmoothingQuality = 'high'
      ctx.drawImage(source, 0, 0, w, h)
      frameCount++
    }

    let hwAccel: HardwareAcceleration = 'prefer-hardware'

    const ensureDecoder = (codec: string) => {
      if (typeof VideoDecoder === 'undefined') {
        setStats((s) => ({ ...s, mode: '浏览器不支持 WebCodecs' }))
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
        error: (err) => {
          console.warn('[VideoPlayer] VideoDecoder error:', err)
          configured = false
          waitingKey = true
          // Automatically fall back to software/default acceleration if hardware decode rejects the profile
          if (hwAccel === 'prefer-hardware') {
            hwAccel = 'no-preference'
          }
        },
      })
      try {
        decoder.configure({
          codec,
          hardwareAcceleration: hwAccel,
          optimizeForLatency: true,
        })
      } catch (err) {
        console.warn('[VideoPlayer] configure failed, fallback to no-preference:', err)
        hwAccel = 'no-preference'
        decoder.configure({
          codec,
          hardwareAcceleration: 'no-preference',
          optimizeForLatency: true,
        })
      }
      configured = true
      waitingKey = true
      setStats((s) => ({ ...s, mode: hwAccel === 'prefer-hardware' ? 'H.264 硬解' : 'H.264 软解' }))
      return true
    }

    const connect = () => {
      if (closed) return
      const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const url = `${proto}//${window.location.host}/ws/video/${encodeURIComponent(deviceId)}?displayId=${displayId}&profile=${profile}`
      ws = new WebSocket(url)
      ws.binaryType = 'arraybuffer'

      ws.onmessage = async (ev) => {
        if (closed || !(ev.data instanceof ArrayBuffer) || ev.data.byteLength <= 12) return
        const buf = new Uint8Array(ev.data)
        const flags = buf[0]
        const payload = buf.subarray(12)

        if (flags & FLAG_JPEG) {
          setStats((s) => ({ ...s, mode: '实时帧流' }))
          try {
            const blob = new Blob([payload], { type: 'image/jpeg' })
            const bmp = await createImageBitmap(blob)
            drawToCanvas(bmp, bmp.width, bmp.height)
            bmp.close()
          } catch {
            // ignore corrupted frame
          }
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
            setStats((s) => ({ ...s, mode: '等待关键帧…' }))
            return
          }
          const codec = parseAVC1CodecFromSPS(payload)
          if (!ensureDecoder(codec)) return
        }
        if (waitingKey && !isKey) return
        if (isKey) waitingKey = false

        if (decoder && decoder.state === 'configured') {
          try {
            const chunk = new EncodedVideoChunk({
              type: isKey ? 'key' : 'delta',
              timestamp: Math.round(performance.now() * 1000),
              data: payload,
            })
            decoder.decode(chunk)
          } catch (err) {
            console.warn('[VideoPlayer] decode error:', err)
            waitingKey = true
          }
        }
      }

      ws.onclose = () => {
        if (!closed) {
          setStats({ fps: 0, mode: '重连中…' })
          reconnectTimer = window.setTimeout(connect, 1200)
        }
      }
    }

    connect()

    return () => {
      closed = true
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
  }, [deviceId, displayId, profile, active, visible])

  const getNormalizedCoords = (e: React.MouseEvent) => {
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
          onKey?.('del')
        } else if (e.key === 'Enter') {
          e.preventDefault()
          onKey?.('enter')
        } else if (e.key === 'Escape') {
          e.preventDefault()
          onKey?.('back')
        } else if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
          e.preventDefault()
          onText?.(e.key)
        }
      }}
      onWheel={(e) => {
        if (!interactive || !onSwipe) return
        e.preventDefault()
        if (e.deltaY > 0) {
          onSwipe(0.5, 0.72, 0.5, 0.32, 220)
        } else {
          onSwipe(0.5, 0.32, 0.5, 0.72, 220)
        }
      }}
    >
      <canvas
        ref={canvasRef}
        style={{
          maxWidth: '100%',
          maxHeight: '100%',
          objectFit: 'contain',
          display: 'block',
          userSelect: 'none',
          cursor: interactive ? 'crosshair' : 'pointer',
        }}
        onMouseDown={(e) => {
          if (!interactive) return
          const pt = getNormalizedCoords(e)
          if (pt) dragStart.current = pt
        }}
        onMouseUp={(e) => {
          if (!interactive || !dragStart.current) return
          const end = getNormalizedCoords(e)
          const start = dragStart.current
          dragStart.current = null
          if (!end) return
          const dist = Math.hypot(end.x - start.x, end.y - start.y)
          if (dist < 0.02) {
            onTap?.(start.x, start.y)
          } else {
            onSwipe?.(start.x, start.y, end.x, end.y, 260)
          }
        }}
      />
      <div
        style={{
          position: 'absolute',
          right: 6,
          bottom: 6,
          background: 'rgba(10,12,16,0.72)',
          color: '#b8c4d9',
          fontSize: 10,
          padding: '2px 6px',
          borderRadius: 4,
          pointerEvents: 'none',
        }}
      >
        {stats.mode} {stats.fps > 0 ? `· ${stats.fps} FPS` : ''}
      </div>
    </div>
  )
}
