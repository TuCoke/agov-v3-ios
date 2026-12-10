export interface DisplayInfo {
  displayId: number
  name: string
  width: number
  height: number
  virtual: boolean
  appBundle?: string
}

export interface Device {
  id: string
  platform: 'android' | 'ios'
  transport: 'usb' | 'lan' | 'relay'
  endpoint: string
  model: string
  osVersion?: string
  alias?: string
  groupId: string
  tags?: string[]
  online: boolean
  battery: number
  width: number
  height: number
  displays: DisplayInfo[]
  runningTaskId?: string
  runningScript?: string
  lastSeen: string
  lastError?: string
}

export interface DeviceGroup {
  id: string
  name: string
  sortOrder: number
}

export interface ScriptRecord {
  id: string
  name: string
  version: string
  description?: string
  platforms: string[]
  sha256: string
  sizeBytes: number
  paramsSchema?: Record<string, unknown>
  updatedAt: string
}

export interface TaskRun {
  id: string
  scriptId: string
  scriptName: string
  version: string
  deviceId: string
  displayId: number
  status: string
  exitCode: number
  error?: string
  startedAt: string
  endedAt?: string
}

export interface RecordedScript {
  id: string
  name: string
  steps: { delayMs: number; input: NormalizedInput }[]
  createdAt: string
}

export interface NormalizedInput {
  action: 'tap' | 'swipe' | 'key' | 'text'
  displayId: number
  x: number
  y: number
  x2?: number
  y2?: number
  durationMs?: number
  key?: string
  text?: string
  jitterMs?: number
  offsetPct?: number
}

export interface FileEntry {
  name: string
  path: string
  isDir: boolean
  size: number
}

export interface ProvisionOptions {
  stayAwake: boolean
  disableAnim: boolean
  enableWifiAdb: boolean
  lowBrightness: boolean
  muteMedia: boolean
}

export interface ProvisionResult {
  deviceId: string
  abi: string
  wifiIp?: string
  ok: boolean
  steps: { name: string; ok: boolean; detail: string }[]
}

export interface CloudConfig {
  serverUrl: string
  token?: string
  username?: string
  nodeName?: string
  plan?: string
  maxDevices?: number
  allowRelay?: boolean
  expiresAt?: string
  frpsAddr?: string
  frpTicket?: string
  relayMode?: string
}

export interface LogEntry {
  ts: string
  deviceId: string
  taskRunId?: string
  level: string
  message: string
}

async function req<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init)
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error((data as { error?: string }).error || `HTTP ${res.status}`)
  }
  return data as T
}

export const api = {
  health: () => req<{ status: string; version: string; adbPath: string }>('/api/health'),
  groups: () => req<DeviceGroup[]>('/api/groups'),
  createGroup: (name: string) =>
    req<DeviceGroup>('/api/groups', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name }),
    }),
  deleteGroup: (id: string) => req<{ ok: boolean }>(`/api/groups/${encodeURIComponent(id)}`, { method: 'DELETE' }),

  devices: () => req<Device[]>('/api/devices'),
  refreshDevices: () => req<Device[]>('/api/devices/refresh', { method: 'POST' }),
  addIOS: (host: string, token: string, alias: string) =>
    req<{ device: Device; warning?: string }>('/api/devices/ios', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ host, token, alias }),
    }),
  updateDevice: (id: string, body: { alias?: string; groupId?: string }) =>
    req<{ ok: boolean }>(`/api/devices/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    }),
  deleteDevice: (id: string) => req<{ ok: boolean }>(`/api/devices/${encodeURIComponent(id)}`, { method: 'DELETE' }),

  syncInput: (deviceIds: string[], input: NormalizedInput) =>
    req<{ errors: Record<string, string> }>('/api/input/sync', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceIds, input }),
    }),
  quickAction: (deviceIds: string[], action: string, params?: Record<string, unknown>) =>
    req<{ errors: Record<string, string> }>('/api/devices/quick-action', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceIds, action, params }),
    }),
  provision: (deviceIds: string[], options: ProvisionOptions) =>
    req<ProvisionResult[]>('/api/devices/provision', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceIds, options }),
    }),
  createVDisplay: (deviceId: string, appBundle = '') =>
    req<DisplayInfo>(`/api/devices/${encodeURIComponent(deviceId)}/vdisplay`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ width: 720, height: 1280, dpi: 320, appBundle }),
    }),
  destroyVDisplay: (deviceId: string, displayId: number) =>
    req<{ ok: boolean }>(`/api/devices/${encodeURIComponent(deviceId)}/vdisplay/${displayId}`, {
      method: 'DELETE',
    }),

  scripts: () => req<ScriptRecord[]>('/api/scripts'),
  uploadScript: async (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return req<ScriptRecord>('/api/scripts/upload', { method: 'POST', body: fd })
  },
  deleteScript: (id: string) => req<{ ok: boolean }>(`/api/scripts/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  runBatch: (scriptId: string, deviceIds: string[], globalParams: Record<string, unknown>) =>
    req<TaskRun[]>('/api/tasks/run', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ scriptId, deviceIds, displayId: 0, globalParams }),
    }),
  stopDevices: (deviceIds: string[]) =>
    req<{ ok: boolean }>('/api/tasks/stop', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceIds }),
    }),
  tasks: () => req<TaskRun[]>('/api/tasks'),

  recorder: () => req<{ status: { recording: boolean; deviceId: string; stepCount: number }; scripts: RecordedScript[] }>('/api/recorder'),
  startRecorder: (deviceId: string) =>
    req<{ recording: boolean; deviceId: string; stepCount: number }>('/api/recorder/start', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceId }),
    }),
  stopRecorder: (name: string) =>
    req<RecordedScript>('/api/recorder/stop', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name }),
    }),
  replayRecorder: (recordId: string, deviceIds: string[], jitterMs: number) =>
    req<{ ok: boolean }>('/api/recorder/replay', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ recordId, deviceIds, jitterMs }),
    }),
  deleteRecorder: (id: string) => req<{ ok: boolean }>(`/api/recorder/${encodeURIComponent(id)}`, { method: 'DELETE' }),

  listLocalFiles: (dir: string) => req<FileEntry[]>(`/api/files/local?dir=${encodeURIComponent(dir)}`),
  listDeviceFiles: (deviceId: string, dir: string) =>
    req<FileEntry[]>(`/api/files/device/${encodeURIComponent(deviceId)}?dir=${encodeURIComponent(dir)}`),
  pushFiles: (items: { deviceId: string; localPath: string; remotePath: string }[]) =>
    req<{ errors: Record<string, string> }>('/api/files/push', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ items }),
    }),

  logs: (deviceId = '') => req<LogEntry[]>(`/api/logs?deviceId=${encodeURIComponent(deviceId)}&limit=300`),
  clearLogs: () => req<{ ok: boolean }>('/api/logs', { method: 'DELETE' }),

  cloudConfig: () => req<CloudConfig>('/api/cloud/config'),
  cloudLogin: (serverUrl: string, username: string, password: string) =>
    req<CloudConfig>('/api/cloud/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ serverUrl, username, password }),
    }),
  cloudLogout: () => req<CloudConfig>('/api/cloud/logout', { method: 'POST' }),
  cloudRedeem: (code: string) =>
    req<CloudConfig>('/api/cloud/redeem', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ code }),
    }),
  cloudRelayTicket: () => req<CloudConfig>('/api/cloud/relay-ticket', { method: 'POST' }),
  cloudSettings: (serverUrl: string, nodeName: string, relayMode: string) =>
    req<CloudConfig>('/api/cloud/settings', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ serverUrl, nodeName, relayMode }),
    }),
}
