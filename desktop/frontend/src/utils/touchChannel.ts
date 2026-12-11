// Persistent binary WebSocket touch channel (16-byte fixed frames, <20ms scrcpy-level feel).
// 持久化二进制 WebSocket 触控通道：定长 16 字节帧，替代每次点击发 HTTP POST，实现 <20ms scrcpy 级跟手体验。

export const TOUCH_DOWN = 1
export const TOUCH_MOVE = 2
export const TOUCH_UP = 3
export const TOUCH_TAP = 4
export const TOUCH_KEY = 5
export const TOUCH_SCROLL = 6

const KEY_CODE_MAP: Record<string, number> = {
  home: 3,
  back: 4,
  vol_up: 24,
  vol_down: 25,
  power: 26,
  enter: 66,
  del: 67,
  backspace: 67,
  recent: 187,
  app_switch: 187,
}

export class TouchChannel {
  private ws: WebSocket | null = null
  private deviceId: string
  private displayId: number
  private targets: string[]
  private closed = false
  private reconnectTimer: number | null = null
  private reconnectAttempt = 0
  private lastMoveSentAt = 0
  private pendingMove: { x: number; y: number; finger: number } | null = null
  private moveTimer: number | null = null
  // Reusable 16-byte packet buffer (zero per-event GC allocations) / 复用 16 字节缓冲区，避免高频拖拽产生 GC
  private pktBuf = new ArrayBuffer(16)
  private pktView = new DataView(this.pktBuf)

  constructor(deviceId: string, displayId = 0, targets?: string[]) {
    this.deviceId = deviceId
    this.displayId = displayId
    this.targets = targets && targets.length > 0 ? [...targets] : [deviceId]
    this.connect()
  }

  setDisplayId(displayId: number) {
    this.displayId = displayId
  }

  setTargets(targets: string[]) {
    const next = targets.length > 0 ? targets : [this.deviceId]
    if (next.length === this.targets.length && next.every((v, i) => v === this.targets[i])) {
      return
    }
    this.targets = [...next]
    this.sendTargets()
  }

  get ready(): boolean {
    return this.ws !== null && this.ws.readyState === WebSocket.OPEN
  }

  private connect() {
    if (this.closed) return
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${proto}//${window.location.host}/ws/input/${encodeURIComponent(this.deviceId)}`)
    ws.binaryType = 'arraybuffer'
    this.ws = ws

    ws.onopen = () => {
      this.reconnectAttempt = 0
      this.sendTargets()
    }

    ws.onclose = () => {
      if (this.ws === ws) this.ws = null
      if (!this.closed) {
        const delay = Math.min(5000, 400 * Math.pow(1.6, this.reconnectAttempt++))
        this.reconnectTimer = window.setTimeout(() => this.connect(), delay)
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

  private sendTargets() {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) return
    try {
      this.ws.send(JSON.stringify({ targets: this.targets }))
    } catch {
      // ignore
    }
  }

  private sendPacket(action: number, x: number, y: number, finger = 0, param1 = 0): boolean {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) return false
    const clampU16 = (v: number) => Math.max(0, Math.min(65535, Math.round(v * 65535)))
    this.pktView.setUint8(0, action)
    this.pktView.setUint8(1, finger & 0xff)
    this.pktView.setUint16(2, this.displayId & 0xffff, false)
    this.pktView.setUint16(4, clampU16(x), false)
    this.pktView.setUint16(6, clampU16(y), false)
    this.pktView.setUint32(8, param1 >>> 0, false)
    this.pktView.setUint32(12, Math.floor(performance.now()) >>> 0, false)
    try {
      this.ws.send(this.pktBuf)
      return true
    } catch {
      return false
    }
  }

  down(x: number, y: number, finger = 0): boolean {
    this.clearPendingMove()
    return this.sendPacket(TOUCH_DOWN, x, y, finger)
  }

  move(x: number, y: number, finger = 0): boolean {
    const now = performance.now()
    if (now - this.lastMoveSentAt >= 16) {
      this.lastMoveSentAt = now
      this.pendingMove = null
      return this.sendPacket(TOUCH_MOVE, x, y, finger)
    }
    this.pendingMove = { x, y, finger }
    if (this.moveTimer === null) {
      this.moveTimer = window.setTimeout(() => {
        this.moveTimer = null
        if (this.pendingMove) {
          const m = this.pendingMove
          this.pendingMove = null
          this.lastMoveSentAt = performance.now()
          this.sendPacket(TOUCH_MOVE, m.x, m.y, m.finger)
        }
      }, 16)
    }
    return this.ready
  }

  up(x: number, y: number, finger = 0): boolean {
    this.clearPendingMove()
    return this.sendPacket(TOUCH_UP, x, y, finger)
  }

  tap(x: number, y: number, finger = 0): boolean {
    return this.sendPacket(TOUCH_TAP, x, y, finger)
  }

  key(keyName: string): boolean {
    const code = KEY_CODE_MAP[keyName.toLowerCase()] ?? Number.parseInt(keyName, 10)
    if (!Number.isFinite(code) || code <= 0) return false
    return this.sendPacket(TOUCH_KEY, 0, 0, 0, code)
  }

  scroll(deltaY: number): boolean {
    return this.sendPacket(TOUCH_SCROLL, 0.5, 0.5, 0, Math.round(deltaY) | 0)
  }

  private clearPendingMove() {
    this.pendingMove = null
    if (this.moveTimer !== null) {
      window.clearTimeout(this.moveTimer)
      this.moveTimer = null
    }
  }

  close() {
    this.closed = true
    this.clearPendingMove()
    if (this.reconnectTimer !== null) {
      window.clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
    if (this.ws) {
      try {
        this.ws.close()
      } catch {
        // ignore
      }
      this.ws = null
    }
  }
}
