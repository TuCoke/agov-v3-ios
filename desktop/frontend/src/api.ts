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
  transport: 'usb' | 'lan' | 'relay' | 'ipv4' | 'ipv6' | 'frp' | 'cloud'
  endpoint: string
  model: string
  osVersion?: string
  alias?: string
  deviceNo?: number
  lanIp?: string
  bootScript?: string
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
  // FRP 穿透模式：xtcp（P2P 直连）/ stcp（服务器中继）
  transportMode?: string
  // 通道状态：ready / switching / reconnecting / offline
  transportState?: string
  // 输入通道是否就绪；false 时前端应显示"通道切换中"遮罩并暂停发送输入
  inputReady?: boolean
  // 端点版本号，端点切换后递增（用于日志定位）
  endpointEpoch?: number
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

export interface SavedCommand {
  id: string
  name: string
  command: string
  builtin?: boolean
  sortOrder: number
}

export interface AppPackage {
  packageName: string
  label: string
  system: boolean
}

export interface ScanDeviceResult {
  ip: string
  port: number
  platform: 'android' | 'ios' | 'adb'
  model: string
  online: boolean
}

export interface TrafficSnapshot {
  totalBps: number
  wallBps: number
  controlBps: number
  audioBps: number
  activeWall: number
  activeControl: number
  totalBytes: number
}

export interface GlobalSettings {
  theme: 'dark' | 'light'
  wallFps: number
  wallRes: number
  wallQuality: number
  controlFps: number
  controlRes: number
  controlBitrate: number
  controlHeight: number
  controlAutoTop: boolean
  controlRememberPos: boolean
  controlMultiOpen: boolean
  controlAudio: boolean
  syncOffsetPx: number
  syncDelayMinMs: number
  syncDelayMaxMs: number
  keepScreenOn: boolean
  uploadThreads: number
  screenshotDir: string
  screenshotPerDevice: boolean
  networkMode: 'usb' | 'lan' | 'ipv4' | 'ipv6' | 'frp' | 'cloud'
  showLanAddress: boolean
  shortcutPrev: string
  shortcutNext: string
  shortcutKeymap: string
}

export const DEFAULT_GLOBAL_SETTINGS: GlobalSettings = {
  theme: 'dark',
  wallFps: 4,
  wallRes: 240,
  wallQuality: 38,
  controlFps: 24,
  controlRes: 960,
  controlBitrate: 1500000,
  controlHeight: 740,
  controlAutoTop: false,
  controlRememberPos: true,
  controlMultiOpen: true,
  controlAudio: true,
  syncOffsetPx: 4,
  syncDelayMinMs: 20,
  syncDelayMaxMs: 120,
  keepScreenOn: true,
  uploadThreads: 4,
  screenshotDir: '',
  screenshotPerDevice: true,
  networkMode: 'lan',
  showLanAddress: false,
  shortcutPrev: '[',
  shortcutNext: ']',
  shortcutKeymap: 'F2',
}

export interface KeyMappingItem {
  id: string
  type: 'key' | 'stick'
  key: string
  x: number
  y: number
  radius?: number
  keys?: { up: string; down: string; left: string; right: string }
}

export interface KeyMappingProfile {
  id: string
  name: string
  items: KeyMappingItem[]
}

async function req<T>(url: string, init?: RequestInit): Promise<T> {
  // 统一超时：避免后端/FRP 通道卡住时前端 await 永远挂起（界面看起来"卡死"）。
  // 上传（FormData）放宽到 120s，普通接口 20s。
  const isForm = typeof FormData !== 'undefined' && init?.body instanceof FormData
  const timeoutMs = isForm ? 120_000 : 20_000
  const ctrl = new AbortController()
  const timer = window.setTimeout(() => ctrl.abort(), timeoutMs)
  try {
    const res = await fetch(url, { ...init, signal: ctrl.signal })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      throw new Error((data as { error?: string }).error || `HTTP ${res.status}`)
    }
    return data as T
  } catch (e) {
    // AbortError 转成可读错误，便于上层提示而不是静默卡住
    if ((e as Error).name === 'AbortError') {
      throw new Error(`请求超时（${Math.round(timeoutMs / 1000)}s）: ${url}`)
    }
    throw e
  } finally {
    window.clearTimeout(timer)
  }
}

