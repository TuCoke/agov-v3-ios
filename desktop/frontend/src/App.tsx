import React, { useEffect, useMemo, useState } from 'react'
import VideoPlayer from './components/VideoPlayer'
import {
  IconBack,
  IconCheck,
  IconClose,
  IconCode,
  IconEdit,
  IconExpand,
  IconFile,
  IconFolder,
  IconGrid,
  IconHome,
  IconLayers,
  IconMoon,
  IconPhone,
  IconPlay,
  IconPower,
  IconRecord,
  IconRefresh,
  IconStop,
  IconSun,
  IconSync,
  IconTerminal,
  IconTrash,
  IconWifi,
  IconZap,
} from './components/Icons'
import {
  api,
  CloudConfig,
  Device,
  DeviceGroup,
  FileEntry,
  LogEntry,
  NormalizedInput,
  ProvisionOptions,
  ProvisionResult,
  RecordedScript,
  ScriptRecord,
  TaskRun,
} from './api'

type Tab = 'wall' | 'scripts' | 'files' | 'logs' | 'cloud'

export default function App() {
  const [tab, setTab] = useState<Tab>('wall')
  const [groups, setGroups] = useState<DeviceGroup[]>([])
  const [activeGroup, setActiveGroup] = useState<string>('all')
  const [filterOffline, setFilterOffline] = useState(false)
  const [devices, setDevices] = useState<Device[]>([])
  const [selectedIds, setSelectedIds] = useState<string[]>([])
  const [syncEnabled, setSyncEnabled] = useState(false)
  const [jitterMs, setJitterMs] = useState(60)
  const [cardWidth, setCardWidth] = useState(220)
  const [wallStreamActive, setWallStreamActive] = useState(true)

  const [controlDevice, setControlDevice] = useState<Device | null>(null)
  const [controlDisplayId, setControlDisplayId] = useState(0)

  // One-click Provision / Onboarding Wizard
  const [provisionOpen, setProvisionOpen] = useState(false)
  const [provisionTab, setProvisionTab] = useState<'android' | 'ios'>('android')
  const [provisionOpts, setProvisionOpts] = useState<ProvisionOptions>({
    stayAwake: true,
    disableAnim: true,
    enableWifiAdb: false,
    lowBrightness: true,
    muteMedia: true,
  })
  const [provisioning, setProvisioning] = useState(false)
  const [provisionResults, setProvisionResults] = useState<ProvisionResult[]>([])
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
  const [cloud, setCloud] = useState<CloudConfig>({ serverUrl: 'http://127.0.0.1:18880', relayMode: 'local' })
  const [loginUser, setLoginUser] = useState('admin')
  const [loginPass, setLoginPass] = useState('admin123')
  const [redeemCode, setRedeemCode] = useState('')
  const [toast, setToast] = useState('')

  const notify = (msg: string) => {
    setToast(msg)
    setTimeout(() => setToast((cur) => (cur === msg ? '' : cur)), 3400)
  }

  const loadAll = async () => {
    try {
      const [g, d, s, t, r, l, c] = await Promise.all([
        api.groups(),
        api.devices(),
        api.scripts(),
        api.tasks(),
        api.recorder(),
        api.logs(),
        api.cloudConfig(),
      ])
      setGroups(g)
      setDevices(d)
      setScripts(s)
      setTasks(t)
      setRecStatus(r.status)
      setRecorded(r.scripts || [])
      setLogs(l)
      setCloud(c)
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
        // ignore
      }
    }
    return () => ws.close()
  }, [])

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

  const onlineAndroidIds = useMemo(
    () => devices.filter((d) => d.online && d.platform === 'android').map((d) => d.id),
    [devices],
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

  const handleRenameDevice = async (d: Device) => {
    const alias = window.prompt('修改设备备注名：', d.alias || d.model || d.id)
    if (alias === null) return
    await api.updateDevice(d.id, { alias: alias.trim() })
    setDevices(await api.devices())
  }

  const handleProvision = async (targetIds?: string[]) => {
    const ids = targetIds && targetIds.length > 0 ? targetIds : (onlineSelected.length > 0 ? onlineSelected : onlineAndroidIds)
    if (ids.length === 0) {
      notify('请先插上并开启 USB 调试的安卓手机')
      return
    }
    setProvisioning(true)
    setProvisionResults([])
    try {
      const res = await api.provision(ids, provisionOpts)
      setProvisionResults(res)
      const okCount = res.filter((r) => r.ok).length
      notify(`烧录完成：${okCount}/${res.length} 台设备已就绪`)
    } catch (err) {
      notify(String(err))
    } finally {
      setProvisioning(false)
    }
  }

  const handleAddIOS = async () => {
    try {
      const res = await api.addIOS(iosHost, iosToken, iosAlias)
      if (res.warning) {
        notify(`已保存 iOS 设备，但暂未连通：${res.warning}`)
      } else {
        notify(`已成功接入 iOS 设备：${res.device.endpoint}`)
        setProvisionOpen(false)
      }
      setDevices(await api.devices())
    } catch (err) {
      notify(String(err))
    }
  }

  const sendTargets = (masterId: string) => {
    if (!syncEnabled) return [masterId]
    return Array.from(new Set([masterId, ...onlineSelected]))
  }

  const dispatchInput = async (masterId: string, input: NormalizedInput) => {
    const targets = sendTargets(masterId)
    await api.syncInput(targets, { ...input, jitterMs: syncEnabled ? jitterMs : 0, offsetPct: syncEnabled ? 0.005 : 0 })
  }

  const handleQuickAction = async (action: string, params?: Record<string, unknown>) => {
    if (onlineSelected.length === 0) {
      notify('请先勾选至少一台在线设备')
      return
    }
    const res = await api.quickAction(onlineSelected, action, params)
    const errCount = Object.keys(res.errors || {}).length
    notify(errCount === 0 ? `已向 ${onlineSelected.length} 台设备发送指令` : `完成，${errCount} 台设备报错`)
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
          <div className="brand-mark"><IconPhone size={15} /></div>
          <span>AGOV Cloud</span>
          <span className="badge online">
            <span className="status-dot online" />
            在线 {onlineCount} / {devices.length}
          </span>
        </div>

        <nav className="nav-tabs">
          <button className={`nav-tab ${tab === 'wall' ? 'active' : ''}`} onClick={() => setTab('wall')}>
            <IconGrid /> 投屏群控
          </button>
          <button className={`nav-tab ${tab === 'scripts' ? 'active' : ''}`} onClick={() => setTab('scripts')}>
            <IconCode /> 脚本与录制
          </button>
          <button className={`nav-tab ${tab === 'files' ? 'active' : ''}`} onClick={() => setTab('files')}>
            <IconFolder /> 文件管理
          </button>
          <button className={`nav-tab ${tab === 'logs' ? 'active' : ''}`} onClick={() => setTab('logs')}>
            <IconTerminal /> 实时日志 ({logs.length})
          </button>
          <button className={`nav-tab ${tab === 'cloud' ? 'active' : ''}`} onClick={() => setTab('cloud')}>
            <IconWifi /> 云端与穿透
          </button>
        </nav>

        <div style={{ display: 'flex', gap: 8 }}>
          <button className="btn primary" onClick={() => { setProvisionResults([]); setProvisionOpen(true) }}>
            <IconZap /> 一键烧录 / 新机接入
          </button>
          <button className="btn" onClick={async () => { setDevices(await api.refreshDevices()); notify('已重新扫描设备') }}>
            <IconRefresh /> 扫描
          </button>
        </div>
      </header>

      <aside className="sidebar">
        <div className="section-title">
          <span>设备分组</span>
          <button className="btn sm" onClick={handleCreateGroup}>+ 新建</button>
        </div>
        <div className={`group-item ${activeGroup === 'all' && !filterOffline ? 'active' : ''}`} onClick={() => { setActiveGroup('all'); setFilterOffline(false) }}>
          <span>全部设备</span>
          <span className="badge">{devices.length}</span>
        </div>
        <div className={`group-item ${filterOffline ? 'active' : ''}`} onClick={() => setFilterOffline(true)}>
          <span>离线定位</span>
          <span className="badge offline">{devices.length - onlineCount}</span>
        </div>
        {groups.map((g) => (
          <div key={g.id} className={`group-item ${activeGroup === g.id && !filterOffline ? 'active' : ''}`} onClick={() => { setActiveGroup(g.id); setFilterOffline(false) }}>
            <span>{g.name}</span>
            <span className="badge">{devices.filter((d) => d.groupId === g.id).length}</span>
          </div>
        ))}

        <div className="section-title" style={{ marginTop: 14 }}>
          <span>已勾选 ({selectedIds.length})</span>
        </div>
        <div style={{ display: 'flex', gap: 6 }}>
          <button className="btn sm" style={{ flex: 1 }} onClick={() => setSelectedIds(filteredDevices.filter((d) => d.online).map((d) => d.id))}>全选在线</button>
          <button className="btn sm" style={{ flex: 1 }} onClick={() => setSelectedIds([])}>取消</button>
        </div>
      </aside>

      <main className="main">
        {tab === 'wall' && (
          <>
            <div className="toolbar">
              <button className={`btn ${syncEnabled ? 'active-toggle' : ''}`} onClick={() => setSyncEnabled(!syncEnabled)}>
                <IconSync /> {syncEnabled ? '一控多同步中' : '一控多同步'}
              </button>
              <label style={{ display: 'inline-flex', alignItems: 'center', gap: 6, color: 'var(--text-1)', fontSize: 12 }}>
                缩放
                <input type="range" min={165} max={340} value={cardWidth} onChange={(e) => setCardWidth(Number(e.target.value))} style={{ width: 84, accentColor: 'var(--accent)' }} />
              </label>
              <label style={{ display: 'inline-flex', alignItems: 'center', gap: 6, color: 'var(--text-1)', fontSize: 12 }}>
                抖动(ms)
                <input className="input" type="number" style={{ width: 62, padding: '4px 7px' }} value={jitterMs} onChange={(e) => setJitterMs(Number(e.target.value) || 0)} />
              </label>
              <div className="toolbar-sep" />
              <button className="btn sm" onClick={() => setWallStreamActive(!wallStreamActive)}>
                {wallStreamActive ? <><IconStop size={13} /> 暂停流</> : <><IconPlay size={13} /> 恢复流</>}
              </button>
              <button className="btn sm" onClick={() => handleQuickAction('screen_off')}><IconMoon size={13} /> 息屏</button>
              <button className="btn sm" onClick={() => handleQuickAction('screen_on')}><IconSun size={13} /> 亮屏</button>
              <button className="btn sm" onClick={() => handleQuickAction('clear_bg')}><IconLayers size={13} /> 清后台</button>
              <button className="btn sm" onClick={() => handleQuickAction('wifi_adb')}><IconWifi size={13} /> 无线ADB</button>
              <button className="btn sm danger" onClick={() => api.stopDevices(onlineSelected).then(() => notify('已发送停止脚本指令'))}>
                <IconStop size={13} /> 停脚本
              </button>
            </div>

            <div className="content">
              {filteredDevices.length === 0 ? (
                <div className="empty-state">
                  <div className="brand-mark" style={{ width: 44, height: 44, borderRadius: 12 }}><IconPhone size={22} /></div>
                  <strong style={{ color: 'var(--text-0)', fontSize: 15 }}>暂未检测到在线手机</strong>
                  <span style={{ lineHeight: 1.6 }}>
                    插上开启「USB 调试」的安卓手机，或点击下方按钮执行一键烧录初始化 / 接入 iPhone（AGScript 8820）。
                  </span>
                  <div style={{ display: 'flex', gap: 10, marginTop: 6 }}>
                    <button className="btn primary" onClick={() => setProvisionOpen(true)}><IconZap /> 一键烧录 / 新机接入</button>
                    <button className="btn" onClick={async () => { setDevices(await api.refreshDevices()); notify('已重新扫描') }}><IconRefresh /> 重新扫描</button>
                  </div>
                </div>
              ) : (
                <div className="wall-grid" style={{ gridTemplateColumns: `repeat(auto-fill, minmax(${cardWidth}px, 1fr))` }}>
                  {filteredDevices.map((d) => (
                    <div key={d.id} className={`device-card ${selectedIds.includes(d.id) ? 'selected' : ''}`}>
                      <div className="card-head">
                        <label style={{ display: 'flex', alignItems: 'center', gap: 7, cursor: 'pointer', overflow: 'hidden' }}>
                          <input type="checkbox" checked={selectedIds.includes(d.id)} onChange={() => toggleSelect(d.id)} />
                          <span className={`status-dot ${d.online ? 'online' : 'offline'}`} />
                          <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', fontWeight: 500 }}>
                            {d.alias || d.model || d.id}
                          </span>
                        </label>
                        <span className={`badge ${d.platform === 'ios' ? 'ios' : ''}`}>{d.platform === 'ios' ? 'iOS' : 'AND'}</span>
                      </div>

                      <div className="screen-box" onClick={() => { if (d.online) { setControlDisplayId(0); setControlDevice(d) } }}>
                        {d.online ? (
                          <>
                            <VideoPlayer deviceId={d.id} profile="wall" active={wallStreamActive && tab === 'wall' && !controlDevice} />
                            <div className="screen-overlay">
                              <span className="screen-overlay-pill"><IconExpand size={13} /> 点击大屏实时操控</span>
                            </div>
                          </>
                        ) : (
                          <span style={{ color: 'var(--text-2)', fontSize: 12 }}>设备已离线</span>
                        )}
                      </div>

                      <div className="card-foot">
                        <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                          {d.runningScript ? `运行: ${d.runningScript}` : `${d.width}×${d.height}${d.battery >= 0 ? ` · ${d.battery}%` : ''}`}
                        </span>
                        <div style={{ display: 'flex', gap: 4 }}>
                          <button className="btn icon-only" title="一键烧录初始化" onClick={() => { setProvisionResults([]); setProvisionOpen(true); handleProvision([d.id]) }}>
                            <IconZap size={13} />
                          </button>
                          <button className="btn icon-only" title="修改备注名" onClick={() => handleRenameDevice(d)}>
                            <IconEdit size={13} />
                          </button>
                        </div>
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
                  <label className="btn primary sm" style={{ cursor: 'pointer' }}>
                    导入 .agpkg
                    <input type="file" accept=".agpkg,.zip" style={{ display: 'none' }} onChange={handleUploadScript} />
                  </label>
                </div>
                <div>
                  <div style={{ color: 'var(--text-2)', marginBottom: 6, fontSize: 12 }}>全局下发参数（JSON，通过 AGOV_TASK_PARAMS 注入，不暴露源码）：</div>
                  <textarea className="input" rows={3} style={{ width: '100%' }} value={paramText} onChange={(e) => setParamText(e.target.value)} />
                </div>
                <table className="table">
                  <thead>
                    <tr><th>脚本名称</th><th>版本</th><th>平台</th><th>操作</th></tr>
                  </thead>
                  <tbody>
                    {scripts.length === 0 ? (
                      <tr><td colSpan={4} style={{ color: 'var(--text-2)', textAlign: 'center', padding: 24 }}>暂无脚本包，请点击右上角「导入 .agpkg」</td></tr>
                    ) : scripts.map((s) => (
                      <tr key={s.id}>
                        <td>{s.name}</td>
                        <td><span className="badge">{s.version}</span></td>
                        <td>{(s.platforms || []).join(', ')}</td>
                        <td style={{ display: 'flex', gap: 6 }}>
                          <button className="btn sm primary" onClick={() => handleRunScript(s.id)}><IconPlay size={12} /> 运行</button>
                          <button className="btn sm danger" onClick={async () => { await api.deleteScript(s.id); setScripts(await api.scripts()) }}><IconTrash size={12} /></button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="panel">
                <strong>小白操作录制回放（零代码群控）</strong>
                <div style={{ color: 'var(--text-2)', fontSize: 12 }}>
                  点开任意手机大屏点击「开始录制」，手工演示一遍动作后保存，即可一键群控回放到全部勾选设备。
                </div>
                <table className="table">
                  <thead>
                    <tr><th>录制名称</th><th>步数</th><th>操作</th></tr>
                  </thead>
                  <tbody>
                    {recorded.length === 0 ? (
                      <tr><td colSpan={3} style={{ color: 'var(--text-2)', textAlign: 'center', padding: 20 }}>暂无录制记录</td></tr>
                    ) : recorded.map((r) => (
                      <tr key={r.id}>
                        <td>{r.name}</td>
                        <td>{r.steps?.length || 0} 步</td>
                        <td style={{ display: 'flex', gap: 6 }}>
                          <button className="btn sm primary" onClick={async () => {
                            if (onlineSelected.length === 0) return notify('请先在投屏墙勾选设备')
                            await api.replayRecorder(r.id, onlineSelected, jitterMs)
                            notify(`正在向 ${onlineSelected.length} 台设备回放：${r.name}`)
                          }}><IconPlay size={12} /> 回放</button>
                          <button className="btn sm danger" onClick={async () => { await api.deleteRecorder(r.id); setRecorded((await api.recorder()).scripts || []) }}><IconTrash size={12} /></button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>

                <strong style={{ marginTop: 8 }}>最近任务历史</strong>
                <table className="table">
                  <thead>
                    <tr><th>脚本</th><th>设备</th><th>状态</th></tr>
                  </thead>
                  <tbody>
                    {tasks.slice(0, 10).map((t) => (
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
                <strong>本机目录</strong>
                <div style={{ display: 'flex', gap: 6 }}>
                  <input className="input" style={{ flex: 1 }} placeholder="输入本机路径（留空为用户目录）" value={localDir} onChange={(e) => setLocalDir(e.target.value)} />
                  <button className="btn sm" onClick={() => loadFilesPane(localDir, fileDeviceId, deviceDir)}>打开</button>
                </div>
                <div style={{ maxHeight: 500, overflowY: 'auto' }}>
                  <table className="table">
                    <tbody>
                      {localFiles.map((f) => (
                        <tr key={f.path}>
                          <td style={{ cursor: f.isDir ? 'pointer' : 'default', display: 'flex', alignItems: 'center', gap: 8 }} onClick={() => { if (f.isDir) { setLocalDir(f.path); loadFilesPane(f.path, fileDeviceId, deviceDir) } }}>
                            {f.isDir ? <IconFolder size={14} /> : <IconFile size={14} />}
                            <span>{f.name}</span>
                          </td>
                          <td style={{ textAlign: 'right' }}>
                            {!f.isDir && (
                              <button className="btn sm" onClick={async () => {
                                const targets = onlineSelected.length > 0 ? onlineSelected : (fileDeviceId ? [fileDeviceId] : [])
                                if (targets.length === 0) return notify('请先选择目标安卓设备')
                                const items = targets.map((id) => ({ deviceId: id, localPath: f.path, remotePath: `${deviceDir.replace(/\/$/, '')}/${f.name}` }))
                                await api.pushFiles(items)
                                notify(`已推送 ${f.name} 到 ${targets.length} 台设备`)
                                loadFilesPane(localDir, fileDeviceId, deviceDir)
                              }}>推到手机</button>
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
                  <button className="btn sm" onClick={() => loadFilesPane(localDir, fileDeviceId, deviceDir)}>刷新</button>
                </div>
                <div style={{ maxHeight: 500, overflowY: 'auto' }}>
                  <table className="table">
                    <tbody>
                      {deviceFiles.map((f) => (
                        <tr key={f.path}>
                          <td style={{ cursor: f.isDir ? 'pointer' : 'default', display: 'flex', alignItems: 'center', gap: 8 }} onClick={() => { if (f.isDir) { setDeviceDir(f.path); loadFilesPane(localDir, fileDeviceId, f.path) } }}>
                            {f.isDir ? <IconFolder size={14} /> : <IconFile size={14} />}
                            <span>{f.name}</span>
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
              <input className="input" placeholder="按设备 ID 过滤日志…" value={logFilter} onChange={(e) => setLogFilter(e.target.value)} />
              <button className="btn sm danger" onClick={async () => { await api.clearLogs(); setLogs([]) }}><IconTrash size={13} /> 清空日志</button>
            </div>
            <div className="content">
              <div className="log-box">
                {logs.length === 0 ? (
                  <div style={{ color: 'var(--text-2)' }}>暂无实时日志…</div>
                ) : logs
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

        {tab === 'cloud' && (
          <div className="content">
            <div className="panel-grid">
              <div className="panel">
                <strong>AGOV Server 云端联机与授权</strong>
                <div style={{ color: 'var(--text-1)', fontSize: 12 }}>
                  支持单机免登录本地运行；登录云端服务器后自动上报在线设备统计、同步套餐配额与卡密续期。
                </div>
                <input
                  className="input"
                  placeholder="云端服务地址，如 http://127.0.0.1:18880"
                  value={cloud.serverUrl}
                  onChange={(e) => setCloud({ ...cloud, serverUrl: e.target.value })}
                />
                {!cloud.token ? (
                  <>
                    <input className="input" placeholder="账号" value={loginUser} onChange={(e) => setLoginUser(e.target.value)} />
                    <input className="input" type="password" placeholder="密码" value={loginPass} onChange={(e) => setLoginPass(e.target.value)} />
                    <button className="btn primary" onClick={async () => {
                      try {
                        const c = await api.cloudLogin(cloud.serverUrl, loginUser, loginPass)
                        setCloud(c)
                        notify(`已登录云端账号：${c.username}`)
                      } catch (err) {
                        notify(String(err))
                      }
                    }}>登录云端总控</button>
                  </>
                ) : (
                  <>
                    <div className="step-item"><span>当前账号</span><strong>{cloud.username} ({cloud.plan})</strong></div>
                    <div className="step-item"><span>最大在线设备配额</span><span>{cloud.maxDevices} 台</span></div>
                    <div className="step-item"><span>套餐到期时间</span><span>{cloud.expiresAt ? new Date(cloud.expiresAt).toLocaleDateString() : '-'}</span></div>
                    <div style={{ display: 'flex', gap: 8 }}>
                      <input className="input" style={{ flex: 1 }} placeholder="输入卡密 (AGOV-XXXX-...)" value={redeemCode} onChange={(e) => setRedeemCode(e.target.value)} />
                      <button className="btn primary" onClick={async () => {
                        try {
                          const c = await api.cloudRedeem(redeemCode)
                          setCloud(c)
                          setRedeemCode('')
                          notify('卡密兑换成功，套餐已更新')
                        } catch (err) {
                          notify(String(err))
                        }
                      }}>兑换卡密</button>
                    </div>
                    <button className="btn danger" onClick={async () => { setCloud(await api.cloudLogout()); notify('已退出云端登录') }}>退出登录</button>
                  </>
                )}
              </div>

              <div className="panel">
                <strong>FRP 公网中继与远程穿透配置</strong>
                <div style={{ color: 'var(--text-1)', fontSize: 12 }}>
                  对接云端 frps 动态鉴权，支持本地直连、机房被控端（暴露本机 USB/Wi-Fi 手机到公网）与异地主控端模式。
                </div>
                <input
                  className="input"
                  placeholder="当前电脑节点名称"
                  value={cloud.nodeName || ''}
                  onChange={(e) => setCloud({ ...cloud, nodeName: e.target.value })}
                />
                <select className="input" value={cloud.relayMode || 'local'} onChange={(e) => setCloud({ ...cloud, relayMode: e.target.value })}>
                  <option value="local">本地直连模式（USB / 局域网）</option>
                  <option value="host">机房被控端（通过 frps 映射本机手机到公网）</option>
                  <option value="viewer">异地主控端（通过 frps 远程控制机房手机）</option>
                </select>
                <div style={{ display: 'flex', gap: 8 }}>
                  <button className="btn" onClick={async () => {
                    const c = await api.cloudSettings(cloud.serverUrl, cloud.nodeName || '', cloud.relayMode || 'local')
                    setCloud(c)
                    notify('节点配置已保存')
                  }}>保存节点配置</button>
                  <button className="btn primary" onClick={async () => {
                    try {
                      const c = await api.cloudRelayTicket()
                      setCloud(c)
                      notify(`已申请动态中转票据 (${c.frpsAddr})`)
                    } catch (err) {
                      notify(String(err))
                    }
                  }}>申请 FRP 中转票据</button>
                </div>
                {cloud.frpTicket && (
                  <>
                    <div className="step-item"><span>frps 中转节点</span><span>{cloud.frpsAddr}</span></div>
                    <div className="step-item"><span>动态通行证</span><span style={{ fontFamily: 'monospace' }}>{cloud.frpTicket}</span></div>
                  </>
                )}
              </div>
            </div>
          </div>
        )}
      </main>

      {/* 大屏实时单控窗口（支持物理屏 + 虚拟屏切换 & SDK 原生中文输入） */}
      {controlDevice && (() => {
        const liveDev = devices.find((x) => x.id === controlDevice.id) || controlDevice
        const displays = liveDev.displays && liveDev.displays.length > 0
          ? liveDev.displays
          : [{ displayId: 0, name: '物理主屏', width: liveDev.width, height: liveDev.height, virtual: false }]
        return (
          <div className="modal-backdrop" onClick={() => setControlDevice(null)}>
            <div className="modal control-modal" onClick={(e) => e.stopPropagation()}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span className="status-dot online" />
                  <strong>{liveDev.alias || liveDev.model || liveDev.id}</strong>
                  <span className={`badge ${liveDev.platform === 'ios' ? 'ios' : ''}`}>{liveDev.platform.toUpperCase()}</span>
                  {syncEnabled && <span className="badge online">同步控 {sendTargets(liveDev.id).length} 台</span>}
                </div>
                <div style={{ display: 'flex', gap: 6 }}>
                  {!recStatus.recording ? (
                    <button className="btn sm" onClick={() => api.startRecorder(liveDev.id).then(setRecStatus)}><IconRecord size={12} /> 录制</button>
                  ) : (
                    <button className="btn sm danger" onClick={async () => {
                      const name = window.prompt('保存录制脚本名称：', `录制 ${new Date().toLocaleTimeString()}`)
                      await api.stopRecorder(name || '')
                      setRecorded((await api.recorder()).scripts || [])
                      notify('录制脚本已保存')
                    }}><IconStop size={12} /> 停止 ({recStatus.stepCount}步)</button>
                  )}
                  <button className="btn icon-only" onClick={() => setControlDevice(null)}><IconClose /></button>
                </div>
              </div>

              {/* 物理屏 / 虚拟屏切换栏 */}
              <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
                {displays.map((dp) => (
                  <button
                    key={dp.displayId}
                    className={`btn sm ${controlDisplayId === dp.displayId ? 'primary' : ''}`}
                    onClick={() => setControlDisplayId(dp.displayId)}
                  >
                    {dp.name || (dp.displayId === 0 ? '物理主屏' : `虚拟屏 #${dp.displayId}`)}
                  </button>
                ))}
                {liveDev.platform === 'android' && (
                  <button
                    className="btn sm"
                    onClick={async () => {
                      const pkg = window.prompt('新建虚拟屏 — 可选填要打开的 App 包名（留空仅创建空虚拟屏）：', '')
                      if (pkg === null) return
                      try {
                        const info = await api.createVDisplay(liveDev.id, pkg.trim())
                        setDevices(await api.devices())
                        setControlDisplayId(info.displayId)
                        notify(`已创建虚拟屏 #${info.displayId}`)
                      } catch (err) {
                        notify(String(err))
                      }
                    }}
                  >
                    + 新建虚拟屏
                  </button>
                )}
                {controlDisplayId > 0 && liveDev.platform === 'android' && (
                  <button
                    className="btn sm danger"
                    onClick={async () => {
                      await api.destroyVDisplay(liveDev.id, controlDisplayId)
                      setControlDisplayId(0)
                      setDevices(await api.devices())
                      notify('已关闭虚拟屏')
                    }}
                  >
                    关闭当前虚拟屏
                  </button>
                )}
              </div>

              <div className="control-body">
                <div className="control-screen">
                  <VideoPlayer
                    deviceId={liveDev.id}
                    displayId={controlDisplayId}
                    profile="control"
                    active={true}
                    interactive={true}
                    onTap={(x, y) => dispatchInput(liveDev.id, { action: 'tap', displayId: controlDisplayId, x, y })}
                    onSwipe={(x, y, x2, y2, durationMs) =>
                      dispatchInput(liveDev.id, { action: 'swipe', displayId: controlDisplayId, x, y, x2, y2, durationMs })
                    }
                    onText={(text) => dispatchInput(liveDev.id, { action: 'text', displayId: controlDisplayId, x: 0, y: 0, text })}
                    onKey={(key) => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key })}
                  />
                </div>

                <div className="control-keys">
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'home' })}><IconHome size={14} /> Home</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'back' })}><IconBack size={14} /> 返回</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'recent' })}><IconLayers size={14} /> 多任务</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'power' })}><IconPower size={14} /> 电源</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'vol_up' })}>音量 +</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'vol_down' })}>音量 -</button>
                  <button className="btn sm primary" onClick={() => {
                    const txt = window.prompt('输入中文/英文文本（走 SDK 原生 IME）：')
                    if (txt) dispatchInput(liveDev.id, { action: 'text', displayId: controlDisplayId, x: 0, y: 0, text: txt })
                  }}>输入中文</button>
                </div>
              </div>
            </div>
          </div>
        )
      })()}

      {/* 一键烧录 / 新机接入向导 */}
      {provisionOpen && (
        <div className="modal-backdrop" onClick={() => !provisioning && setProvisionOpen(false)}>
          <div className="modal" style={{ width: 520 }} onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <IconZap size={17} />
                <strong style={{ fontSize: 15 }}>一键烧录 / 新机首次接入</strong>
              </div>
              <button className="btn icon-only" onClick={() => !provisioning && setProvisionOpen(false)}><IconClose /></button>
            </div>

            <div className="nav-tabs" style={{ alignSelf: 'flex-start' }}>
              <button className={`nav-tab ${provisionTab === 'android' ? 'active' : ''}`} onClick={() => setProvisionTab('android')}>
                Android 一键烧录 ({onlineAndroidIds.length} 台在线)
              </button>
              <button className={`nav-tab ${provisionTab === 'ios' ? 'active' : ''}`} onClick={() => setProvisionTab('ios')}>
                iPhone 接入 (AGScript 8820)
              </button>
            </div>

            {provisionTab === 'android' ? (
              <>
                <div style={{ color: 'var(--text-1)', fontSize: 12, lineHeight: 1.5 }}>
                  新手机首次插上 USB 后点一次「一键烧录」，自动初始化 AGOV 运行目录并配置 24 小时挂机最佳环境（默认作用于已勾选设备，未勾选则作用于全部在线安卓机）。
                </div>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                  <label className="check-row">
                    <span>开启充电常亮（防锁屏黑屏断流）</span>
                    <input type="checkbox" checked={provisionOpts.stayAwake} onChange={(e) => setProvisionOpts({ ...provisionOpts, stayAwake: e.target.checked })} />
                  </label>
                  <label className="check-row">
                    <span>关闭系统过渡动画（提速省电）</span>
                    <input type="checkbox" checked={provisionOpts.disableAnim} onChange={(e) => setProvisionOpts({ ...provisionOpts, disableAnim: e.target.checked })} />
                  </label>
                  <label className="check-row">
                    <span>调低屏幕亮度（防 24 小时发热烧屏）</span>
                    <input type="checkbox" checked={provisionOpts.lowBrightness} onChange={(e) => setProvisionOpts({ ...provisionOpts, lowBrightness: e.target.checked })} />
                  </label>
                  <label className="check-row">
                    <span>静音媒体音量</span>
                    <input type="checkbox" checked={provisionOpts.muteMedia} onChange={(e) => setProvisionOpts({ ...provisionOpts, muteMedia: e.target.checked })} />
                  </label>
                  <label className="check-row">
                    <span>开启无线网络 ADB（支持拔线 Wi-Fi 控机）</span>
                    <input type="checkbox" checked={provisionOpts.enableWifiAdb} onChange={(e) => setProvisionOpts({ ...provisionOpts, enableWifiAdb: e.target.checked })} />
                  </label>
                </div>

                {provisionResults.length > 0 && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6, maxHeight: 180, overflowY: 'auto' }}>
                    {provisionResults.map((r) => (
                      <div key={r.deviceId} style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                        <div style={{ fontSize: 12, fontWeight: 600, color: r.ok ? '#86efac' : '#fca5a5' }}>
                          设备 {r.deviceId} ({r.abi}) {r.wifiIp ? `· 无线 ${r.wifiIp}` : ''}
                        </div>
                        {r.steps.map((st, idx) => (
                          <div key={idx} className="step-item">
                            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                              {st.ok ? <IconCheck size={13} /> : <IconClose size={13} />}
                              {st.name}
                            </span>
                            <span style={{ color: st.ok ? 'var(--text-1)' : '#fca5a5' }}>{st.detail}</span>
                          </div>
                        ))}
                      </div>
                    ))}
                  </div>
                )}

                <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
                  <button className="btn" disabled={provisioning} onClick={() => setProvisionOpen(false)}>关闭</button>
                  <button className="btn primary" disabled={provisioning} onClick={() => handleProvision()}>
                    <IconZap /> {provisioning ? '正在烧录中…' : '开始一键烧录'}
                  </button>
                </div>
              </>
            ) : (
              <>
                <div style={{ color: 'var(--text-1)', fontSize: 12, lineHeight: 1.6 }}>
                  1. 用巨魔（TrollStore）在 iPhone 安装 <strong>AGScript.ipa</strong>（只需装一次）；<br />
                  2. 打开 AGScript 确认首页显示「宿主已连接」，查看页面上的局域网地址；<br />
                  3. 在下方填入地址点击接入即可。
                </div>
                <input className="input" placeholder="局域网地址，例如 192.168.10.165:8820" value={iosHost} onChange={(e) => setIosHost(e.target.value)} />
                <input className="input" placeholder="设备备注名（例如 iPhone 16.5）" value={iosAlias} onChange={(e) => setIosAlias(e.target.value)} />
                <input className="input" placeholder="Token（如无留空）" value={iosToken} onChange={(e) => setIosToken(e.target.value)} />
                <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
                  <button className="btn" onClick={() => setProvisionOpen(false)}>取消</button>
                  <button className="btn primary" onClick={handleAddIOS}><IconCheck /> 测试并接入 iPhone</button>
                </div>
              </>
            )}
          </div>
        </div>
      )}

      {toast && <div className="toast">{toast}</div>}
    </div>
  )
}
