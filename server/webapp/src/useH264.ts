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
  const ts = useRef(0)
  const err = useRef(false)
  const [hint, setHint] = useState(hasWebCodecs ? '连接视频…' : noCodecMsg())

  const reset = useCallback(() => {
    try { if (dec.current && dec.current.state !== 'closed') dec.current.close() } catch { /* ignore */ }
    dec.current = null; sps.current = null; pps.current = null; ready.current = false; ts.current = 0; err.current = false
    setHint(hasWebCodecs ? '连接视频…' : noCodecMsg())
  }, [])

  const initDecoder = useCallback(() => {
    const s = sps.current
    if (!s) return
    const codec = `avc1.${hex(s[1])}${hex(s[2])}${hex(s[3])}`
    try {
      const d = new VideoDecoder({
        output: (f) => {
          const canvas = canvasRef.current
          if (canvas) {
            if (canvas.width !== f.displayWidth) { canvas.width = f.displayWidth; canvas.height = f.displayHeight }
            canvas.getContext('2d')!.drawImage(f, 0, 0)
          }
          f.close()
          setHint('')
        },
        error: (e) => { err.current = true; setHint('解码错误: ' + e.message) },
      })
      d.configure({ codec, optimizeForLatency: true, hardwareAcceleration: 'prefer-hardware' } as VideoDecoderConfig)
      dec.current = d
      ready.current = true
    } catch (e: any) { err.current = true; setHint('初始化解码器失败(' + codec + '): ' + e.message) }
  }, [canvasRef])

  const feed = useCallback((data: Uint8Array) => {
    if (!hasWebCodecs) { setHint(noCodecMsg()); return }
    if (err.current) return
    for (const nal of parseNALs(data)) {
      const t = nal[0] & 0x1f
      if (t === 7) sps.current = nal
      else if (t === 8) pps.current = nal
      else if (t === 5 || t === 1) {
        if (!ready.current) { if (t === 5 && sps.current && pps.current) initDecoder(); else continue }
        if (!ready.current) continue
        const key = t === 5
        const d = key && sps.current && pps.current ? annexb([sps.current, pps.current, nal]) : annexb([nal])
        try { dec.current!.decode(new EncodedVideoChunk({ type: key ? 'key' : 'delta', timestamp: ts.current++ * 33333, data: d })) }
        catch (e: any) { setHint('解码异常: ' + e.message) }
      }
    }
  }, [initDecoder])

  return { feed, reset, hint }
}
