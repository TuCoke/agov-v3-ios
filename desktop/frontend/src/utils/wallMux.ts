// Single multiplexed WebSocket client for the Screen Wall with 150ms scroll debounce,
// 0ms LRU thumbnail cache, WebP support, and zero-CPU H.264 big-screen frame reuse.
// 屏幕墙单条多路复用 WebSocket 客户端：带 150ms 滚动防抖、0ms LRU 缩略图秒显、WebP 帧支持，
// 以及大屏 H.264 活跃时本地复用 WebP 缩略图（自动暂停手机端重复抓屏，0 额外 CPU/流量）。

export type WallImageMime = 'image/jpeg' | 'image/webp'
type WallFrameHandler = (payload: Uint8Array<ArrayBuffer>, mime: WallImageMime) => void

interface CachedThumb {
  payload: Uint8Array<ArrayBuffer>
  mime: WallImageMime
}

const MAX_LRU_THUMBS = 512
const SUBSCRIBE_DEBOUNCE_MS = 150
const FLAG_WEBP = 0x40

class WallMuxClient {
  private ws: WebSocket | null = null
  private listeners = new Map<string, Set<WallFrameHandler>>()
  private slotToKey = new Map<number, string>()
  private thumbLRU = new Map<string, CachedThumb>()
  // Keys actively taken over by an open H.264 ControlModal (ref-counted for multi-window safety).
  // 正在由大屏 H.264 接管并本地复用缩略图的设备键（引用计数支持多开窗口）。
  private reusedCounts = new Map<string, number>()
  private syncTimer: number | null = null
  private reconnectTimer: number | null = null
  private reconnectAttempt = 0

  /**
   * Subscribe a wall card ("deviceId:displayId") to the shared multiplexed WebSocket.
   * Immediately delivers the LRU cached frame (if present) in 0ms to eliminate scroll black flicker.
   * 订阅单张屏幕墙卡片（"deviceId:displayId"）；若本地 LRU 缓存命中则 0ms 立即回放，消除翻页黑屏。
   */
  subscribe(key: string, handler: WallFrameHandler): () => void {
    let set = this.listeners.get(key)
    if (!set) {
      set = new Set()
      this.listeners.set(key, set)
    }
    set.add(handler)

    // 0ms instant paint from LRU thumbnail cache / 从 LRU 缩略图缓存 0ms 秒显
    const cached = this.getThumb(key)
    if (cached) {
      handler(cached.payload, cached.mime)
    }

    this.ensureConnected()
    this.scheduleSync()

    return () => {
      const s = this.listeners.get(key)
      if (!s) return
      s.delete(handler)
      if (s.size === 0) {
        this.listeners.delete(key)
        this.scheduleSync()
      }
    }
  }

  /**
   * Mark a device display as actively driven by an open H.264 big-screen stream.
   * Server-side redundant wall screenshot polling is paused automatically until released.
   * 声明某设备屏幕正由大屏 H.264 流接管：自动通知服务端暂停该设备的屏幕墙抓屏，手机端 0 额外截屏 CPU。
   */
  acquireH264Reuse(key: string): () => void {
    const prev = this.reusedCounts.get(key) || 0
    this.reusedCounts.set(key, prev + 1)
    if (prev === 0) {
      // 用防抖调度而不是立即发送：避免控件反复 acquire/release 时产生订阅抖动
      // （历史上曾因每秒上千次 pause 切换导致服务端反复建流/拆流、界面卡死）。
      this.scheduleSync()
    }
    let released = false
    return () => {
      if (released) return
      released = true
      const cur = (this.reusedCounts.get(key) || 1) - 1
      if (cur <= 0) {
        this.reusedCounts.delete(key)
        this.scheduleSync()
      } else {
        this.reusedCounts.set(key, cur)
      }
    }
  }

  /**
   * Inject a locally transcoded WebP/JPEG thumbnail extracted from the active H.264 big-screen Worker.
   * 接收大屏 H.264 Worker 离线生成的 WebP 缩略图并直接分发给屏幕墙卡片与 LRU 缓存。
   */
  injectLocalFrame(key: string, payload: Uint8Array<ArrayBuffer>, mime: WallImageMime = 'image/webp') {
    this.putThumb(key, payload, mime)
    const handlers = this.listeners.get(key)
    if (!handlers || handlers.size === 0) return
    handlers.forEach((fn) => fn(payload, mime))
  }

