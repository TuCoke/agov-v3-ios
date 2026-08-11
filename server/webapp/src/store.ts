import { create } from 'zustand'
import type { Conn, DeviceInfo, LogEntry, Settings } from './types'

const SETTINGS_KEY = 'autogov.settings'
function loadSettings(): Settings {
  try {
    return { frpcUrl: '', token: '', serverUrl: '', ...JSON.parse(localStorage.getItem(SETTINGS_KEY) || '{}') }
  } catch {
    return { frpcUrl: '', token: '', serverUrl: '' }
  }
}

// 是否运行在 Tauri 壳里(桌面/手机客户端);浏览器里则为 false。
function inTauri(): boolean {
  if (typeof window === 'undefined') return false
  // Tauri v2 安卓 webview 未必注入 __TAURI__/__TAURI_INTERNALS__(或时机晚),
  // 但 host 恒为 tauri.localhost —— 用它兜底判定。
  return '__TAURI_INTERNALS__' in window || '__TAURI__' in window || location.hostname === 'tauri.localhost'
}

// serverBase 算出要连的 WS 基址:
//  - 设置里填了 serverUrl → 用它(允许 "ip:port" / "ws://.." / "wss://..");
//  - 否则 Tauri 客户端 → 默认连本机 sidecar 127.0.0.1:9091;
//  - 否则浏览器(被 Go server 托管的页面)→ 当前 host(行为不变)。
function serverBase(settings: Settings): string {
  const cfg = (settings.serverUrl || '').trim().replace(/\/+$/, '')
  if (cfg) return /^wss?:\/\//i.test(cfg) ? cfg : `${wsProto}://${cfg}`
  // 手机版默认走 127.0.0.1 —— 配合 adb reverse tcp:9091 隧道(和 agent 一样),USB 连着即可,不受网段影响。
  // 若走 WiFi 直连(手机与 PC 同网段),在【设置】里把服务端改成 PC 的 LAN IP。
  if (inTauri()) return 'ws://127.0.0.1:9091'
  return `${wsProto}://${location.host}`
}

// 全局状态 + WebSocket 连接。WS 单例在模块作用域,消息回来后 set() 进 store。
// 二进制帧: [type:1][idLen:1][deviceId][payload];type 0x00=视频 0x01=缩略图。

const wsProto = location.protocol === 'https:' ? 'wss' : 'ws'
const LOG_MAX = 800

let ws: WebSocket | null = null
let bytesAcc = 0
let lastBytes = 0
let videoSink: ((d: Uint8Array) => void) | null = null

export type View = 'devices' | 'scripts' | 'content' | 'tasks'

// 任务(编排)状态 —— 服务端 type=tasks 推送。
// 没有单独的任务页:任务就长在设备页上,每台设备卡片直接显示它当前在跑什么。
export type TaskState = 'pending' | 'running' | 'ok' | 'fail' | 'paused'
export interface DevTask {
  deviceId: string
  name: string
  state: TaskState
  content: string
  tries: number
  err?: string
  step?: number
  steps?: number
}
export interface Job {
  id: string
  flow: string
  varName: string
  created: number
  state: 'running' | 'done' | 'stopped'
  tasks: DevTask[]
}

interface Store {
  conn: Conn
  view: View
  // 素材库当前选中的平台;null = 全部平台。素材本身平台无关,这只是筛选维度。
  matPlatform: string | null
  devices: DeviceInfo[]
  selected: Set<string>
  filter: string
  logs: LogEntry[]
  devLogs: LogEntry[] // 当前打开设备的本机日志
  thumbs: Record<string, string> // id -> objectURL
  traffic: string
  openId: string | null
  syncKM: boolean // 键鼠同步:操控当前设备时,同步给所有已选设备
  settings: Settings
  settingsOpen: boolean
  kernelOpen: boolean // 内核更新面板
  shellOpen: boolean  // 远程执行面板
  jobs: Job[] // 任务编排快照(新→旧)

