import React, { useEffect, useMemo, useRef, useState } from 'react'
import {
  api,
  Device,
  DeviceGroup,
  FileEntry,
  LogEntry,
  NormalizedInput,
  RecordedScript,
  ScriptRecord,
  TaskRun,
} from './api'

type Tab = 'wall' | 'scripts' | 'files' | 'logs'

export default function App() {
  const [tab, setTab] = useState<Tab>('wall')
  const [groups, setGroups] = useState<DeviceGroup[]>([])
  const [activeGroup, setActiveGroup] = useState<string>('all')
  const [filterOffline, setFilterOffline] = useState(false)
  const [devices, setDevices] = useState<Device[]>([])
  const [selectedIds, setSelectedIds] = useState<string[]>([])
  const [syncEnabled, setSyncEnabled] = useState(false)
  const [jitterMs, setJitterMs] = useState(60)
  const [wallTick, setWallTick] = useState(0)
  const [wallAutoRefresh, setWallAutoRefresh] = useState(true)

  const [controlDevice, setControlDevice] = useState<Device | null>(null)
  const [controlTick, setControlTick] = useState(0)
  const [addIOSOpen, setAddIOSOpen] = useState(false)
  const [iosHost, setIosHost] = useState('192.168.10.165:8820')
  const [iosToken, setIosToken] = useState('')
  const [iosAlias, setIosAlias] = useState('iPhone 16.5')

  const [scripts, setScripts] = useState<ScriptRecord[]>([])
  const [tasks, setTasks] = useState<TaskRun[]>([])
  const [paramText, setParamText] = useState('{}')
  const [recStatus, setRecStatus] = useState({ recording: false, deviceId: '', stepCount: 0 })
  const [recorded, setRecorded] = useState<RecordedScript[]>([])

  const [localDir, setLocalDir] = useState('')
  const [localFiles, setLocalFiles] = useState<FileEntry[]>([])
  const [deviceDir, setDeviceDir] = useState('/sdcard')
  const [deviceFiles, setDeviceFiles] = useState<FileEntry[]>([])
  const [fileDeviceId, setFileDeviceId] = useState('')

  const [logs, setLogs] = useState<LogEntry[]>([])
  const [logFilter, setLogFilter] = useState('')
  const [toast, setToast] = useState('')

  const dragStart = useRef<{ x: number; y: number } | null>(null)

  const notify = (msg: string) => {
    setToast(msg)
    setTimeout(() => setToast((cur) => (cur === msg ? '' : cur)), 3200)
  }

  const loadAll = async () => {
    try {
      const [g, d, s, t, r, l] = await Promise.all([
        api.groups(),
        api.devices(),
        api.scripts(),
        api.tasks(),
        api.recorder(),
        api.logs(),
      ])
      setGroups(g)
      setDevices(d)
      setScripts(s)
      setTasks(t)
      setRecStatus(r.status)
      setRecorded(r.scripts || [])
      setLogs(l)
    } catch (err) {
      notify(String(err))
    }
  }

  useEffect(() => {
    loadAll()
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${proto}//${window.location.host}/ws`)
    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data)
        if (msg.type === 'devices.updated') setDevices(msg.payload)
        if (msg.type === 'log.append') setLogs((prev) => [...prev.slice(-499), msg.payload])
        if (msg.type === 'task.updated') {
          setTasks((prev) => [msg.payload, ...prev.filter((x) => x.id !== msg.payload.id)].slice(0, 100))
        }
        if (msg.type === 'recorder.updated') setRecStatus(msg.payload)
      } catch {
        // ignore malformed event
      }
    }
    return () => ws.close()
  }, [])

  useEffect(() => {
    if (!wallAutoRefresh || tab !== 'wall') return
    const id = setInterval(() => setWallTick((t) => t + 1), 2200)
    return () => clearInterval(id)
  }, [wallAutoRefresh, tab])

  useEffect(() => {
    if (!controlDevice) return
    const id = setInterval(() => setControlTick((t) => t + 1), 650)
    return () => clearInterval(id)
  }, [controlDevice])

  const filteredDevices = useMemo(() => {
    return devices.filter((d) => {
      if (filterOffline && d.online) return false
      if (activeGroup !== 'all' && d.groupId !== activeGroup) return false
      return true
    })
  }, [devices, activeGroup, filterOffline])

  const onlineSelected = useMemo(
    () => selectedIds.filter((id) => devices.find((d) => d.id === id && d.online)),
    [selectedIds, devices],
  )

  const toggleSelect = (id: string) => {
    setSelectedIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]))
  }

  const handleCreateGroup = async () => {
    const name = window.prompt('输入新分组名称：')
    if (!name?.trim()) return
    await api.createGroup(name.trim())
    setGroups(await api.groups())
  }

  const handleAddIOS = async () => {
    try {
      const res = await api.addIOS(iosHost, iosToken, iosAlias)
      setAddIOSOpen(false)
      if (res.warning) {
        notify(`已保存 iOS 设备，但当前未连通：${res.warning}`)
      } else {
        notify(`已连接 iOS 设备：${res.device.endpoint}`)
      }
      setDevices(await api.devices())
    } catch (err) {
      notify(String(err))
    }
  }

  const sendTargets = (masterId: string) => {
    if (!syncEnabled) return [masterId]
    const set = new Set([masterId, ...onlineSelected])
    return Array.from(set)
  }

  const dispatchInput = async (masterId: string, input: NormalizedInput) => {
    const targets = sendTargets(masterId)
    await api.syncInput(targets, { ...input, jitterMs: syncEnabled ? jitterMs : 0, offsetPct: syncEnabled ? 0.005 : 0 })
    setControlTick((t) => t + 1)
  }

  const handleQuickAction = async (action: string, params?: Record<string, unknown>) => {
    if (onlineSelected.length === 0) {
      notify('请先勾选至少一台在线设备')
      return
    }
    const res = await api.quickAction(onlineSelected, action, params)
    const errCount = Object.keys(res.errors || {}).length
    notify(errCount === 0 ? `已向 ${onlineSelected.length} 台设备发送：${action}` : `完成，${errCount} 台设备报错`)
  }

  const handleUploadScript = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return
    try {
      await api.uploadScript(file)
      setScripts(await api.scripts())
      notify(`已导入脚本包：${file.name}`)
    } catch (err) {
      notify(String(err))
    }
    e.target.value = ''
  }

  const handleRunScript = async (scriptId: string) => {
    if (onlineSelected.length === 0) {
      notify('请先在投屏墙勾选要执行的在线设备')
      return
    }
    let parsed: Record<string, unknown> = {}
    try {
      parsed = JSON.parse(paramText || '{}')
    } catch {
      notify('全局参数 JSON 格式有误')
      return
    }
    await api.runBatch(scriptId, onlineSelected, parsed)
    notify(`已向 ${onlineSelected.length} 台设备下发并启动脚本`)
    setTab('logs')
  }

  const loadFilesPane = async (dirLocal = localDir, devId = fileDeviceId, dirDev = deviceDir) => {
    try {
      const lf = await api.listLocalFiles(dirLocal)
      setLocalFiles(lf)
      const targetDev = devId || devices.find((d) => d.online && d.platform === 'android')?.id || ''
      if (targetDev) {
        setFileDeviceId(targetDev)
        const df = await api.listDeviceFiles(targetDev, dirDev)
        setDeviceFiles(df)
      }
    } catch (err) {
      notify(String(err))
    }
  }

  useEffect(() => {
    if (tab === 'files') loadFilesPane()
  }, [tab])

  const onlineCount = devices.filter((d) => d.online).length

  return (
    <div className="layout">
      <header className="topbar">
        <div className="brand">
          <span className="brand-dot" />
          <span>AGOV Cloud v4</span>
          <span className="badge online">在线 {onlineCount} / {devices.length}</span>
        </div>
        <nav className="nav-tabs">
          <button className={`nav-tab ${tab === 'wall' ? 'active' : ''}`} onClick={() => setTab('wall')}>投屏群控</button>
          <button className={`nav-tab ${tab === 'scripts' ? 'active' : ''}`} onClick={() => setTab('scripts')}>脚本与录制</button>
          <button className={`nav-tab ${tab === 'files' ? 'active' : ''}`} onClick={() => setTab('files')}>文件管理</button>
          <button className={`nav-tab ${tab === 'logs' ? 'active' : ''}`} onClick={() => setTab('logs')}>实时日志 ({logs.length})</button>
        </nav>
        <div style={{ display: 'flex', gap: 8 }}>
          <button className="btn" onClick={() => setAddIOSOpen(true)}>+ 添加 iPhone (8820)</button>
          <button className="btn primary" onClick={async () => { setDevices(await api.refreshDevices()); notify('已重新扫描设备') }}>扫描设备</button>
        </div>
      </header>

      <aside className="sidebar">
        <div className="section-title">
          <span>设备分组</span>
          <button className="btn" style={{ padding: '2px 7px' }} onClick={handleCreateGroup}>+</button>
        </div>
        <div className={`group-item ${activeGroup === 'all' && !filterOffline ? 'active' : ''}`} onClick={() => { setActiveGroup('all'); setFilterOffline(false) }}>
          <span>全部设备</span>
          <span className="badge">{devices.length}</span>
        </div>
        <div className={`group-item ${filterOffline ? 'active' : ''}`} onClick={() => setFilterOffline(true)}>
          <span>离线设备定位</span>
          <span className="badge offline">{devices.length - onlineCount}</span>
        </div>
        {groups.map((g) => (
          <div key={g.id} className={`group-item ${activeGroup === g.id && !filterOffline ? 'active' : ''}`} onClick={() => { setActiveGroup(g.id); setFilterOffline(false) }}>
            <span>{g.name}</span>
            <span className="badge">{devices.filter((d) => d.groupId === g.id).length}</span>
          </div>
        ))}

        <div className="section-title" style={{ marginTop: 12 }}>已选设备 ({selectedIds.length})</div>
        <div style={{ display: 'flex', gap: 6 }}>
          <button className="btn" style={{ flex: 1 }} onClick={() => setSelectedIds(filteredDevices.filter((d) => d.online).map((d) => d.id))}>全选在线</button>
          <button className="btn" style={{ flex: 1 }} onClick={() => setSelectedIds([])}>清空</button>
        </div>
        {toast && <div className="badge online" style={{ padding: '8px 10px', lineHeight: 1.4 }}>{toast}</div>}
      </aside>

      <main className="main">
        {tab === 'wall' && (
          <>
            <div className="toolbar">
              <button className={`btn ${syncEnabled ? 'active-toggle' : ''}`} onClick={() => setSyncEnabled(!syncEnabled)}>
                {syncEnabled ? '● 一控多同步：已开启' : '○ 开启一控多同步'}
              </button>
              <label style={{ display: 'inline-flex', alignItems: 'center', gap: 6, color: 'var(--text-1)' }}>
                防风控抖动(ms)
                <input className="input" type="number" style={{ width: 68 }} value={jitterMs} onChange={(e) => setJitterMs(Number(e.target.value) || 0)} />
              </label>
              <button className="btn" onClick={() => setWallAutoRefresh(!wallAutoRefresh)}>
                {wallAutoRefresh ? '暂停墙刷新' : '恢复墙刷新'}
              </button>
              <button className="btn" onClick={() => handleQuickAction('screen_off')}>息屏挂机</button>
              <button className="btn" onClick={() => handleQuickAction('screen_on')}>亮屏</button>
              <button className="btn" onClick={() => handleQuickAction('clear_bg')}>清理后台</button>
              <button className="btn" onClick={() => handleQuickAction('wifi_adb')}>开网络ADB</button>
              <button className="btn" onClick={() => {
                const u = window.prompt('输入要打开的网址：', 'https://')
                if (u) handleQuickAction('open_url', { url: u })
              }}>打开网址</button>
              <button className="btn danger" onClick={() => api.stopDevices(onlineSelected).then(() => notify('已发送停止脚本指令'))}>停止脚本</button>
            </div>
            <div className="content">
              {filteredDevices.length === 0 ? (
                <div style={{ color: 'var(--text-2)', padding: 40, textAlign: 'center' }}>
                  暂无设备。请插上开启 USB 调试的安卓手机，或点击右上角「+ 添加 iPhone (8820)」接入 iOS 设备。
                </div>
              ) : (
                <div className="wall-grid">
                  {filteredDevices.map((d) => (
                    <div key={d.id} className={`device-card ${selectedIds.includes(d.id) ? 'selected' : ''}`}>
                      <div className="card-head">
                        <label style={{ display: 'flex', alignItems: 'center', gap: 6, cursor: 'pointer', overflow: 'hidden' }}>
                          <input type="checkbox" checked={selectedIds.includes(d.id)} onChange={() => toggleSelect(d.id)} />
                          <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{d.alias || d.model || d.id}</span>
                        </label>
                        <div style={{ display: 'flex', gap: 4 }}>
                          <span className={`badge ${d.platform === 'ios' ? 'ios' : ''}`}>{d.platform.toUpperCase()}</span>
                          <span className={`badge ${d.online ? 'online' : 'offline'}`}>{d.online ? '在线' : '离线'}</span>
                        </div>
                      </div>
                      <div className="screen-box" onClick={() => d.online && setControlDevice(d)} title="点击打开独立大屏操控">
                        {d.online ? (
                          <img src={`/api/devices/${encodeURIComponent(d.id)}/screen?maxAgeMs=1500&t=${wallTick}`} alt={d.id} />
                        ) : (
                          <span style={{ color: 'var(--text-2)', fontSize: 12 }}>设备已离线</span>
                        )}
                      </div>
                      <div className="card-foot">
                        <span>{d.runningScript ? `运行中: ${d.runningScript}` : `${d.width}x${d.height}`}</span>
                        <span>{d.battery >= 0 ? `${d.battery}%` : d.transport.toUpperCase()}</span>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </>
        )}

        {tab === 'scripts' && (
          <div className="content">
            <div className="panel-grid">
              <div className="panel">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <strong>.agpkg 脚本仓库（支持 Android + iOS）</strong>
                  <label className="btn primary" style={{ cursor: 'pointer' }}>
                    导入 .agpkg
                    <input type="file" accept=".agpkg,.zip" style={{ display: 'none' }} onChange={handleUploadScript} />
                  </label>
                </div>
                <div>
                  <div style={{ color: 'var(--text-2)', marginBottom: 4 }}>下发全局参数（JSON，会通过 AGOV_TASK_PARAMS 注入脚本）：</div>
                  <textarea className="input" rows={3} style={{ width: '100%' }} value={paramText} onChange={(e) => setParamText(e.target.value)} />
                </div>
                <table className="table">
                  <thead>
                    <tr><th>脚本名称</th><th>版本</th><th>平台</th><th>操作</th></tr>
                  </thead>
                  <tbody>
                    {scripts.map((s) => (
                      <tr key={s.id}>
                        <td>{s.name}</td>
                        <td>{s.version}</td>
                        <td>{(s.platforms || []).join(', ')}</td>
                        <td style={{ display: 'flex', gap: 6 }}>
                          <button className="btn primary" onClick={() => handleRunScript(s.id)}>批量运行</button>
                          <button className="btn danger" onClick={async () => { await api.deleteScript(s.id); setScripts(await api.scripts()) }}>删除</button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="panel">
                <strong>小白操作录制回放（零代码群控）</strong>
                <div style={{ color: 'var(--text-2)' }}>
                  打开任意设备大屏窗口点击「开始录制」，在手机画面上手工点一遍操作后保存，即可批量回放到所有选中设备。
                </div>
                <table className="table">
                  <thead>
                    <tr><th>录制名称</th><th>步数</th><th>操作</th></tr>
                  </thead>
                  <tbody>
                    {recorded.map((r) => (
                      <tr key={r.id}>
                        <td>{r.name}</td>
                        <td>{r.steps?.length || 0}</td>
                        <td style={{ display: 'flex', gap: 6 }}>
                          <button className="btn primary" onClick={async () => {
                            if (onlineSelected.length === 0) return notify('请先在投屏墙勾选设备')
                            await api.replayRecorder(r.id, onlineSelected, jitterMs)
                            notify(`正在向 ${onlineSelected.length} 台设备回放：${r.name}`)
                          }}>群控回放</button>
                          <button className="btn danger" onClick={async () => { await api.deleteRecorder(r.id); setRecorded((await api.recorder()).scripts || []) }}>删除</button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>

                <strong style={{ marginTop: 10 }}>最近执行历史</strong>
                <table className="table">
                  <thead>
                    <tr><th>脚本</th><th>设备</th><th>状态</th></tr>
                  </thead>
                  <tbody>
                    {tasks.slice(0, 12).map((t) => (
                      <tr key={t.id}>
                        <td>{t.scriptName}</td>
                        <td>{t.deviceId}</td>
                        <td><span className={`badge ${t.status === 'completed' || t.status === 'running' ? 'online' : t.status === 'failed' ? 'offline' : ''}`}>{t.status}</span></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        )}

        {tab === 'files' && (
          <div className="content">
            <div className="panel-grid">
              <div className="panel">
                <strong>本机文件</strong>
                <div style={{ display: 'flex', gap: 6 }}>
                  <input className="input" style={{ flex: 1 }} placeholder="输入本地目录路径（留空为用户目录）" value={localDir} onChange={(e) => setLocalDir(e.target.value)} />
                  <button className="btn" onClick={() => loadFilesPane(localDir, fileDeviceId, deviceDir)}>打开</button>
                </div>
                <div style={{ maxHeight: 480, overflowY: 'auto' }}>
                  <table className="table">
                    <tbody>
                      {localFiles.map((f) => (
                        <tr key={f.path}>
                          <td style={{ cursor: f.isDir ? 'pointer' : 'default' }} onClick={() => { if (f.isDir) { setLocalDir(f.path); loadFilesPane(f.path, fileDeviceId, deviceDir) } }}>
                            {f.isDir ? '📁 ' : '📄 '}{f.name}
                          </td>
                          <td style={{ textAlign: 'right' }}>
                            {!f.isDir && (
                              <button className="btn" onClick={async () => {
                                const targets = onlineSelected.length > 0 ? onlineSelected : (fileDeviceId ? [fileDeviceId] : [])
                                if (targets.length === 0) return notify('请先选择目标安卓设备')
                                const items = targets.map((id) => ({ deviceId: id, localPath: f.path, remotePath: `${deviceDir.replace(/\/$/, '')}/${f.name}` }))
                                await api.pushFiles(items)
                                notify(`已推送 ${f.name} 到 ${targets.length} 台设备`)
                                loadFilesPane(localDir, fileDeviceId, deviceDir)
                              }}>推到已选手机</button>
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>

              <div className="panel">
                <strong>手机目录（Android）</strong>
                <div style={{ display: 'flex', gap: 6 }}>
                  <select className="input" value={fileDeviceId} onChange={(e) => { setFileDeviceId(e.target.value); loadFilesPane(localDir, e.target.value, deviceDir) }}>
                    {devices.filter((d) => d.platform === 'android' && d.online).map((d) => (
                      <option key={d.id} value={d.id}>{d.alias || d.model || d.id}</option>
                    ))}
                  </select>
                  <input className="input" style={{ flex: 1 }} value={deviceDir} onChange={(e) => setDeviceDir(e.target.value)} />
                  <button className="btn" onClick={() => loadFilesPane(localDir, fileDeviceId, deviceDir)}>刷新</button>
                </div>
                <div style={{ maxHeight: 480, overflowY: 'auto' }}>
                  <table className="table">
                    <tbody>
                      {deviceFiles.map((f) => (
                        <tr key={f.path}>
                          <td style={{ cursor: f.isDir ? 'pointer' : 'default' }} onClick={() => { if (f.isDir) { setDeviceDir(f.path); loadFilesPane(localDir, fileDeviceId, f.path) } }}>
                            {f.isDir ? '📁 ' : '📄 '}{f.name}
                          </td>
                          <td style={{ color: 'var(--text-2)', textAlign: 'right' }}>{f.isDir ? '' : `${f.size} B`}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          </div>
        )}

        {tab === 'logs' && (
          <>
            <div className="toolbar">
              <input className="input" placeholder="按设备 ID 过滤…" value={logFilter} onChange={(e) => setLogFilter(e.target.value)} />
              <button className="btn danger" onClick={async () => { await api.clearLogs(); setLogs([]) }}>清空日志</button>
            </div>
            <div className="content">
              <div className="log-box">
                {logs
                  .filter((l) => !logFilter || l.deviceId.includes(logFilter))
                  .map((l, idx) => (
                    <div key={idx} className={`log-line ${l.level}`}>
                      [{new Date(l.ts).toLocaleTimeString()}] [{l.deviceId}] {l.message}
                    </div>
                  ))}
              </div>
            </div>
          </>
        )}
      </main>

      {controlDevice && (
        <div className="modal-backdrop" onClick={() => setControlDevice(null)}>
          <div className="modal control-modal" onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <strong>{controlDevice.alias || controlDevice.model || controlDevice.id}</strong>
                <span className="badge">{controlDevice.platform.toUpperCase()}</span>
                {syncEnabled && <span className="badge online">同步控 {sendTargets(controlDevice.id).length} 台</span>}
              </div>
              <div style={{ display: 'flex', gap: 6 }}>
                {!recStatus.recording ? (
                  <button className="btn" onClick={() => api.startRecorder(controlDevice.id).then(setRecStatus)}>● 开始录制</button>
                ) : (
                  <button className="btn danger" onClick={async () => {
                    const name = window.prompt('保存录制脚本名称：', `录制 ${new Date().toLocaleTimeString()}`)
                    await api.stopRecorder(name || '')
                    setRecorded((await api.recorder()).scripts || [])
                    notify('录制脚本已保存')
                  }}>■ 停止并保存 ({recStatus.stepCount}步)</button>
                )}
                <button className="btn" onClick={() => setControlDevice(null)}>关闭</button>
              </div>
            </div>
            <div className="control-body">
              <div
                className="control-screen"
                onMouseDown={(e) => {
                  const rect = e.currentTarget.getBoundingClientRect()
                  dragStart.current = { x: (e.clientX - rect.left) / rect.width, y: (e.clientY - rect.top) / rect.height }
                }}
                onMouseUp={(e) => {
                  if (!dragStart.current) return
                  const rect = e.currentTarget.getBoundingClientRect()
                  const x2 = (e.clientX - rect.left) / rect.width
                  const y2 = (e.clientY - rect.top) / rect.height
                  const { x, y } = dragStart.current
                  dragStart.current = null
                  const dist = Math.hypot(x2 - x, y2 - y)
                  if (dist < 0.02) {
                    dispatchInput(controlDevice.id, { action: 'tap', displayId: 0, x, y })
                  } else {
                    dispatchInput(controlDevice.id, { action: 'swipe', displayId: 0, x, y, x2, y2, durationMs: 280 })
                  }
                }}
              >
                <img src={`/api/devices/${encodeURIComponent(controlDevice.id)}/screen?maxAgeMs=250&t=${controlTick}`} alt={controlDevice.id} />
              </div>
              <div className="control-keys">
                <button className="btn" onClick={() => dispatchInput(controlDevice.id, { action: 'key', displayId: 0, x: 0, y: 0, key: 'home' })}>Home</button>
                <button className="btn" onClick={() => dispatchInput(controlDevice.id, { action: 'key', displayId: 0, x: 0, y: 0, key: 'back' })}>返回</button>
                <button className="btn" onClick={() => dispatchInput(controlDevice.id, { action: 'key', displayId: 0, x: 0, y: 0, key: 'recent' })}>多任务</button>
                <button className="btn" onClick={() => dispatchInput(controlDevice.id, { action: 'key', displayId: 0, x: 0, y: 0, key: 'power' })}>电源键</button>
                <button className="btn" onClick={() => dispatchInput(controlDevice.id, { action: 'key', displayId: 0, x: 0, y: 0, key: 'vol_up' })}>音量 +</button>
                <button className="btn" onClick={() => dispatchInput(controlDevice.id, { action: 'key', displayId: 0, x: 0, y: 0, key: 'vol_down' })}>音量 -</button>
                <button className="btn" onClick={() => {
                  const txt = window.prompt('输入要发送的文本（英文/数字）：')
                  if (txt) dispatchInput(controlDevice.id, { action: 'text', displayId: 0, x: 0, y: 0, text: txt })
                }}>发送文本</button>
                <button className="btn" onClick={() => setControlTick((t) => t + 1)}>刷新画面</button>
              </div>
            </div>
          </div>
        </div>
      )}

      {addIOSOpen && (
        <div className="modal-backdrop" onClick={() => setAddIOSOpen(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <strong>添加 iPhone（AGScript 8820 局域网直连）</strong>
            <input className="input" placeholder="如 192.168.10.165:8820" value={iosHost} onChange={(e) => setIosHost(e.target.value)} />
            <input className="input" placeholder="备注名称（可选）" value={iosAlias} onChange={(e) => setIosAlias(e.target.value)} />
            <input className="input" placeholder="Token（如有）" value={iosToken} onChange={(e) => setIosToken(e.target.value)} />
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
              <button className="btn" onClick={() => setAddIOSOpen(false)}>取消</button>
              <button className="btn primary" onClick={handleAddIOS}>连接并保存</button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