  private getThumb(key: string): CachedThumb | undefined {
    const val = this.thumbLRU.get(key)
    if (!val) return undefined
    // Touch LRU order / 刷新 LRU 热度
    this.thumbLRU.delete(key)
    this.thumbLRU.set(key, val)
    return val
  }

  private putThumb(key: string, payload: Uint8Array<ArrayBuffer>, mime: WallImageMime) {
    if (this.thumbLRU.has(key)) {
      this.thumbLRU.delete(key)
    } else if (this.thumbLRU.size >= MAX_LRU_THUMBS) {
      const oldest = this.thumbLRU.keys().next().value
      if (oldest !== undefined) {
        this.thumbLRU.delete(oldest)
      }
    }
    this.thumbLRU.set(key, { payload, mime })
  }

  private ensureConnected() {
    if (this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) {
      return
    }
    if (this.listeners.size === 0) return

    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${proto}//${location.host}/ws/wall`)
    ws.binaryType = 'arraybuffer'
    this.ws = ws

    ws.onopen = () => {
      this.reconnectAttempt = 0
      this.slotToKey.clear()
      this.flushSubscriptions()
    }

    ws.onmessage = (ev) => {
      if (typeof ev.data === 'string') {
        try {
          const msg = JSON.parse(ev.data)
          if (msg.type === 'slots' && msg.map && typeof msg.map === 'object') {
            for (const [k, slot] of Object.entries(msg.map)) {
              this.slotToKey.set(Number(slot), k)
            }
          }
        } catch {
          // ignore malformed control message
        }
        return
      }

      const buf = ev.data as ArrayBuffer
      // Multiplexed header: [0..3] slotID (uint32 BE) + [4..15] 12B video header + image payload
      if (buf.byteLength < 17) return
      const view = new DataView(buf)
      const slotID = view.getUint32(0, false)
      const key = this.slotToKey.get(slotID)
      if (!key) return

      const flags = view.getUint8(4)
      const mime: WallImageMime = flags & FLAG_WEBP ? 'image/webp' : 'image/jpeg'

      // Copy payload into standalone ArrayBuffer slice so LRU cache does not pin larger buffers
      const payload = new Uint8Array(buf.slice(16)) as Uint8Array<ArrayBuffer>
      this.putThumb(key, payload, mime)

      const handlers = this.listeners.get(key)
      if (!handlers || handlers.size === 0) return
      handlers.forEach((fn) => fn(payload, mime))
    }

    ws.onclose = () => {
      if (this.ws === ws) {
        this.ws = null
      }
      if (this.listeners.size > 0) {
        const delay = Math.min(8000, 600 * Math.pow(1.6, this.reconnectAttempt++))
        if (this.reconnectTimer !== null) window.clearTimeout(this.reconnectTimer)
        this.reconnectTimer = window.setTimeout(() => {
          this.reconnectTimer = null
          this.ensureConnected()
        }, delay)
      }
    }

    ws.onerror = () => {
      try {
        ws.close()
      } catch {
        // ignore
      }
    }
  }

  private scheduleSync() {
    if (this.syncTimer !== null) {
      window.clearTimeout(this.syncTimer)
    }
    this.syncTimer = window.setTimeout(() => {
      this.syncTimer = null
      this.flushSubscriptions()
    }, SUBSCRIBE_DEBOUNCE_MS)
  }

  private flushSubscriptions() {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) return
    const keys = Array.from(this.listeners.keys())
    const pause = Array.from(this.reusedCounts.keys())
    try {
      this.ws.send(JSON.stringify({ subscribe: keys, pause }))
    } catch {
      // ignore
    }
    if (keys.length === 0) {
      // Keep connection idle-clean when no wall cards are mounted
      // 无可见屏幕墙卡片时主动清空订阅
      this.slotToKey.clear()
    }
  }
}

export const wallMux = new WallMuxClient()
