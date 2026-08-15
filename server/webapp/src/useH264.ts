import { useCallback, useRef, useState } from 'react'

// H.264(AnnexB)→ WebCodecs VideoDecoder → 画到 canvas。移植自 legacy 的 feedVideo。
// 注意:WebCodecs 需安全上下文(localhost / HTTPS),局域网 HTTP 下 VideoDecoder 不存在。

export const hasWebCodecs = typeof (window as any).VideoDecoder !== 'undefined'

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

export function useH264(canvasRef: React.RefObject<HTMLCanvasElement>) {
  const dec = useRef<VideoDecoder | null>(null)
  const sps = useRef<Uint8Array | null>(null)
  const pps = useRef<Uint8Array | null>(null)
  const ready = useRef(false)
  const initing = useRef(false)
  const needKey = useRef(true) // configure/flush 后,第一帧必须是关键帧;喂进关键帧前 delta 全跳过
  const pendingKey = useRef<Uint8Array | null>(null) // 触发异步init的那个关键帧,缓存着等init完成后立刻解(否则静止画面等不到下个IDR会黑屏)
  const ts = useRef(0)
  const err = useRef(false)
  const [hint, setHint] = useState(hasWebCodecs ? '连接视频…' : noCodecMsg())
  // frame 当前视频帧的尺寸(= 设备当前朝向下的画面尺寸,横屏时宽>高)。
  // 给调用方判断朝向用 —— 竖窗口里放横画面只能占两成高度,得把容器转过来。
  const [frame, setFrame] = useState<{ w: number; h: number } | null>(null)

  const reset = useCallback(() => {
    try { if (dec.current && dec.current.state !== 'closed') dec.current.close() } catch { /* ignore */ }
    dec.current = null; sps.current = null; pps.current = null; ready.current = false; initing.current = false; needKey.current = true; pendingKey.current = null; ts.current = 0; err.current = false
    setHint(hasWebCodecs ? '连接视频…' : noCodecMsg())
  }, [])

  // 异步初始化:先用 isConfigSupported 探测,按 硬解→自动→软解 依次找到受支持的配置再 configure。
  // (不同机型/WebView 的硬件解码器对 H.264 profile/level 支持不同;MI 5X 等 High profile 常需退软解。)
  const initDecoder = useCallback(async () => {
    if (initing.current || ready.current) return
    const s = sps.current
    if (!s) return
    initing.current = true
    const codec = `avc1.${hex(s[1])}${hex(s[2])}${hex(s[3])}`
    const base: VideoDecoderConfig = { codec, optimizeForLatency: true }
    const candidates: VideoDecoderConfig[] = [
      { ...base, hardwareAcceleration: 'prefer-hardware' },
      { ...base }, // 不指定,交给浏览器自选(通常能软解兜底)
      { ...base, hardwareAcceleration: 'prefer-software' },
    ]
    let chosen: VideoDecoderConfig | null = null
    for (const cfg of candidates) {
      try {
        const r = await (VideoDecoder as any).isConfigSupported(cfg)
        if (r && r.supported) { chosen = r.config || cfg; break }
      } catch { /* 试下一个候选 */ }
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
            // 宽高【都要】比。编码宽度恒定 720(VideoWidth,按比例缩的是高),
            // 于是竖屏 720×1600 和横屏 720×324 的宽度一模一样 —— 只比宽度的话,
            // 横竖切换时这个条件永远为假,canvas 尺寸从不更新:1600 高的竖帧被画进
            // 还停留在 324 高的 canvas 里,drawImage 只画得下最上面那 324 行,
            // 表现就是"转回竖屏后画面被拦腰截断、放大错位"。
            if (canvas.width !== f.displayWidth || canvas.height !== f.displayHeight) {
              canvas.width = f.displayWidth
              canvas.height = f.displayHeight
              // 把帧尺寸透出去:外面要靠它判断"画面是横的还是竖的"。
              // 这个信息本来只活在这个回调里,而画面朝向决定了容器该不该转横。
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
      needKey.current = true // 刚 configure,必须先喂关键帧
      // 立刻解掉触发 init 的那个关键帧(缓存着),不等下一个 IDR —— 静止画面也能立刻出图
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

  const feed = useCallback((data: Uint8Array) => {
    if (!hasWebCodecs) { setHint(noCodecMsg()); return }
    if (err.current) return
    for (const nal of parseNALs(data)) {
      const t = nal[0] & 0x1f
      if (t === 7) sps.current = nal
      else if (t === 8) pps.current = nal
      else if (t === 5 || t === 1) {
        if (!ready.current) {
          // 还没就绪:遇到关键帧就缓存它 + 启动异步 init(init 完成后会立刻解这帧);delta 直接跳过
          if (t === 5 && sps.current && pps.current) {
            pendingKey.current = annexb([sps.current, pps.current, nal])
            initDecoder()
          }
          continue
        }
        const key = t === 5
        if (needKey.current && !key) continue // configure 后必须先来关键帧,delta 全跳过
        const d = key && sps.current && pps.current ? annexb([sps.current, pps.current, nal]) : annexb([nal])
        try {
          dec.current!.decode(new EncodedVideoChunk({ type: key ? 'key' : 'delta', timestamp: ts.current++ * 33333, data: d }))
          if (key) needKey.current = false // 已喂进关键帧,之后可收 delta
        }
        catch (e: any) { setHint('解码异常: ' + e.message) }
      }
    }
  }, [initDecoder])

  return { feed, reset, hint, frame }
}
