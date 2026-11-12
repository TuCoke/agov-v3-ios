import { useCallback, useEffect, useRef, useState } from 'react'

// H.264(AnnexB)→ WebCodecs VideoDecoder → 画到 canvas。
//
// 【两条路】能把画布搬进 Web Worker 离屏渲染(现代 Chrome 都能)就走 worker:解码+绘制全离
// 主线程,React 再忙也不抢占视频 → 稳 60fps(见 videoWorker.ts)。不能则回退主线程解码(原逻辑)。
// 对外接口 { feed, reset, hint, frame } 两条路一致,调用方无感。
// 注意:WebCodecs 需安全上下文(localhost / HTTPS),局域网 HTTP 下 VideoDecoder 不存在。

export const hasWebCodecs = typeof (window as any).VideoDecoder !== 'undefined'

// 能否把画布 transfer 给 worker 离屏渲染。能则解码+绘制全离主线程(最顺)。
const canWorker =
  hasWebCodecs &&
  typeof Worker !== 'undefined' &&
  typeof OffscreenCanvas !== 'undefined' &&
  typeof HTMLCanvasElement !== 'undefined' &&
  typeof HTMLCanvasElement.prototype.transferControlToOffscreen === 'function'

function noCodecMsg() {
  return `此浏览器/访问方式不支持视频解码(WebCodecs)。请用 http://127.0.0.1:${location.port}/ 或 localhost 打开;远程访问需 HTTPS。`
}
const hex = (n: number) => n.toString(16).padStart(2, '0')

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