export const api = {
  health: () => req<{ status: string; version: string; adbPath: string }>('/api/health'),
  groups: () => req<DeviceGroup[]>('/api/groups'),
  createGroup: (name: string, id?: string, sortOrder?: number) =>
    req<DeviceGroup>('/api/groups', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id, name, sortOrder }),
    }),
  deleteGroup: (id: string) => req<{ ok: boolean }>(`/api/groups/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  clearGroup: (id: string) => req<{ ok: boolean }>(`/api/groups/${encodeURIComponent(id)}/clear`, { method: 'POST' }),
  reorderGroups: (ids: string[]) =>
    req<{ ok: boolean }>('/api/groups/reorder', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids }),
    }),

  devices: () => req<Device[]>('/api/devices'),
  refreshDevices: () => req<Device[]>('/api/devices/refresh', { method: 'POST' }),
  addIOS: (host: string, token: string, alias: string) =>
    req<{ device: Device; warning?: string }>('/api/devices/ios', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ host, token, alias }),
    }),
  updateDevice: (
    id: string,
    body: { alias?: string; groupId?: string; deviceNo?: number; lanIp?: string; bootScript?: string },
  ) =>
    req<{ ok: boolean }>(`/api/devices/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    }),
  batchUpdateDevices: (
    items: {
      id: string
      update: { alias?: string; groupId?: string; deviceNo?: number; lanIp?: string; bootScript?: string }
    }[],
  ) =>
    req<{ errors: Record<string, string> }>('/api/devices/batch-update', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ items }),
    }),
  deleteDevice: (id: string) => req<{ ok: boolean }>(`/api/devices/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  distributeText: (items: { deviceId: string; text: string }[], mode: 'input' | 'file', savePath = '') =>
    req<{ errors: Record<string, string> }>('/api/devices/text-distribute', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ items, mode, savePath }),
    }),
  scanLAN: (startIp: string, endIp: string, port: number) =>
    req<ScanDeviceResult[]>('/api/devices/scan', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ startIp, endIp, port }),
    }),
  listDeviceApps: (deviceId: string, system = false) =>
    req<AppPackage[]>(`/api/devices/${encodeURIComponent(deviceId)}/apps?system=${system ? '1' : '0'}`),
  runAppAction: (deviceIds: string[], action: 'launch' | 'stop' | 'clear' | 'uninstall', packageName: string) =>
    req<{ results: Record<string, string> }>('/api/apps/action', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceIds, action, packageName }),
    }),
  listCommands: () => req<SavedCommand[]>('/api/commands'),
  saveCommand: (cmd: Partial<SavedCommand>) =>
    req<SavedCommand>('/api/commands', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(cmd),
    }),
  deleteCommand: (id: string) => req<{ ok: boolean }>(`/api/commands/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  runShellCommand: (deviceIds: string[], command: string) =>
    req<{ outputs: Record<string, string> }>('/api/commands/run', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceIds, command }),
    }),
  getConfigs: () => req<Record<string, string>>('/api/configs'),
  saveConfigs: (kv: Record<string, string>) =>
    req<{ ok: boolean }>('/api/configs', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(kv),
    }),

  syncInput: (deviceIds: string[], input: NormalizedInput) =>
    req<{ errors: Record<string, string> }>('/api/input/sync', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceIds, input }),
    }),
  // pinDevice：控屏期间锁定该设备的 FRP 隧道，防止被 LRU/空闲回收导致"操作中突然断链"。
  // 打开大屏操控/开启小屏触控时传 true，关闭窗口时传 false。
  pinDevice: (deviceId: string, pinned: boolean) =>
    req<{ ok: boolean; pinned: boolean }>(`/api/devices/${encodeURIComponent(deviceId)}/pin`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ pinned }),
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
  frpStatus: () =>
    req<{
      running: boolean
      mode: string
      frpsAddr?: string
      lastError?: string
      tunnels: { deviceId: string; name: string; platform: string; mode: string; localAddr: string }[]
    }>('/api/cloud/frp/status'),
  frpStart: (mode: 'host' | 'viewer') =>
    req('/api/cloud/frp/start', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mode }),
    }),
  frpStop: () => req('/api/cloud/frp/stop', { method: 'POST' }),
  applyNetworkMode: (mode: string, address?: string, platform?: string, name?: string) =>
    req<{ ok: boolean; mode: string; attached: number }>('/api/cloud/network/apply', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mode, address, platform, name }),
    }),
  bindDeviceCloud: (deviceId: string) =>
    req<{ ok: boolean; deviceId: string; serverUrl: string }>(
      `/api/devices/${encodeURIComponent(deviceId)}/bind-cloud`,
      { method: 'POST' },
    ),
}
