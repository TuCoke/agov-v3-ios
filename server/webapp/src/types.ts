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
