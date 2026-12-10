import React, { useEffect, useMemo, useState } from 'react'
import VideoPlayer from './components/VideoPlayer'
import AudioPlayer from './components/AudioPlayer'
import {
  IconBack,
  IconCheck,
  IconClose,
  IconCode,
  IconEdit,
  IconFile,
  IconFolder,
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

type ModalKind = null | 'provision' | 'scripts' | 'files' | 'ops' | 'logs' | 'cloud'

export default function App() {
  const [sideMode, setSideMode] = useState<'all' | 'group'>('group')
  const [sideCollapsed, setSideCollapsed] = useState(false)
  const [groups, setGroups] = useState<DeviceGroup[]>([])
  const [activeGroup, setActiveGroup] = useState<string>('default')
  const [searchText, setSearchText] = useState('')
  const [devices, setDevices] = useState<Device[]>([])
  const [selectedIds, setSelectedIds] = useState<string[]>([])

  const [syncEnabled, setSyncEnabled] = useState(false)
  const [smallTouch, setSmallTouch] = useState(false)
  const [zoomPct, setZoomPct] = useState(80)
  const [jitterMs] = useState(50)

  const [activeModal, setActiveModal] = useState<ModalKind>(null)
  const [controlDevice, setControlDevice] = useState<Device | null>(null)
  const [controlDisplayId, setControlDisplayId] = useState(0)
  const [audioEnabled, setAudioEnabled] = useState(false)

  // Provision / Onboarding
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

  // Scripts / Recorder / Files / Logs / Cloud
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
  const [cloud, setCloud] = useState<CloudConfig>({ serverUrl: 'http://127.0.0.1:18880', relayMode: 'local' })
  const [loginUser, setLoginUser] = useState('admin')
  const [loginPass, setLoginPass] = useState('admin123')
  const [redeemCode, setRedeemCode] = useState('')
  const [toast, setToast] = useState('')

  const notify = (msg: string) => {
    setToast(msg)
    setTimeout(() => setToast((cur) => (cur === msg ? '' : cur)), 3200)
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
    const q = searchText.trim().toLowerCase()
    return devices.filter((d) => {
      if (sideMode === 'group' && activeGroup !== 'all' && d.groupId !== activeGroup) return false
      if (q && !`${d.id} ${d.model} ${d.alias || ''}`.toLowerCase().includes(q)) return false
      return true
    })
  }, [devices, sideMode, activeGroup, searchText])

  const onlineCount = devices.filter((d) => d.online).length
  const offlineCount = devices.length - onlineCount
  const onlineSelected = useMemo(
    () => selectedIds.filter((id) => devices.find((d) => d.id === id && d.online)),
    [selectedIds, devices],
  )
  const onlineAndroidIds = useMemo(
    () => devices.filter((d) => d.online && d.platform === 'android').map((d) => d.id),
    [devices],
  )
  const allChecked = filteredDevices.length > 0 && filteredDevices.every((d) => selectedIds.includes(d.id))

  const cardWidth = Math.round(200 * (zoomPct / 100))
  const cardHeight = Math.round(cardWidth * 2.08)

  const toggleSelect = (id: string) => {
    setSelectedIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]))
  }

  const toggleSelectAll = () => {
    if (allChecked) setSelectedIds([])
    else setSelectedIds(filteredDevices.map((d) => d.id))
  }

  const sendTargets = (masterId: string) => {
    if (!syncEnabled) return [masterId]
    return Array.from(new Set([masterId, ...onlineSelected]))
  }

  const dispatchInput = async (masterId: string, input: NormalizedInput) => {
    const targets = sendTargets(masterId)
    await api.syncInput(targets, { ...input, jitterMs: syncEnabled ? jitterMs : 0, offsetPct: syncEnabled ? 0.005 : 0 })
  }

  const handleProvision = async (targetIds?: string[]) => {
    const ids = targetIds && targetIds.length > 0 ? targetIds : (onlineSelected.length > 0 ? onlineSelected : onlineAndroidIds)
    if (ids.length === 0) {
      notify('未检测到在线安卓 USB 设备，请先插稳数据线并点「扫描设备」')
      return
    }
    setProvisioning(true)
    setProvisionResults([])
    try {
      const res = await api.provision(ids, provisionOpts)
      setProvisionResults(res)
      const okCount = res.filter((r) => r.ok).length
      notify(`一键烧录完成：${okCount}/${res.length} 台设备已就绪`)
    } catch (err) {
      notify(String(err))
    } finally {
      setProvisioning(false)
    }
  }

  const handleQuickAction = async (action: string, params?: Record<string, unknown>) => {
    if (onlineSelected.length === 0) return notify('请先勾选至少一台在线设备')
    const res = await api.quickAction(onlineSelected, action, params)
    const errCount = Object.keys(res.errors || {}).length
    notify(errCount === 0 ? `已向 ${onlineSelected.length} 台设备执行成功` : `完成，${errCount} 台报错`)
  }

  const openFilesModal = async () => {
    setActiveModal('files')
    try {
      setLocalFiles(await api.listLocalFiles(localDir))
      const targetDev = fileDeviceId || devices.find((d) => d.online && d.platform === 'android')?.id || ''
      if (targetDev) {
        setFileDeviceId(targetDev)
        setDeviceFiles(await api.listDeviceFiles(targetDev, deviceDir))
      }
    } catch (err) {
      notify(String(err))
    }
  }

  return (
    <div className="ailin-shell">
      <div className="ailin-body">
        {/* Left Collapsible Sidebar (1:1 Ailin layout) */}
        <aside className={`ailin-side ${sideCollapsed ? 'collapsed' : ''}`}>
          {!sideCollapsed && (
            <>
              <div className="side-seg">
                <button className={sideMode === 'all' ? 'active' : ''} onClick={() => setSideMode('all')}>全部</button>
                <button className={sideMode === 'group' ? 'active' : ''} onClick={() => setSideMode('group')}>分组</button>
              </div>
              <div className="side-list">
                {sideMode === 'all' ? (
                  filteredDevices.length === 0 ? (
                    <div style={{ textAlign: 'center', color: 'var(--text-2)', padding: 24 }}>暂无设备</div>
                  ) : filteredDevices.map((d) => (
                    <div key={d.id} className={`side-group ${selectedIds.includes(d.id) ? 'active' : ''}`} onClick={() => toggleSelect(d.id)}>
                      <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, overflow: 'hidden' }}>
                        <span className={`status-dot ${d.online ? 'online' : 'offline'}`} />
                        <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{d.alias || d.model || d.id}</span>
                      </span>
                      <span style={{ color: 'var(--text-2)' }}>{d.platform === 'ios' ? 'iOS' : 'AND'}</span>
                    </div>
                  ))
                ) : (
                  groups.map((g) => {
                    const cnt = devices.filter((d) => d.groupId === g.id).length
                    return (
                      <div key={g.id} className={`side-group ${activeGroup === g.id ? 'active' : ''}`} onClick={() => setActiveGroup(g.id)}>
                        <span>▾ {g.name}</span>
                        <span style={{ color: 'var(--text-2)' }}>({cnt})</span>
                      </div>
                    )
                  })
                )}
              </div>
              <div className="side-foot">
                <button className="btn" onClick={async () => {
                  const name = window.prompt('输入新分组名称：')
                  if (!name?.trim()) return
                  await api.createGroup(name.trim())
                  setGroups(await api.groups())
                }}>+ 新建分组</button>
              </div>
            </>
          )}
          <button className="side-collapse-btn" onClick={() => setSideCollapsed(!sideCollapsed)} title={sideCollapsed ? '展开侧栏' : '收起侧栏'}>
            {sideCollapsed ? '›' : '‹'}
          </button>
        </aside>

        {/* Right Main Area */}
        <div className="ailin-main">
          {/* Top Single Compact Toolbar (1:1 Ailin layout) */}
          <header className="ailin-toolbar">
            <div className="tb-left">
              <input className="search-box" placeholder="搜索设备..." value={searchText} onChange={(e) => setSearchText(e.target.value)} />
              <div className="tb-sep" />
              <button className={`btn ${allChecked ? 'active-toggle' : ''}`} onClick={toggleSelectAll}>
                <input type="checkbox" checked={allChecked} readOnly style={{ pointerEvents: 'none' }} /> 全选
              </button>
              <button className={`btn ${syncEnabled ? 'active-toggle' : ''}`} onClick={() => setSyncEnabled(!syncEnabled)}>
                <IconSync size={13} /> 键鼠同步
              </button>
              <button className={`btn ${smallTouch ? 'active-toggle' : ''}`} onClick={() => setSmallTouch(!smallTouch)}>
                <IconPhone size={13} /> 小屏触控
              </button>
              <div className="tb-sep" />
              <button className="btn" onClick={openFilesModal}><IconFolder size={13} /> 上传文件</button>
              <button className="btn" onClick={() => setActiveModal('ops')}><IconLayers size={13} /> 应用操作</button>
              <button className="btn" onClick={() => setActiveModal('scripts')}><IconCode size={13} /> 脚本指令</button>
              <button className="btn" onClick={() => setActiveModal('logs')}><IconTerminal size={13} /> 日志 ({logs.length})</button>
              <button className="btn" onClick={async () => { setDevices(await api.refreshDevices()); notify('已扫描设备') }}>
                <IconRefresh size={13} /> 扫描设备
              </button>
              <button className="btn primary" onClick={() => { setProvisionResults([]); setActiveModal('provision') }}>
                <IconZap size={13} /> 一键烧录
              </button>
              <div className="tb-sep" />
              <div className="zoom-stepper">
                <button onClick={() => setZoomPct((z) => Math.max(50, z - 10))}>-</button>
                <span>{zoomPct}%</span>
                <button onClick={() => setZoomPct((z) => Math.min(140, z + 10))}>+</button>
              </div>
            </div>

            <div className="user-pill" onClick={() => setActiveModal('cloud')} title="云端总控与 FRP 中继配置">
              <div className="user-avatar">{(cloud.username || 'A')[0].toUpperCase()}</div>
              <span>{cloud.username || '单机模式'}</span>
              <span style={{ color: 'var(--text-2)' }}>▾</span>
            </div>
          </header>

          {/* Main Dark Canvas (Device Cards + Ailin "+ 扫描添加" card) */}
          <div className="ailin-canvas">
            <div className="wall-grid">
              {filteredDevices.map((d) => (
                <div key={d.id} className={`device-card ${selectedIds.includes(d.id) ? 'selected' : ''}`} style={{ width: cardWidth }}>
                  <div className="card-head">
                    <label style={{ display: 'flex', alignItems: 'center', gap: 5, cursor: 'pointer', overflow: 'hidden' }}>
                      <input type="checkbox" checked={selectedIds.includes(d.id)} onChange={() => toggleSelect(d.id)} />
                      <span className={`status-dot ${d.online ? 'online' : 'offline'}`} />
                      <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{d.alias || d.model || d.id}</span>
                    </label>
                    <span style={{ color: 'var(--text-2)', fontSize: 10 }}>{d.platform === 'ios' ? 'iOS' : d.transport.toUpperCase()}</span>
                  </div>

                  <div
                    className="screen-box"
                    onClick={() => {
                      if (!smallTouch && d.online) {
                        setControlDisplayId(0)
                        setAudioEnabled(false)
                        setControlDevice(d)
                      }
                    }}
                    onDoubleClick={() => {
                      if (d.online) {
                        setControlDisplayId(0)
                        setAudioEnabled(false)
                        setControlDevice(d)
                      }
                    }}
                    title={smallTouch ? '小屏触控已开：单击控屏，双击放大' : '点击打开大屏 H.264 视频流'}
                  >
                    {d.online ? (
                      <VideoPlayer
                        deviceId={d.id}
                        profile="wall"
                        active={!controlDevice}
                        interactive={smallTouch}
                        onTap={(x, y) => dispatchInput(d.id, { action: 'tap', displayId: 0, x, y })}
                        onSwipe={(x, y, x2, y2, durationMs) => dispatchInput(d.id, { action: 'swipe', displayId: 0, x, y, x2, y2, durationMs })}
                      />
                    ) : (
                      <span style={{ color: 'var(--text-2)' }}>离线</span>
                    )}
                  </div>

                  <div className="card-foot">
                    <span>{d.runningScript ? `运行: ${d.runningScript}` : `${d.width}×${d.height}`}</span>
                    <div style={{ display: 'flex', gap: 4 }}>
                      <button className="btn icon-only" title="一键烧录" onClick={() => { setProvisionResults([]); setActiveModal('provision'); handleProvision([d.id]) }}><IconZap size={12} /></button>
                      <button className="btn icon-only" title="改备注" onClick={async () => {
                        const a = window.prompt('备注名：', d.alias || d.model || d.id)
                        if (a !== null) { await api.updateDevice(d.id, { alias: a.trim() }); setDevices(await api.devices()) }
                      }}><IconEdit size={12} /></button>
                    </div>
                  </div>
                </div>
              ))}

              {/* Exact Ailin "+ 扫描添加" card */}
              <div className="add-device-card" style={{ width: Math.max(120, Math.round(cardWidth * 0.65)), height: Math.max(210, Math.round(cardHeight * 0.62)) }} onClick={() => { setProvisionResults([]); setActiveModal('provision') }}>
                <div className="plus-body">+</div>
                <div className="plus-foot">扫描添加</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Bottom Thin Status Bar (1:1 Ailin layout) */}
      <footer className="ailin-statusbar">
        <span>在线设备:<span className="sb-pill green">{onlineCount}</span></span>
        <span>离线设备:<span className="sb-pill red">{offlineCount}</span></span>
        <span>选中设备:<span className="sb-pill blue">{selectedIds.length}</span></span>
        <span>版本: <strong>4.0.0</strong></span>
        <span>服务端地址:<span className="sb-pill blue">{cloud.serverUrl} ({cloud.token ? '已联机' : '单机模式'})</span></span>
        <span>视频引擎: <strong style={{ color: '#4ade80' }}>SDK H.264 + AAC</strong></span>
        <span style={{ marginLeft: 'auto' }}>
          套餐: {cloud.plan || '本地版'}
          <span className="sb-pill amber" onClick={() => setActiveModal('cloud')}>{cloud.token ? '账号管理' : '去登录'}</span>
        </span>
      </footer>

      {/* Big Screen Control Modal (v4 SDK H.264 Video + AAC Audio + Virtual Display Switcher + Chinese IME) */}
      {controlDevice && (() => {
        const liveDev = devices.find((x) => x.id === controlDevice.id) || controlDevice
        const displays = liveDev.displays && liveDev.displays.length > 0
          ? liveDev.displays
          : [{ displayId: 0, name: '物理主屏', width: liveDev.width, height: liveDev.height, virtual: false }]
        return (
          <div className="modal-backdrop" onClick={() => { setAudioEnabled(false); setControlDevice(null) }}>
            <div className="modal control-modal" onClick={(e) => e.stopPropagation()}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span className="status-dot online" />
                  <strong>{liveDev.alias || liveDev.model || liveDev.id}</strong>
                  <span className="sb-pill blue">{liveDev.platform.toUpperCase()}</span>
                  {syncEnabled && <span className="sb-pill green">同步控 {sendTargets(liveDev.id).length} 台</span>}
                </div>
                <div style={{ display: 'flex', gap: 6 }}>
                  {liveDev.platform === 'android' && (
                    <button className={`btn sm ${audioEnabled ? 'active-toggle' : ''}`} onClick={() => setAudioEnabled(!audioEnabled)}>
                      {audioEnabled ? '声音: 开' : '开启声音'}
                    </button>
                  )}
                  {!recStatus.recording ? (
                    <button className="btn sm" onClick={() => api.startRecorder(liveDev.id).then(setRecStatus)}><IconRecord size={11} /> 录制</button>
                  ) : (
                    <button className="btn sm danger" onClick={async () => {
                      const name = window.prompt('保存录制名称：', `录制 ${new Date().toLocaleTimeString()}`)
                      await api.stopRecorder(name || '')
                      setRecorded((await api.recorder()).scripts || [])
                      notify('录制已保存')
                    }}><IconStop size={11} /> 停止 ({recStatus.stepCount})</button>
                  )}
                  <button className="btn icon-only" onClick={() => { setAudioEnabled(false); setControlDevice(null) }}><IconClose size={13} /></button>
                </div>
              </div>

              <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                {displays.map((dp) => (
                  <button key={dp.displayId} className={`btn sm ${controlDisplayId === dp.displayId ? 'primary' : ''}`} onClick={() => setControlDisplayId(dp.displayId)}>
                    {dp.name || (dp.displayId === 0 ? '物理主屏' : `虚拟屏 #${dp.displayId}`)}
                  </button>
                ))}
                {liveDev.platform === 'android' && (
                  <button className="btn sm" onClick={async () => {
                    const pkg = window.prompt('可选填 App 包名（留空开空虚拟屏）：', '')
                    if (pkg === null) return
                    try {
                      const info = await api.createVDisplay(liveDev.id, pkg.trim())
                      setDevices(await api.devices())
                      setControlDisplayId(info.displayId)
                    } catch (err) { notify(String(err)) }
                  }}>+ 新建虚拟屏</button>
                )}
                {controlDisplayId > 0 && liveDev.platform === 'android' && (
                  <button className="btn sm danger" onClick={async () => {
                    await api.destroyVDisplay(liveDev.id, controlDisplayId)
                    setControlDisplayId(0)
                    setDevices(await api.devices())
                  }}>关闭虚拟屏</button>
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
                    onSwipe={(x, y, x2, y2, durationMs) => dispatchInput(liveDev.id, { action: 'swipe', displayId: controlDisplayId, x, y, x2, y2, durationMs })}
                    onText={(text) => dispatchInput(liveDev.id, { action: 'text', displayId: controlDisplayId, x: 0, y: 0, text })}
                    onKey={(key) => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key })}
                  />
                  <AudioPlayer deviceId={liveDev.id} enabled={audioEnabled} />
                </div>
                <div className="control-keys">
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'home' })}><IconHome size={13} /> Home</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'back' })}><IconBack size={13} /> 返回</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'recent' })}><IconLayers size={13} /> 多任务</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'power' })}><IconPower size={13} /> 电源</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'vol_up' })}>音量 +</button>
                  <button className="btn sm" onClick={() => dispatchInput(liveDev.id, { action: 'key', displayId: controlDisplayId, x: 0, y: 0, key: 'vol_down' })}>音量 -</button>
                  <button className="btn sm primary" onClick={() => {
                    const txt = window.prompt('输入中文/英文文本（SDK 原生 IME）：')
                    if (txt) dispatchInput(liveDev.id, { action: 'text', displayId: controlDisplayId, x: 0, y: 0, text: txt })
                  }}>输入中文</button>
                </div>
              </div>
            </div>
          </div>
        )
      })()}

      {/* Provision / Add iPhone Modal */}
      {activeModal === 'provision' && (
        <div className="modal-backdrop" onClick={() => !provisioning && setActiveModal(null)}>
          <div className="modal" style={{ width: 500 }} onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <strong>一键烧录 / 扫描添加设备</strong>
              <button className="btn icon-only" onClick={() => !provisioning && setActiveModal(null)}><IconClose size={13} /></button>
            </div>
            <div className="side-seg" style={{ margin: 0 }}>
              <button className={provisionTab === 'android' ? 'active' : ''} onClick={() => setProvisionTab('android')}>Android 一键烧录 ({onlineAndroidIds.length})</button>
              <button className={provisionTab === 'ios' ? 'active' : ''} onClick={() => setProvisionTab('ios')}>iPhone 接入 (8820)</button>
            </div>
            {provisionTab === 'android' ? (
              <>
                <label className="check-row"><span>开启充电常亮（防锁屏）</span><input type="checkbox" checked={provisionOpts.stayAwake} onChange={(e) => setProvisionOpts({ ...provisionOpts, stayAwake: e.target.checked })} /></label>
                <label className="check-row"><span>关闭过渡动画（提速省电）</span><input type="checkbox" checked={provisionOpts.disableAnim} onChange={(e) => setProvisionOpts({ ...provisionOpts, disableAnim: e.target.checked })} /></label>
                <label className="check-row"><span>低亮度省电（防发热）</span><input type="checkbox" checked={provisionOpts.lowBrightness} onChange={(e) => setProvisionOpts({ ...provisionOpts, lowBrightness: e.target.checked })} /></label>
                <label className="check-row"><span>静音媒体</span><input type="checkbox" checked={provisionOpts.muteMedia} onChange={(e) => setProvisionOpts({ ...provisionOpts, muteMedia: e.target.checked })} /></label>
                {provisionResults.length > 0 && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 5, maxHeight: 160, overflowY: 'auto' }}>
                    {provisionResults.map((r) => (
                      <div key={r.deviceId}>
                        <div style={{ fontWeight: 600, color: r.ok ? '#4ade80' : '#fca5a5', marginBottom: 4 }}>{r.deviceId} ({r.abi}) {r.wifiIp || ''}</div>
                        {r.steps.map((st, i) => (
                          <div key={i} className="step-item">
                            <span>{st.ok ? <IconCheck size={12} /> : <IconClose size={12} />} {st.name}</span>
                            <span style={{ color: st.ok ? 'var(--text-1)' : '#fca5a5' }}>{st.detail}</span>
                          </div>
                        ))}
                      </div>
                    ))}
                  </div>
                )}
                <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
                  <button className="btn" onClick={() => setActiveModal(null)}>关闭</button>
                  <button className="btn primary" disabled={provisioning} onClick={() => handleProvision()}>{provisioning ? '烧录中…' : '开始一键烧录'}</button>
                </div>
              </>
            ) : (
              <>
                <input className="input" placeholder="192.168.10.165:8820" value={iosHost} onChange={(e) => setIosHost(e.target.value)} />
                <input className="input" placeholder="备注名称" value={iosAlias} onChange={(e) => setIosAlias(e.target.value)} />
                <input className="input" placeholder="Token（可选）" value={iosToken} onChange={(e) => setIosToken(e.target.value)} />
                <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
                  <button className="btn" onClick={() => setActiveModal(null)}>取消</button>
                  <button className="btn primary" onClick={async () => {
                    const res = await api.addIOS(iosHost, iosToken, iosAlias)
                    setDevices(await api.devices())
                    notify(res.warning ? `已保存（暂未连上：${res.warning}）` : '已接入 iPhone')
                    if (!res.warning) setActiveModal(null)
                  }}>连接 iPhone</button>
                </div>
              </>
            )}
          </div>
        </div>
      )}

      {/* Quick Ops Modal */}
      {activeModal === 'ops' && (
        <div className="modal-backdrop" onClick={() => setActiveModal(null)}>
          <div className="modal" style={{ width: 420 }} onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <strong>批量应用与运维操作（已选 {onlineSelected.length} 台）</strong>
              <button className="btn icon-only" onClick={() => setActiveModal(null)}><IconClose size={13} /></button>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8 }}>
              <button className="btn" onClick={() => handleQuickAction('screen_off')}><IconMoon size={13} /> 息屏挂机</button>
              <button className="btn" onClick={() => handleQuickAction('screen_on')}><IconSun size={13} /> 唤醒亮屏</button>
              <button className="btn" onClick={() => handleQuickAction('clear_bg')}><IconLayers size={13} /> 清理后台</button>
              <button className="btn" onClick={() => handleQuickAction('reboot')}><IconPower size={13} /> 重启设备</button>
              <button className="btn" onClick={() => handleQuickAction('wifi_adb')}><IconWifi size={13} /> 开启网络ADB</button>
              <button className="btn" onClick={() => { const u = window.prompt('输入网址：', 'https://'); if (u) handleQuickAction('open_url', { url: u }) }}>打开网址</button>
              <button className="btn" onClick={() => handleQuickAction('open_dev')}>开发者选项</button>
              <button className="btn" onClick={() => handleQuickAction('open_acc')}>无障碍服务</button>
            </div>
          </div>
        </div>
      )}

      {/* Scripts & Recorder Modal */}
      {activeModal === 'scripts' && (
        <div className="modal-backdrop" onClick={() => setActiveModal(null)}>
          <div className="modal" style={{ width: 760 }} onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <strong>脚本指令中心（.agpkg + 操作录制）</strong>
              <div style={{ display: 'flex', gap: 8 }}>
                <label className="btn primary sm" style={{ cursor: 'pointer' }}>
                  导入 .agpkg
                  <input type="file" accept=".agpkg,.zip" style={{ display: 'none' }} onChange={async (e) => {
                    const f = e.target.files?.[0]; if (!f) return
                    await api.uploadScript(f); setScripts(await api.scripts()); notify(`已导入 ${f.name}`); e.target.value = ''
                  }} />
                </label>
                <button className="btn danger sm" onClick={() => api.stopDevices(onlineSelected).then(() => notify('已停止脚本'))}>停止脚本</button>
                <button className="btn icon-only" onClick={() => setActiveModal(null)}><IconClose size={13} /></button>
              </div>
            </div>
            <textarea className="input" rows={2} value={paramText} onChange={(e) => setParamText(e.target.value)} placeholder="全局参数 JSON" />
            <table className="table">
              <thead><tr><th>脚本</th><th>版本</th><th>平台</th><th>操作</th></tr></thead>
              <tbody>
                {scripts.map((s) => (
                  <tr key={s.id}>
                    <td>{s.name}</td><td>{s.version}</td><td>{(s.platforms || []).join(', ')}</td>
                    <td style={{ display: 'flex', gap: 6 }}>
                      <button className="btn sm primary" onClick={async () => {
                        if (onlineSelected.length === 0) return notify('请先勾选设备')
                        await api.runBatch(s.id, onlineSelected, JSON.parse(paramText || '{}'))
                        notify('已下发运行'); setActiveModal('logs')
                      }}><IconPlay size={11} /> 运行</button>
                      <button className="btn sm danger" onClick={async () => { await api.deleteScript(s.id); setScripts(await api.scripts()) }}><IconTrash size={11} /></button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            <strong>录制回放 ({recorded.length})</strong>
            <table className="table">
              <tbody>
                {recorded.map((r) => (
                  <tr key={r.id}>
                    <td>{r.name}</td><td>{r.steps?.length || 0} 步</td>
                    <td style={{ textAlign: 'right' }}>
                      <button className="btn sm primary" onClick={async () => {
                        if (onlineSelected.length === 0) return notify('请先勾选设备')
                        await api.replayRecorder(r.id, onlineSelected, jitterMs); notify(`正在回放 ${r.name}`)
                      }}>群控回放</button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Files Modal */}
      {activeModal === 'files' && (
        <div className="modal-backdrop" onClick={() => setActiveModal(null)}>
          <div className="modal" style={{ width: 820 }} onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <strong>批量文件上传与管理</strong>
              <button className="btn icon-only" onClick={() => setActiveModal(null)}><IconClose size={13} /></button>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
              <div>
                <div style={{ display: 'flex', gap: 6, marginBottom: 8 }}>
                  <input className="input" style={{ flex: 1 }} placeholder="本机路径" value={localDir} onChange={(e) => setLocalDir(e.target.value)} />
                  <button className="btn sm" onClick={async () => setLocalFiles(await api.listLocalFiles(localDir))}>打开</button>
                </div>
                <div style={{ maxHeight: 380, overflowY: 'auto' }}>
                  <table className="table"><tbody>
                    {localFiles.map((f) => (
                      <tr key={f.path}>
                        <td style={{ cursor: f.isDir ? 'pointer' : 'default' }} onClick={async () => { if (f.isDir) { setLocalDir(f.path); setLocalFiles(await api.listLocalFiles(f.path)) } }}>
                          {f.isDir ? <IconFolder size={13} /> : <IconFile size={13} />} {f.name}
                        </td>
                        <td style={{ textAlign: 'right' }}>
                          {!f.isDir && <button className="btn sm" onClick={async () => {
                            const targets = onlineSelected.length > 0 ? onlineSelected : (fileDeviceId ? [fileDeviceId] : [])
                            if (targets.length === 0) return notify('请先选设备')
                            await api.pushFiles(targets.map((id) => ({ deviceId: id, localPath: f.path, remotePath: `${deviceDir.replace(/\/$/, '')}/${f.name}` })))
                            notify(`已推送到 ${targets.length} 台设备`)
                          }}>推送</button>}
                        </td>
                      </tr>
                    ))}
                  </tbody></table>
                </div>
              </div>
              <div>
                <div style={{ display: 'flex', gap: 6, marginBottom: 8 }}>
                  <input className="input" style={{ flex: 1 }} value={deviceDir} onChange={(e) => setDeviceDir(e.target.value)} />
                  <button className="btn sm" onClick={async () => fileDeviceId && setDeviceFiles(await api.listDeviceFiles(fileDeviceId, deviceDir))}>刷新</button>
                </div>
                <div style={{ maxHeight: 380, overflowY: 'auto' }}>
                  <table className="table"><tbody>
                    {deviceFiles.map((f) => (
                      <tr key={f.path}>
                        <td style={{ cursor: f.isDir ? 'pointer' : 'default' }} onClick={async () => { if (f.isDir && fileDeviceId) { setDeviceDir(f.path); setDeviceFiles(await api.listDeviceFiles(fileDeviceId, f.path)) } }}>
                          {f.isDir ? <IconFolder size={13} /> : <IconFile size={13} />} {f.name}
                        </td>
                        <td style={{ textAlign: 'right', color: 'var(--text-2)' }}>{f.isDir ? '' : `${f.size} B`}</td>
                      </tr>
                    ))}
                  </tbody></table>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Logs Modal */}
      {activeModal === 'logs' && (
        <div className="modal-backdrop" onClick={() => setActiveModal(null)}>
          <div className="modal" style={{ width: 760 }} onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <strong>实时运行日志 ({logs.length})</strong>
              <div style={{ display: 'flex', gap: 8 }}>
                <button className="btn sm danger" onClick={async () => { await api.clearLogs(); setLogs([]) }}>清空</button>
                <button className="btn icon-only" onClick={() => setActiveModal(null)}><IconClose size={13} /></button>
              </div>
            </div>
            <div className="log-box">
              {logs.map((l, i) => <div key={i} className={`log-line ${l.level}`}>[{new Date(l.ts).toLocaleTimeString()}] [{l.deviceId}] {l.message}</div>)}
            </div>
          </div>
        </div>
      )}

      {/* Cloud Server & FRP Modal */}
      {activeModal === 'cloud' && (
        <div className="modal-backdrop" onClick={() => setActiveModal(null)}>
          <div className="modal" style={{ width: 480 }} onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <strong>AGOV Server 云端总控与 FRP 中继</strong>
              <button className="btn icon-only" onClick={() => setActiveModal(null)}><IconClose size={13} /></button>
            </div>
            <input className="input" value={cloud.serverUrl} onChange={(e) => setCloud({ ...cloud, serverUrl: e.target.value })} placeholder="http://127.0.0.1:18880" />
            {!cloud.token ? (
              <>
                <input className="input" value={loginUser} onChange={(e) => setLoginUser(e.target.value)} placeholder="账号" />
                <input className="input" type="password" value={loginPass} onChange={(e) => setLoginPass(e.target.value)} placeholder="密码" />
                <button className="btn primary" onClick={async () => {
                  try { setCloud(await api.cloudLogin(cloud.serverUrl, loginUser, loginPass)); notify('云端登录成功') } catch (e) { notify(String(e)) }
                }}>登录云端总控</button>
              </>
            ) : (
              <>
                <div className="step-item"><span>当前账号</span><strong>{cloud.username} ({cloud.plan})</strong></div>
                <div className="step-item"><span>设备配额</span><span>{cloud.maxDevices} 台</span></div>
                <div style={{ display: 'flex', gap: 6 }}>
                  <input className="input" style={{ flex: 1 }} value={redeemCode} onChange={(e) => setRedeemCode(e.target.value)} placeholder="输入卡密兑换" />
                  <button className="btn primary" onClick={async () => { try { setCloud(await api.cloudRedeem(redeemCode)); setRedeemCode(''); notify('兑换成功') } catch (e) { notify(String(e)) } }}>兑换</button>
                </div>
                <div style={{ display: 'flex', gap: 8 }}>
                  <button className="btn" style={{ flex: 1 }} onClick={async () => { try { setCloud(await api.cloudRelayTicket()); notify('已申请 FRP 票据') } catch (e) { notify(String(e)) } }}>申请 FRP 中转票据</button>
                  <button className="btn danger" onClick={async () => { setCloud(await api.cloudLogout()); notify('已退出') }}>退出登录</button>
                </div>
                {cloud.frpTicket && <div className="step-item"><span>FRP 票据</span><span style={{ fontFamily: 'monospace' }}>{cloud.frpTicket}</span></div>}
              </>
            )}
          </div>
        </div>
      )}

      {toast && <div className="toast">{toast}</div>}
    </div>
  )
}
