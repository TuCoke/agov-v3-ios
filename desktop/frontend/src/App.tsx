import React, { useEffect, useMemo, useState } from 'react'
import {
  api,
  CloudConfig,
  DEFAULT_GLOBAL_SETTINGS,
  Device,
  DeviceGroup,
  GlobalSettings,
  ProvisionOptions,
  ProvisionResult,
  SavedCommand,
  ScriptRecord,
  TrafficSnapshot,
} from './api'
import VideoPlayer from './components/VideoPlayer'
import VirtualWallGrid from './components/VirtualWallGrid'
import { DeviceContextMenu, GroupContextMenu, UserMenuDropdown } from './components/ContextMenus'
import { BootScriptDialog, BulkDeviceNoDialog, BulkRemarkDialog, OfflineDevicesDialog } from './components/BulkDialogs'
import { ScriptConsoleDialog } from './components/ScriptConsoleDialog'
import { AppOpsDialog } from './components/AppOpsDialog'
import { FileManagerAndDistributeDialog, TextDistributeDialog } from './components/FileAndTextDialogs'
import { formatSpeed, GlobalSettingsDialog, NetworkSettingsDialog, ScanDevicesDialog, TrafficMonitorDialog } from './components/SettingsDialogs'
import { ControlModal, ControlWindowState } from './components/ControlModal'
import { installPerfWatch } from './utils/perfWatch'

type DialogKind =
  | null
  | 'scripts'
  | 'apps'
  | 'files'
  | 'text'
  | 'scan'
  | 'provision'
  | 'settings'
  | 'network'
  | 'cloud'
  | 'offline'
  | 'bulkNo'
  | 'bulkRemark'
  | 'bootScript'
  | 'traffic'