  setView: (v: View) => void
  setMatPlatform: (p: string | null) => void
  connect: () => void
  reconnect: () => void
  setSyncKM: (v: boolean) => void
  setSettings: (s: Partial<Settings>) => void
  setKernelOpen: (v: boolean) => void
  setShellOpen: (v: boolean) => void
  setSettingsOpen: (v: boolean) => void
  send: (o: unknown) => void
  setFilter: (s: string) => void
  toggleSel: (id: string, on: boolean) => void
  selectAll: (on: boolean) => void
  clearLogs: () => void
  openDetail: (id: string | null) => void
  setVideoSink: (fn: ((d: Uint8Array) => void) | null) => void
}

function pushLog(arr: LogEntry[], e: LogEntry): LogEntry[] {
  const a = arr.concat(e)
  return a.length > LOG_MAX ? a.slice(a.length - LOG_MAX) : a
}

export const useStore = create<Store>((set, get) => ({
  conn: 'connecting',
  view: 'devices',
  matPlatform: null,
  devices: [],
  selected: new Set(),
  filter: '',
  logs: [],
  devLogs: [],
  thumbs: {},
  traffic: '0.0 KB/s',
  openId: null,
  syncKM: false,
  settings: loadSettings(),
  settingsOpen: false,
  kernelOpen: false,
  shellOpen: false,
  jobs: [],

  setView: (v) => set({ view: v }),
  setMatPlatform: (p) => set({ matPlatform: p, view: 'content' }),
  setSyncKM: (v) => set({ syncKM: v }),
  // 改了 token 等要重连:关掉当前 WS,onclose 会用新设置自动重连。
  reconnect: () => {
    if (ws) ws.close()
  },
  setSettings: (s) =>
    set((st) => {
      const settings = { ...st.settings, ...s }
      try {
        localStorage.setItem(SETTINGS_KEY, JSON.stringify(settings))
      } catch {
        /* ignore */
      }
      return { settings }
    }),
  setSettingsOpen: (v) => set({ settingsOpen: v }),
  setKernelOpen: (v) => set({ kernelOpen: v }),
  setShellOpen: (v) => set({ shellOpen: v }),

  connect: () => {
    if (ws) return
    set({ conn: 'connecting' })
    const tok = get().settings.token
    const q = tok ? `?token=${encodeURIComponent(tok)}` : ''
    ws = new WebSocket(`${serverBase(get().settings)}/client${q}`)
    ws.binaryType = 'arraybuffer'
    ws.onopen = () => set({ conn: 'open' })
    ws.onclose = () => {
      set({ conn: 'closed' })
      ws = null
      setTimeout(() => get().connect(), 1500) // 自动重连
    }
    ws.onmessage = (ev) => {
      if (typeof ev.data === 'string') {
        bytesAcc += ev.data.length
        handleJSON(JSON.parse(ev.data), set, get)
      } else {
        bytesAcc += (ev.data as ArrayBuffer).byteLength
        handleBinary(new Uint8Array(ev.data as ArrayBuffer), get, set)
      }
    }
    setInterval(() => {
      const kbps = (bytesAcc - lastBytes) / 1024
      lastBytes = bytesAcc
      set({ traffic: kbps > 1024 ? (kbps / 1024).toFixed(2) + ' MB/s' : kbps.toFixed(1) + ' KB/s' })
    }, 1000)
  },

  send: (o) => {
    if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(o))
  },
  setFilter: (s) => set({ filter: s }),
  toggleSel: (id, on) =>
    set((st) => {
      const n = new Set(st.selected)
      on ? n.add(id) : n.delete(id)
      return { selected: n }
    }),
  selectAll: (on) =>
    set((st) => ({ selected: on ? new Set(visibleOf(st.devices, st.filter).map((d) => d.id)) : new Set() })),
  clearLogs: () => set({ logs: [] }),
  openDetail: (id) => {
    const prev = get().openId
    if (prev && prev !== id) get().send({ type: 'unsubscribe', deviceId: prev })
    set({ openId: id, devLogs: [] })
    if (id) get().send({ type: 'subscribe', deviceId: id })
  },
  setVideoSink: (fn) => {
    videoSink = fn
  },
}))