export function useH264(canvasRef: React.RefObject<HTMLCanvasElement>, onNeedKey?: () => void) {
  // worker 解码器在"按关键帧边界丢帧"后会喊一声 needkey,主线程据此催服务端出一个关键帧,
  // 让画面在 ~1 个 RTT 内恢复(否则要等下一个自然关键帧,桥的 GOP 有 10s)。走 ref 免重建 worker。
  const onNeedKeyRef = useRef(onNeedKey)
  onNeedKeyRef.current = onNeedKey
  const [hint, setHint] = useState(hasWebCodecs ? '连接视频…' : noCodecMsg())
  // frame 当前视频帧的尺寸(= 设备当前朝向下的画面尺寸,横屏时宽>高)。调用方判断朝向用。
  const [frame, setFrame] = useState<{ w: number; h: number } | null>(null)
  // stat worker 帧率:fps=画到屏幕,dec=解码器输出,drawMs=每秒 drawImage 耗时(定位绘制瓶颈)。
  const [stat, setStat] = useState<{ fps: number; dec: number; drawMs: number } | null>(null)

  // ============ worker 路径:解码+绘制全在 Web Worker(离屏渲染) ============
  const workerRef = useRef<Worker | null>(null)
  const transferredRef = useRef<HTMLCanvasElement | null>(null) // 已把控制权转给 worker 的那个 canvas 元素

  const workerGeneration = useRef(0)

  useEffect(() => {
    if (!canWorker) return
    const generation = ++workerGeneration.current
    // StrictMode 的 setup→cleanup→setup 使用同一画布，不能销毁已经取得画布的 Worker。
    const w = workerRef.current || new Worker(new URL('./videoWorker.ts', import.meta.url), { type: 'module' })
    workerRef.current = w
    w.onmessage = (e: MessageEvent) => {
      const m = e.data as { type: string; w?: number; h?: number; msg?: string; fps?: number; dec?: number; drawMs?: number }
      if (m.type === 'frame' && m.w && m.h) setFrame({ w: m.w, h: m.h })
      else if (m.type === 'hint') setHint(m.msg || '')
      else if (m.type === 'stat' && typeof m.fps === 'number') {
        setStat({ fps: m.fps, dec: m.dec ?? 0, drawMs: m.drawMs ?? 0 })
        if (new URLSearchParams(window.location.search).get('rtcdiag') === '1') {
          console.info('[video-diag] ' + JSON.stringify({ ...m, time: new Date().toISOString() }))
        }
      }
      else if (m.type === 'needkey') onNeedKeyRef.current?.() // 丢帧后催关键帧,加快恢复
    }
    return () => {
      // 同一轮同步重建会先增加代次并复用 Worker；真正卸载则在微任务中释放。
      queueMicrotask(() => {
        if (workerGeneration.current !== generation) return
        w.terminate()
        if (workerRef.current === w) {
          workerRef.current = null
          transferredRef.current = null
        }
      })
    }
  }, [])

  // 画布出现/更换时把控制权转给 worker(每个 canvas 元素只能 transfer 一次,故按元素记账)。
  useEffect(() => {
    if (!canWorker) return
    const c = canvasRef.current
    const w = workerRef.current
    if (c && w && transferredRef.current !== c) {
      try {
        const off = (c as unknown as { transferControlToOffscreen(): OffscreenCanvas }).transferControlToOffscreen()
        w.postMessage({ type: 'canvas', canvas: off }, [off as unknown as Transferable])
        transferredRef.current = c
      } catch (error) {
        setHint('视频画布初始化失败，请重新打开设备画面：' + String(error))
      }
    }
  })

  // ============ 主线程回退路径(原逻辑,仅在 !canWorker 时用) ============
  const dec = useRef<VideoDecoder | null>(null)
  const sps = useRef<Uint8Array | null>(null)
  const pps = useRef<Uint8Array | null>(null)
  const ready = useRef(false)
  const initing = useRef(false)
  const needKey = useRef(true)
  const pendingKey = useRef<Uint8Array | null>(null)
  const ts = useRef(0)
  const err = useRef(false)

  const initDecoder = useCallback(async () => {
    if (initing.current || ready.current) return
    const s = sps.current
    if (!s) return
    initing.current = true
    const codec = `avc1.${hex(s[1])}${hex(s[2])}${hex(s[3])}`
    const base: VideoDecoderConfig = { codec, optimizeForLatency: true }
    const candidates: VideoDecoderConfig[] = [
      { ...base, hardwareAcceleration: 'prefer-hardware' },
      { ...base },
      { ...base, hardwareAcceleration: 'prefer-software' },
    ]
    let chosen: VideoDecoderConfig | null = null
    for (const cfg of candidates) {
      try {
        const r = await (VideoDecoder as any).isConfigSupported(cfg)
        if (r && r.supported) { chosen = r.config || cfg; break }
      } catch { /* 试下一个 */ }
    }
    if (!chosen) {
      initing.current = false; err.current = true
      setHint('此设备视频编码不受支持(' + codec + '):硬/软解都不行,建议降编码或换机型')
      return
    }
    try {
      const d = new VideoDecoder({
        output: (f) => {
          const canvas = canvasRef.current
          if (canvas) {
            if (canvas.width !== f.displayWidth || canvas.height !== f.displayHeight) {
              canvas.width = f.displayWidth
              canvas.height = f.displayHeight
              setFrame({ w: f.displayWidth, h: f.displayHeight })
            }
            canvas.getContext('2d')!.drawImage(f, 0, 0)
          }
          f.close()
          setHint('')
        },
        error: (e) => { err.current = true; setHint('解码错误: ' + e.message) },
      })
      d.configure(chosen)
      dec.current = d
      ready.current = true
      needKey.current = true
      if (pendingKey.current) {
        try {
          d.decode(new EncodedVideoChunk({ type: 'key', timestamp: ts.current++ * 33333, data: pendingKey.current }))
          needKey.current = false
        } catch { /* ignore */ }
        pendingKey.current = null
      }
    } catch (e: any) { err.current = true; setHint('初始化解码器失败(' + codec + '): ' + e.message) }
    finally { initing.current = false }
  }, [canvasRef])

  const feedMain = useCallback((data: Uint8Array) => {
    if (!hasWebCodecs) { setHint(noCodecMsg()); return }
    if (err.current) return
    for (const nal of parseNALs(data)) {
      const t = nal[0] & 0x1f
      if (t === 7) sps.current = nal
      else if (t === 8) pps.current = nal
      else if (t === 5 || t === 1) {
        if (!ready.current) {
          if (t === 5 && sps.current && pps.current) {
            pendingKey.current = annexb([sps.current, pps.current, nal])
            initDecoder()
          }
          continue
        }
        const key = t === 5
        if (needKey.current && !key) continue
        if (!key && dec.current && dec.current.decodeQueueSize > 4) continue // 落后丢非关键帧
        const d = key && sps.current && pps.current ? annexb([sps.current, pps.current, nal]) : annexb([nal])
        try {
          dec.current!.decode(new EncodedVideoChunk({ type: key ? 'key' : 'delta', timestamp: ts.current++ * 33333, data: d }))
          if (key) needKey.current = false
        } catch (e: any) { setHint('解码异常: ' + e.message) }
      }
    }
  }, [initDecoder])

  // ============ 对外统一接口(按能力分派) ============
  const feed = useCallback((data: Uint8Array) => {
    if (canWorker) {
      const w = workerRef.current
      if (!w) return
      // 拷一份成独立 ArrayBuffer 再转移(零拷贝过 worker);data 可能是别处 buffer 的子视图。
      const buf = data.slice().buffer
      w.postMessage({ type: 'feed', data: buf }, [buf])
    } else {
      feedMain(data)
    }
  }, [feedMain])

  const reset = useCallback(() => {
    if (canWorker) {
      workerRef.current?.postMessage({ type: 'reset' })
    } else {
      try { if (dec.current && dec.current.state !== 'closed') dec.current.close() } catch { /* ignore */ }
      dec.current = null; sps.current = null; pps.current = null; ready.current = false
      initing.current = false; needKey.current = true; pendingKey.current = null; ts.current = 0; err.current = false
    }
    setHint(hasWebCodecs ? '连接视频…' : noCodecMsg())
    setFrame(null)
    setStat(null)
  }, [])

  // workerRef 暴露给 useWebRTC:让它把 RTCRtpScriptTransform 设到这个 worker,
  // WebRTC 编码帧直接在 worker 里到达并解码,取帧不经主线程。
  return { feed, reset, hint, frame, stat, workerRef }
}
