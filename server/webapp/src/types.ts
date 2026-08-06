// 与服务端 proto.go 对应的消息类型。

export interface DeviceInfo {
  id: string
  name: string
  model: string
  w: number
  h: number
  online: boolean
  battery: number
  fgApp: string
  androidVer?: string
  conn?: string // adb | lan | wan
  addr?: string // 远端地址 ip:port
  group?: string // 分组(设备档案)
  note?: string // 备注(设备档案)
}

export interface LogEntry {
  time: string
  level: string // info | ok | warn | err
  deviceId?: string
  text: string
}

// 服务端下发的 JSON 消息(按需取字段)。
export interface ServerMsg {
  type: string
  devices?: DeviceInfo[]
  log?: LogEntry
  logs?: LogEntry[]
  deviceId?: string
  ok?: boolean
  msg?: string
  x?: number
  y?: number
  label?: string
  score?: number
  boxes?: Box[]
  nodes?: unknown
}

export interface Box {
  x: number
  y: number
  w: number
  h: number
  label?: string
  score?: number
}

export type Conn = 'connecting' | 'open' | 'closed'
export type BrainState = 'idle' | 'running' | 'paused'

// 系统设置(存 localStorage)。frpcUrl=公网地址,配好后可把设备"切到公网";token=公网鉴权密钥。
export interface Settings {
  frpcUrl: string // 如 ws://VPS:9091/agent 或 wss://域名/agent
  token: string // 与服务端 AUTOGO_TOKEN 一致;连 /client 时带上
  serverUrl: string // 客户端(Tauri 桌面/手机)要连的服务端地址,如 127.0.0.1:9091 或 ws://VPS:9091;空=浏览器用当前 host、Tauri 用 127.0.0.1:9091
}