// connMeta 把连接类型码翻成徽章展示信息(class/短标签/悬浮说明)。
export function connMeta(c?: string): { cls: string; label: string; title: string } {
  switch (c) {
    case 'adb':
      return { cls: 'adb', label: 'ADB', title: 'adb reverse 隧道(USB/本机转发,服务端呈现为回环地址)' }
    case 'lan':
      return { cls: 'lan', label: '局域网', title: 'WiFi 直连:设备连的是 PC 的局域网 IP' }
    case 'wan':
      return { cls: 'wan', label: '公网', title: '公网来源(如 frp 穿透后的连接)' }
    default:
      return { cls: 'q', label: '未知', title: '连接方式未知' }
  }
}

export function visibleOf(devices: DeviceInfo[], filter: string): DeviceInfo[] {
  const f = filter.trim().toLowerCase()
  return f ? devices.filter((d) => (d.name || d.id).toLowerCase().includes(f)) : devices
}

// targets 操控目标:键鼠同步开且有选中 → 当前设备 + 所有已选;否则仅当前设备。
export function targets(): string[] {
  const st = useStore.getState()
  if (st.syncKM && st.selected.size) {
    return [...new Set([st.openId, ...st.selected])].filter(Boolean) as string[]
  }
  return st.openId ? [st.openId] : []
}

function handleJSON(m: any, set: any, get: any) {
  switch (m.type) {
    case 'devices':
      set({ devices: m.devices || [] })
      break
    case 'tasks':
      set({ jobs: Array.isArray(m.jobs) ? m.jobs : [] })
      break
    case 'log':
      if (!m.log) return
      set((st: Store) => {
        const logs = pushLog(st.logs, m.log)
        const devLogs = st.openId && m.log.deviceId === st.openId ? pushLog(st.devLogs, m.log) : st.devLogs
        return { logs, devLogs }
      })
      break
    case 'logs':
      set((st: Store) => ({ logs: (m.logs || []).reduce((a: LogEntry[], e: LogEntry) => pushLog(a, e), st.logs) }))
      break
    default:
      // task_result / brain_result / yolo_result / findtap_result / brain_state 等
      // 交给详情组件通过 msgBus 消费(见下)。
      msgBus.forEach((fn) => fn(m))
  }
}

function handleBinary(bytes: Uint8Array, get: any, set: any) {
  if (bytes.length < 2) return
  const type = bytes[0]
  const idLen = bytes[1]
  const id = new TextDecoder().decode(bytes.subarray(2, 2 + idLen))
  const payload = bytes.subarray(2 + idLen)
  if (type === 0x01) {
    const url = URL.createObjectURL(new Blob([payload as BlobPart]))
    set((st: Store) => {
      const old = st.thumbs[id]
      if (old) URL.revokeObjectURL(old)
      return { thumbs: { ...st.thumbs, [id]: url } }
    })
  } else if (type === 0x00) {
    if (id === (get() as Store).openId && videoSink) videoSink(payload)
  }
}

// 轻量消息总线:详情面板订阅它拿 task_result/brain_result/yolo_result 等。
type MsgFn = (m: any) => void
const msgBus = new Set<MsgFn>()
export function onServerMsg(fn: MsgFn): () => void {
  msgBus.add(fn)
  return () => msgBus.delete(fn)
}

// taskOf 取某台设备当前(最近一次)的任务。
// jobs 服务端按新→旧排,取第一个命中的即为该设备最新状态。
export function taskOf(jobs: Job[], deviceId: string): { job: Job; task: DevTask } | null {
  for (const j of jobs) {
    for (const t of j.tasks || []) {
      if (t.deviceId === deviceId) return { job: j, task: t }
    }
  }
  return null
}

// 任务状态 → 展示用文案/样式类(设备卡片角标与设备墙共用同一套配色)
export const TASK_META: Record<TaskState, { label: string; cls: string }> = {
  pending: { label: '排队', cls: 'tw-pending' },
  running: { label: '执行中', cls: 'tw-running' },
  ok: { label: '完成', cls: 'tw-ok' },
  fail: { label: '失败', cls: 'tw-fail' },
  paused: { label: '已接管', cls: 'tw-paused' },
}