export default function App() {
  const [devices, setDevices] = useState<Device[]>([])
  const [groups, setGroups] = useState<DeviceGroup[]>([])
  const [scripts, setScripts] = useState<ScriptRecord[]>([])
  const [commands, setCommands] = useState<SavedCommand[]>([])
  const [cloud, setCloud] = useState<CloudConfig>({ serverUrl: 'http://127.0.0.1:18900' })
  const [settings, setSettings] = useState<GlobalSettings>(DEFAULT_GLOBAL_SETTINGS)
  const [traffic, setTraffic] = useState<TrafficSnapshot>({
    totalBps: 0,
    wallBps: 0,
    controlBps: 0,
    audioBps: 0,
    activeWall: 0,
    activeControl: 0,
    totalBytes: 0,
  })

  // Main layout state
  const [sideCollapsed, setSideCollapsed] = useState(false)
  const [sideTab, setSideTab] = useState<'all' | 'group'>('group')
  const [activeGroup, setActiveGroup] = useState<string>('all')
  const [search, setSearch] = useState('')
  const [selectedIds, setSelectedIds] = useState<string[]>([])
  const [syncEnabled, setSyncEnabled] = useState(false)
  const [smallTouch, setSmallTouch] = useState(false)
  const [wallLandscape, setWallLandscape] = useState(false)
  const [zoom, setZoom] = useState(80)
  const [highlightId, setHighlightId] = useState('')

  // Floating control windows (multi-open!)
  const [controlWins, setControlWins] = useState<ControlWindowState[]>([])

  // Active modals & context menus
  const [dialog, setDialog] = useState<DialogKind>(null)
  const [fileInitialDevId, setFileInitialDevId] = useState<string | undefined>(undefined)
  const [userMenuOpen, setUserMenuOpen] = useState(false)
  const [devCtx, setDevCtx] = useState<{ x: number; y: number; device: Device } | null>(null)
  const [grpCtx, setGrpCtx] = useState<{ x: number; y: number; group: DeviceGroup } | null>(null)
  const [toast, setToast] = useState('')

  // Provisioning & Cloud modal form states
  const [provOpts, setProvOpts] = useState<ProvisionOptions>({
    stayAwake: true,
    disableAnim: true,
    enableWifiAdb: false,
    lowBrightness: true,
    muteMedia: false,
  })
  const [provBusy, setProvBusy] = useState(false)
  const [provResults, setProvResults] = useState<ProvisionResult[]>([])
  const [cloudUrl, setCloudUrl] = useState('http://127.0.0.1:18900')
  const [cloudUser, setCloudUser] = useState('admin')
  const [cloudPass, setCloudPass] = useState('admin123')
  const [redeemCode, setRedeemCode] = useState('')

  const showToast = (msg: string) => {
    setToast(msg)
    window.setTimeout(() => setToast((cur) => (cur === msg ? '' : cur)), 3200)
  }

  const loadAll = async () => {
    try {
      const [devs, grps, scs, cmds, cld, cfgs] = await Promise.all([
        api.devices(),
        api.groups(),
        api.scripts(),
        api.listCommands().catch(() => []),
        api.cloudConfig().catch(() => ({ serverUrl: 'http://127.0.0.1:18900' })),
        api.getConfigs().catch(() => ({} as Record<string, string>)),
      ])
      setDevices(devs)
      setGroups(grps)
      setScripts(scs)
      setCommands(cmds)
      setCloud(cld)
      if (cld.serverUrl) setCloudUrl(cld.serverUrl)
      if (cfgs.globalSettings) {
        try {
          setSettings({ ...DEFAULT_GLOBAL_SETTINGS, ...JSON.parse(cfgs.globalSettings) })
        } catch {
          // ignore
        }
      }
    } catch {
      // ignore initial load error
    }
  }

  useEffect(() => {
    let ws: WebSocket | null = null
    let stopped = false
    let retry = 0
    let retryTimer: number | null = null

    const handleMessage = (ev: MessageEvent) => {
      try {
        const msg = JSON.parse(ev.data)
        if (msg.type === 'devices.updated' && Array.isArray(msg.payload)) {
          setDevices(msg.payload)
        } else if (msg.type === 'devices.delta' && msg.payload) {
          // Incremental delta merge (O(changed)) so multi-thousand device fleets never re-serialize/re-render full lists.
          // 设备状态增量 Delta 合并，避免数千台设备每次全量 JSON 覆盖导致界面卡顿。
          const delta = msg.payload as { added?: Device[]; updated?: Device[]; removed?: string[] }
          setDevices((prev) => {
            const map = new Map<string, Device>()
            for (const d of prev) map.set(d.id, d)
            if (Array.isArray(delta.removed)) {
              for (const id of delta.removed) map.delete(id)
            }
            if (Array.isArray(delta.added)) {
              for (const d of delta.added) map.set(d.id, d)
            }
            if (Array.isArray(delta.updated)) {
              for (const d of delta.updated) map.set(d.id, d)
            }
            return Array.from(map.values())
          })
        } else if (msg.type === 'traffic.tick' && msg.payload) {
          setTraffic(msg.payload)
        }
      } catch {
        // ignore
      }
    }

    const connect = () => {
      if (stopped) return
      const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      ws = new WebSocket(`${proto}//${window.location.host}/ws`)
      ws.onopen = () => {
        retry = 0
        // 断线重连成功后重新拉一次全量数据：断线期间的增量事件已经丢失，
        // 不重新同步会让界面一直停留在旧状态（表现为"卡住不动"）。
        void loadAll()
      }
      ws.onmessage = handleMessage
      ws.onclose = () => {
        if (stopped) return
        // 指数退避重连（1s→2s→4s→8s→10s 上限），避免后端重启后界面永远停在旧数据。
        const delay = Math.min(1000 * Math.pow(2, retry), 10_000)
        retry++
        retryTimer = window.setTimeout(connect, delay)
      }
      ws.onerror = () => {
        try {
          ws?.close()
        } catch {
          // ignore
        }
      }
    }

    loadAll()
    installPerfWatch()
    connect()
    return () => {
      stopped = true
      if (retryTimer !== null) window.clearTimeout(retryTimer)
      ws?.close()
    }
  }, [])

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', settings.theme)
  }, [settings.theme])

  const saveSettings = async (next: GlobalSettings) => {
    setSettings(next)
    await api.saveConfigs({ globalSettings: JSON.stringify(next) })
    showToast('设置已保存')
  }

  const visibleDevices = useMemo(() => {
    return devices.filter((d) => {
      if (sideTab === 'group' && activeGroup !== 'all' && d.groupId !== activeGroup) return false
      if (search.trim()) {
        const kw = search.trim().toLowerCase()
        const hit =
          d.id.toLowerCase().includes(kw) ||
          (d.alias || '').toLowerCase().includes(kw) ||
          (d.model || '').toLowerCase().includes(kw) ||
          String(d.deviceNo || '').includes(kw) ||
          (d.lanIp || '').includes(kw)
        if (!hit) return false
      }
      return true
    })
  }, [devices, sideTab, activeGroup, search])

  const targetDevices = useMemo(() => {
    if (selectedIds.length > 0) {
      return devices.filter((d) => selectedIds.includes(d.id))
    }
    return visibleDevices.filter((d) => d.online)
  }, [devices, selectedIds, visibleDevices])

  const onlineCount = devices.filter((d) => d.online).length
  const offlineCount = devices.length - onlineCount

  const toggleSelect = (id: string) => {
    setSelectedIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]))
  }

  const toggleSelectAll = () => {
    const ids = visibleDevices.map((d) => d.id)
    const allSelected = ids.length > 0 && ids.every((id) => selectedIds.includes(id))
    setSelectedIds(allSelected ? [] : ids)
  }

  const openControlWindow = (dev: Device) => {
    setControlWins((prev) => {
      if (prev.some((w) => w.deviceId === dev.id)) return prev
      const idx = prev.length
      const nextWin: ControlWindowState = {
        deviceId: dev.id,
        displayId: 0,
        x: Math.min(window.innerWidth - 420, 260 + idx * 36),
        y: Math.min(window.innerHeight - 600, 62 + idx * 24),
        pinned: settings.controlAutoTop,
        landscape: wallLandscape,
      }
      return settings.controlMultiOpen ? [...prev, nextWin] : [nextWin]
    })
    // 打开大屏时顺手刷新一次设备状态：
    // 防止页面长时间没有收到增量推送时，大屏误用旧的 inputReady=false（"通道切换中"遮罩残留）。
    void api.devices().then(setDevices).catch(() => {})
  }

  const batchOpenControl = () => {
    const list = targetDevices.filter((d) => d.online).slice(0, 6)
    list.forEach((d, idx) => {
      setControlWins((prev) => {
        if (prev.some((w) => w.deviceId === d.id)) return prev
        return [
          ...prev,
          {
            deviceId: d.id,
            displayId: 0,
            x: 120 + (idx % 3) * 390,
            y: 60 + Math.floor(idx / 3) * 40,
            pinned: settings.controlAutoTop,
            landscape: wallLandscape,
          },
        ]
      })
    })
  }

  const createGroup = async () => {
    const name = window.prompt('请输入新分组名称：')
    if (!name || !name.trim()) return
    await api.createGroup(name.trim())
    const grps = await api.groups()
    setGroups(grps)
    showToast(`已创建分组：${name.trim()}`)
  }

  const reorderGroup = async (groupId: string, dir: -1 | 1) => {
    const idx = groups.findIndex((g) => g.id === groupId)
    const targetIdx = idx + dir
    if (idx < 0 || targetIdx < 0 || targetIdx >= groups.length) return
    const next = [...groups]
    const [item] = next.splice(idx, 1)
    next.splice(targetIdx, 0, item)
    setGroups(next)
    await api.reorderGroups(next.map((g) => g.id))
  }

  const runProvision = async () => {
    const ids = targetDevices.map((d) => d.id)
    if (ids.length === 0) return showToast('请先连接或勾选至少一台设备')
    setProvBusy(true)
    setProvResults([])
    try {
      const res = await api.provision(ids, provOpts)
      setProvResults(res)
      const okCnt = res.filter((r) => r.ok).length
      showToast(`一键烧录完成：成功 ${okCnt}/${res.length} 台`)
      loadAll()
    } catch (e) {
      showToast((e as Error).message)
    } finally {
      setProvBusy(false)
    }
  }

  const cardWidth = Math.round((wallLandscape ? 320 : 196) * (zoom / 100))

  return (
    <div className="ailin-shell">
      {toast && <div className="toast-banner">{toast}</div>}

      <div className="ailin-body">
        {/* 1. Left Collapsible Group Sidebar */}
        <aside className={`ailin-side ${sideCollapsed ? 'collapsed' : ''}`}>
          <button
            className="side-collapse-btn"
            title={sideCollapsed ? '展开分组栏' : '折叠分组栏'}
            onClick={() => setSideCollapsed((v) => !v)}
          >
            {sideCollapsed ? '▸' : '◂'}
          </button>

          {!sideCollapsed && (
            <>
              <div className="side-seg">
                <button
                  className={sideTab === 'all' ? 'active' : ''}
                  onClick={() => {
                    setSideTab('all')
                    setActiveGroup('all')
                  }}
                >
                  全部 ({devices.length})
                </button>
                <button className={sideTab === 'group' ? 'active' : ''} onClick={() => setSideTab('group')}>
                  分组
                </button>
              </div>

              <div className="side-list">
                {sideTab === 'all' ? (
                  devices.length === 0 ? (
                    <div className="muted" style={{ textAlign: 'center', padding: 24 }}>暂无设备</div>
                  ) : (
                    devices.map((d) => (
                      <div
                        key={d.id}
                        className={`side-group ${selectedIds.includes(d.id) ? 'active' : ''}`}
                        onClick={() => toggleSelect(d.id)}
                        onDoubleClick={() => openControlWindow(d)}
                        onContextMenu={(e) => {
                          e.preventDefault()
                          setDevCtx({ x: e.clientX, y: e.clientY, device: d })
                        }}
                      >
                        <span style={{ display: 'flex', alignItems: 'center', gap: 6, overflow: 'hidden' }}>
                          <span className={`status-dot ${d.online ? 'online' : 'offline'}`} />
                          <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                            {d.deviceNo ? `#${d.deviceNo} ` : ''}
                            {d.alias || d.model || d.id}
                          </span>
                        </span>
                        <span className="muted" style={{ fontSize: 10 }}>{d.platform === 'ios' ? 'iOS' : d.transport.toUpperCase()}</span>
                      </div>
                    ))
                  )
                ) : (
                  <>
                    <div
                      className={`side-group ${activeGroup === 'all' ? 'active' : ''}`}
                      onClick={() => setActiveGroup('all')}
                    >
                      <span>全部设备</span>
                      <span className="muted">({devices.length})</span>
                    </div>
                    {groups.map((g) => {
                      const cnt = devices.filter((d) => d.groupId === g.id).length
                      return (
                        <div
                          key={g.id}
                          className={`side-group ${activeGroup === g.id ? 'active' : ''}`}
                          onClick={() => setActiveGroup(g.id)}
                          onContextMenu={(e) => {
                            e.preventDefault()
                            setGrpCtx({ x: e.clientX, y: e.clientY, group: g })
                          }}
                        >
                          <span>{g.name}</span>
                          <span className="muted">({cnt})</span>
                        </div>
                      )
                    })}
                  </>
                )}
              </div>

              <div className="side-foot">
                <button className="btn" onClick={createGroup}>+ 新建分组</button>
              </div>
            </>
          )}
        </aside>

        {/* 2. Right Main Area: Top Single Toolbar + Screen Wall */}
        <main className="ailin-main">
          <header className="ailin-toolbar">
            <div className="tb-left">
              <input
                className="search-box"
                placeholder="搜索设备/序号/备注..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
              <div className="tb-sep" />
              <button
                className={`btn sm ${visibleDevices.length > 0 && visibleDevices.every((d) => selectedIds.includes(d.id)) ? 'active-toggle' : ''}`}
                onClick={toggleSelectAll}
              >
                全选
              </button>
              <button
                className={`btn sm ${syncEnabled ? 'active-toggle' : ''}`}
                onClick={() => setSyncEnabled((v) => !v)}
              >
                键鼠同步
              </button>
              <button
                className={`btn sm ${smallTouch ? 'active-toggle' : ''}`}
                onClick={() => setSmallTouch((v) => !v)}
              >
                小屏触控
              </button>
              <div className="tb-sep" />
              <button className="btn sm" onClick={() => { setFileInitialDevId(targetDevices[0]?.id); setDialog('files') }}>
                上传文件
              </button>
              <button className="btn sm" onClick={() => setDialog('apps')}>应用操作</button>
              <button className="btn sm" onClick={() => setDialog('scripts')}>脚本指令</button>
              <button className="btn sm" onClick={() => setDialog('text')}>文本分发</button>
              <button className="btn sm" onClick={() => setDialog('scan')}>扫描设备</button>
              <button className="btn sm primary" onClick={() => { setProvResults([]); setDialog('provision') }}>
                一键烧录
              </button>
              <div className="tb-sep" />
              <div className="zoom-stepper">
                <button onClick={() => setZoom((z) => Math.max(50, z - 10))}>-</button>
                <span>{zoom}%</span>
                <button onClick={() => setZoom((z) => Math.min(140, z + 10))}>+</button>
              </div>
              <button
                className={`btn sm ${wallLandscape ? 'active-toggle' : ''}`}
                title="切换小屏墙横竖屏"
                onClick={() => setWallLandscape((v) => !v)}
              >
                {wallLandscape ? '横屏' : '竖屏'}
              </button>
            </div>

            <div style={{ position: 'relative' }}>
              <button
                className="user-pill"
                onClick={(e) => {
                  e.stopPropagation()
                  setUserMenuOpen((v) => !v)
                }}
              >
                <span className="user-avatar">{(cloud.username || 'A')[0].toUpperCase()}</span>
                <span>{cloud.username || 'AGOV v4'}</span>
                <span className="muted">▾</span>
              </button>
              {userMenuOpen && (
                <UserMenuDropdown
                  cloud={cloud}
                  settings={settings}
                  onClose={() => setUserMenuOpen(false)}
                  onToggleTheme={() => saveSettings({ ...settings, theme: settings.theme === 'dark' ? 'light' : 'dark' })}
                  onOpenSettings={() => setDialog('settings')}
                  onOpenNetwork={() => setDialog('network')}
                  onOpenCloud={() => setDialog('cloud')}
                  onLogout={async () => {
                    const c = await api.cloudLogout()
                    setCloud(c)
                    showToast('已退出云端账号')
                  }}
                />
              )}
            </div>
          </header>

          {/* 3. Main Screen Wall Grid (virtualized for 50-500 devices) */}
          <VirtualWallGrid
            items={visibleDevices}
            cardWidth={cardWidth}
            landscape={wallLandscape}
            renderItem={(d) => {
              const selected = selectedIds.includes(d.id)
              const syncTargets = syncEnabled && selectedIds.length > 0 ? selectedIds : [d.id]
              const transportLabel =
                d.platform === 'ios'
                  ? d.transport === 'frp'
                    ? 'iOS·FRP'
                    : d.transport === 'cloud'
                      ? 'iOS·云转'
                      : d.transport === 'ipv6'
                        ? 'iOS·IPv6'
                        : 'iOS'
                  : d.transport === 'frp'
                    ? 'FRP'
                    : d.transport === 'cloud'
                      ? '云转发'
                      : d.transport === 'ipv6'
                        ? 'IPv6'
                        : d.transport === 'ipv4'
                          ? 'IPv4'
                          : d.transport === 'lan'
                            ? 'Wi-Fi'
                            : 'USB'
              return (
                <div
                  key={d.id}
                  className={`device-card ${selected ? 'selected' : ''} ${highlightId === d.id ? 'highlight' : ''} ${wallLandscape ? 'landscape' : ''}`}
                  style={{ width: cardWidth }}
                  onContextMenu={(e) => {
                    e.preventDefault()
                    if (!selected) setSelectedIds([d.id])
                    setDevCtx({ x: e.clientX, y: e.clientY, device: d })
                  }}
                >
                  <div className="card-head">
                    <label className="chk-label" style={{ overflow: 'hidden', flex: 1 }}>
                      <input type="checkbox" checked={selected} onChange={() => toggleSelect(d.id)} />
                      <span className={`status-dot ${d.online ? 'online' : 'offline'}`} />
                      {d.deviceNo ? <span className="device-no-tag">#{d.deviceNo}</span> : null}
                      <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {d.alias || d.model || d.id}
                      </span>
                    </label>
                    <button className="btn btn-sm" style={{ padding: '1px 5px' }} onClick={() => openControlWindow(d)}>
                      大屏
                    </button>
                  </div>

                  <div className="screen-box" title="双击打开大屏操控" onDoubleClick={() => openControlWindow(d)}>
                    {d.online ? (
                      <>
                        <VideoPlayer
                          deviceId={d.id}
                          displayId={0}
                          profile="wall"
                          active={d.online}
                          interactive={smallTouch && d.inputReady !== false}
                          onTap={(x, y) => api.syncInput(syncTargets, { action: 'tap', displayId: 0, x, y })}
                          onSwipe={(x1, y1, x2, y2, dur) =>
                            api.syncInput(syncTargets, { action: 'swipe', displayId: 0, x: x1, y: y1, x2, y2, durationMs: dur })
                          }
                        />
                        <div className="screen-dbl-hint">
                          {d.inputReady === false
                            ? '通道切换中…'
                            : smallTouch
                              ? '小屏触控中 · 双击打开大屏'
                              : '双击打开大屏操控'}
                        </div>
                      </>
                    ) : (
                      <div className="muted" style={{ textAlign: 'center', padding: 12 }}>
                        <div>设备已离线</div>
                        <div style={{ fontSize: 10, marginTop: 4 }}>{d.lanIp || d.endpoint}</div>
                      </div>
                    )}
                  </div>

                  <div className="card-foot">
                    <span>
                      {transportLabel}
                      {settings.showLanAddress && d.lanIp ? ` · ${d.lanIp}` : ''}
                    </span>
                    <span>
                      {d.displays?.length > 1 ? `虚屏×${d.displays.length - 1} · ` : ''}
                      {d.battery >= 0 ? `${d.battery}%` : '--'}
                    </span>
                  </div>
                </div>
              )
            }}
            renderTail={() => (
              <div
                className="add-device-card"
                style={{ width: cardWidth, height: Math.round(cardWidth * (wallLandscape ? 0.62 : 2.15)) }}
                onClick={() => setDialog('scan')}
              >
                <div className="plus-body">+</div>
                <div className="plus-foot">扫描添加</div>
              </div>
            )}
          />
        </main>
      </div>

      {/* 4. Bottom Thin Status Bar */}
      <footer className="ailin-statusbar">
        <span>在线设备:<span className="sb-pill green">{onlineCount}</span></span>
        <span style={{ cursor: 'pointer' }} title="点击查看并定位离线设备" onClick={() => setDialog('offline')}>
          离线设备:<span className="sb-pill red">{offlineCount}</span>
        </span>
        <span>选中设备:<span className="sb-pill blue">{selectedIds.length}</span></span>
        <span className="muted">|</span>
        <span>版本:<span className="sb-pill blue">v4.0</span></span>
        <span style={{ cursor: 'pointer' }} onClick={() => setDialog('network')}>
          网络模式:<span className="sb-pill blue">{settings.networkMode.toUpperCase()}</span>
        </span>
        <span style={{ cursor: 'pointer' }} onClick={() => setDialog('cloud')}>
          服务端:<span className="sb-pill blue">{cloud.serverUrl || '未配置'}</span>
        </span>
        <span style={{ cursor: 'pointer' }} title="点击查看百机带宽推算与各路流明细" onClick={() => setDialog('traffic')}>
          实时流量:<span className="sb-pill green mono">{formatSpeed(traffic.totalBps)}</span>
        </span>
        <span style={{ marginLeft: 'auto' }}>
          会员状态:
          <span className="sb-pill amber" onClick={() => setDialog('cloud')}>
            {cloud.plan ? `${cloud.plan}` : '去开通 / 登录'}
          </span>
        </span>
      </footer>

      {/* Floating Multi-Open Big Control Windows */}
      {controlWins.map((win) => {
        const dev = devices.find((d) => d.id === win.deviceId)
        if (!dev) return null
        return (
          <ControlModal
            key={win.deviceId}
            win={win}
            device={dev}
            allDevices={devices}
            syncEnabled={syncEnabled}
            syncTargetIds={selectedIds}
            settings={settings}
            onChangeWin={(patch) =>
              setControlWins((prev) => prev.map((w) => (w.deviceId === win.deviceId ? { ...w, ...patch } : w)))
            }
            onClose={() => setControlWins((prev) => prev.filter((w) => w.deviceId !== win.deviceId))}
            onRefreshDevices={loadAll}
            onToast={showToast}
          />
        )
      })}

      {/* Context Menus */}
      {devCtx && (
        <DeviceContextMenu
          x={devCtx.x}
          y={devCtx.y}
          device={devCtx.device}
          selectedCount={selectedIds.length || 1}
          groups={groups}
          showAddress={settings.showLanAddress}
          onClose={() => setDevCtx(null)}
          onOpenControl={() => openControlWindow(devCtx.device)}
          onBatchOpen={batchOpenControl}
          onRefresh={async () => { await api.refreshDevices(); loadAll(); showToast('已刷新设备列表') }}
          onBulkNo={() => setDialog('bulkNo')}
          onBulkRemark={() => setDialog('bulkRemark')}
          onMoveGroup={async (gid) => {
            const ids = selectedIds.length > 0 ? selectedIds : [devCtx.device.id]
            await api.batchUpdateDevices(ids.map((id) => ({ id, update: { groupId: gid } })))
            loadAll()
            showToast(`已移动 ${ids.length} 台设备到新分组`)
          }}
          onBootScript={() => setDialog('bootScript')}
          onFileManager={() => { setFileInitialDevId(devCtx.device.id); setDialog('files') }}
          onTextDistribute={() => setDialog('text')}
          onToggleAddress={() => saveSettings({ ...settings, showLanAddress: !settings.showLanAddress })}
          onProvision={() => { setProvResults([]); setDialog('provision') }}
          onDelete={async () => {
            const ids = selectedIds.length > 0 ? selectedIds : [devCtx.device.id]
            if (!window.confirm(`确定删除选中的 ${ids.length} 台设备吗？`)) return
            for (const id of ids) await api.deleteDevice(id)
            setSelectedIds([])
            loadAll()
          }}
        />
      )}

      {grpCtx && (
        <GroupContextMenu
          x={grpCtx.x}
          y={grpCtx.y}
          group={grpCtx.group}
          canMoveUp={groups.findIndex((g) => g.id === grpCtx.group.id) > 0}
          canMoveDown={groups.findIndex((g) => g.id === grpCtx.group.id) < groups.length - 1}
          onClose={() => setGrpCtx(null)}
          onRename={async () => {
            const name = window.prompt('重命名分组：', grpCtx.group.name)
            if (!name || !name.trim()) return
            await api.createGroup(name.trim(), grpCtx.group.id, grpCtx.group.sortOrder)
            setGroups(await api.groups())
          }}
          onMoveUp={() => reorderGroup(grpCtx.group.id, -1)}
          onMoveDown={() => reorderGroup(grpCtx.group.id, 1)}
          onClear={async () => {
            await api.clearGroup(grpCtx.group.id)
            loadAll()
            showToast('已清空分组，设备已移回默认分组')
          }}
          onDelete={async () => {
            if (!window.confirm(`确定删除分组「${grpCtx.group.name}」吗？设备将移回默认分组。`)) return
            await api.deleteGroup(grpCtx.group.id)
            setActiveGroup('all')
            loadAll()
          }}
        />
      )}

      {/* Dialogs */}
      {dialog === 'scripts' && (
        <ScriptConsoleDialog
          targetDevices={targetDevices}
          scripts={scripts}
          onReloadScripts={async () => setScripts(await api.scripts())}
          onClose={() => setDialog(null)}
          onToast={showToast}
        />
      )}
      {dialog === 'apps' && (
        <AppOpsDialog targetDevices={targetDevices} onClose={() => setDialog(null)} onToast={showToast} />
      )}
      {dialog === 'files' && (
        <FileManagerAndDistributeDialog
          devices={targetDevices.length > 0 ? targetDevices : devices}
          initialDeviceId={fileInitialDevId}
          onClose={() => setDialog(null)}
          onToast={showToast}
        />
      )}
      {dialog === 'text' && (
        <TextDistributeDialog
          devices={targetDevices.length > 0 ? targetDevices : devices}
          onClose={() => setDialog(null)}
          onToast={showToast}
        />
      )}
      {dialog === 'scan' && (
        <ScanDevicesDialog onClose={() => setDialog(null)} onRefresh={loadAll} onToast={showToast} />
      )}
      {dialog === 'settings' && (
        <GlobalSettingsDialog settings={settings} onSave={saveSettings} onClose={() => setDialog(null)} />
      )}
      {dialog === 'network' && (
        <NetworkSettingsDialog
          settings={settings}
          onSave={saveSettings}
          onOpenCloud={() => setDialog('cloud')}
          onClose={() => setDialog(null)}
        />
      )}
      {dialog === 'bulkNo' && (
        <BulkDeviceNoDialog
          devices={targetDevices.length > 0 ? targetDevices : devices}
          onClose={() => setDialog(null)}
          onDone={(m) => { loadAll(); showToast(m) }}
        />
      )}
      {dialog === 'bulkRemark' && (
        <BulkRemarkDialog
          devices={targetDevices.length > 0 ? targetDevices : devices}
          onClose={() => setDialog(null)}
          onDone={(m) => { loadAll(); showToast(m) }}
        />
      )}
      {dialog === 'bootScript' && (
        <BootScriptDialog
          devices={targetDevices.length > 0 ? targetDevices : devices}
          scripts={scripts}
          commands={commands}
          onClose={() => setDialog(null)}
          onDone={(m) => { loadAll(); showToast(m) }}
        />
      )}
      {dialog === 'traffic' && (
        <TrafficMonitorDialog
          traffic={traffic}
          settings={settings}
          onOpenSettings={() => setDialog('settings')}
          onClose={() => setDialog(null)}
        />
      )}
      {dialog === 'offline' && (
        <OfflineDevicesDialog
          devices={devices}
          groups={groups}
          onClose={() => setDialog(null)}
          onLocate={(dev) => {
            setSideTab('all')
            setActiveGroup('all')
            setHighlightId(dev.id)
            window.setTimeout(() => setHighlightId(''), 4000)
          }}
        />
      )}

      {/* One-Click Provisioning Modal */}
      {dialog === 'provision' && (
        <div className="modal-backdrop" onClick={() => setDialog(null)}>
          <div className="modal-panel" style={{ width: 560 }} onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <div className="modal-title">一键烧录 AGOV v4 SDK 底座（目标 {targetDevices.length} 台）</div>
              <button className="btn btn-sm" onClick={() => setDialog(null)}>关闭</button>
            </div>
            <div className="modal-body" style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              <div className="muted" style={{ fontSize: 12 }}>
                推送预编译 agov-agent 到手机并后台常驻监听 0.0.0.0:18821（拔掉 USB 线自动无缝切 Wi-Fi 投屏 + 音频 + 虚拟屏）。
              </div>
              <div className="form-row" style={{ flexWrap: 'wrap' }}>
                <label className="chk-label"><input type="checkbox" checked={provOpts.stayAwake} onChange={(e) => setProvOpts((o) => ({ ...o, stayAwake: e.target.checked }))} /> 充电常亮</label>
                <label className="chk-label"><input type="checkbox" checked={provOpts.disableAnim} onChange={(e) => setProvOpts((o) => ({ ...o, disableAnim: e.target.checked }))} /> 关闭过渡动画</label>
                <label className="chk-label"><input type="checkbox" checked={provOpts.lowBrightness} onChange={(e) => setProvOpts((o) => ({ ...o, lowBrightness: e.target.checked }))} /> 调低亮度省电</label>
                <label className="chk-label"><input type="checkbox" checked={provOpts.muteMedia} onChange={(e) => setProvOpts((o) => ({ ...o, muteMedia: e.target.checked }))} /> 静音媒体音量</label>
              </div>
              {provResults.map((r) => (
                <div key={r.deviceId} className="settings-sec">
                  <div style={{ fontWeight: 600, color: r.ok ? 'var(--green)' : 'var(--red)', marginBottom: 6 }}>
                    设备 {r.deviceId} ({r.abi}) {r.wifiIp ? `· LAN ${r.wifiIp}` : ''}
                  </div>
                  {r.steps.map((st, idx) => (
                    <div key={idx} style={{ fontSize: 11, padding: '2px 0', color: st.ok ? 'var(--text-0)' : '#f87171' }}>
                      {st.ok ? '✓' : '✕'} {st.name}：{st.detail}
                    </div>
                  ))}
                </div>
              ))}
            </div>
            <div className="modal-footer">
              <button className="btn" onClick={() => setDialog(null)}>关闭</button>
              <button className="btn btn-primary" disabled={provBusy} onClick={runProvision}>
                {provBusy ? '烧录中…' : '开始一键烧录'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Cloud Server & FRP Modal */}
      {dialog === 'cloud' && (
        <div className="modal-backdrop" onClick={() => setDialog(null)}>
          <div className="modal-panel" style={{ width: 520 }} onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <div className="modal-title">云转配置 / AGOV Server 账号与卡密</div>
              <button className="btn btn-sm" onClick={() => setDialog(null)}>关闭</button>
            </div>
            <div className="modal-body" style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              <input className="input" placeholder="AGOV Server 地址" value={cloudUrl} onChange={(e) => setCloudUrl(e.target.value)} />
              <div className="form-row">
                <input className="input" placeholder="账号" value={cloudUser} onChange={(e) => setCloudUser(e.target.value)} />
                <input className="input" type="password" placeholder="密码" value={cloudPass} onChange={(e) => setCloudPass(e.target.value)} />
                <button
                  className="btn btn-primary"
                  onClick={async () => {
                    try {
                      const c = await api.cloudLogin(cloudUrl, cloudUser, cloudPass)
                      setCloud(c)
                      showToast(`已登录云端：${c.username}`)
                    } catch (e) {
                      showToast((e as Error).message)
                    }
                  }}
                >
                  登录
                </button>
              </div>
              <div className="form-row">
                <input className="input" placeholder="输入卡密激活会员/配额" value={redeemCode} onChange={(e) => setRedeemCode(e.target.value)} />
                <button
                  className="btn"
                  onClick={async () => {
                    try {
                      const c = await api.cloudRedeem(redeemCode)
                      setCloud(c)
                      showToast('卡密激活成功')
                    } catch (e) {
                      showToast((e as Error).message)
                    }
                  }}
                >
                  激活卡密
                </button>
                <button
                  className="btn"
                  onClick={async () => {
                    try {
                      const c = await api.cloudRelayTicket()
                      setCloud(c)
                      showToast('已签发 FRP 中转凭证')
                    } catch (e) {
                      showToast((e as Error).message)
                    }
                  }}
                >
                  获取 FRP 凭证
                </button>
              </div>
              {cloud.frpsAddr && (
                <div className="muted" style={{ fontSize: 11 }}>
                  FRP 中继：{cloud.frpsAddr} · 节点：{cloud.nodeName}
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
