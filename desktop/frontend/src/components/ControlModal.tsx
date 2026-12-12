import React, { useEffect, useMemo, useRef, useState } from 'react'
import { api, AppPackage, Device, GlobalSettings, KeyMappingItem, NormalizedInput, RecordedScript } from '../api'
import VideoPlayer from './VideoPlayer'
import AudioPlayer from './AudioPlayer'
import { TouchChannel } from '../utils/touchChannel'

export interface ControlWindowState {
  deviceId: string
  displayId: number
  x: number
  y: number
  pinned: boolean
  landscape: boolean
}

export function ControlModal({
  win,
  device,
  allDevices,
  syncEnabled,
  syncTargetIds,
  settings,
  onChangeWin,
  onClose,
  onRefreshDevices,
  onToast,
}: {
  win: ControlWindowState
  device: Device
  allDevices: Device[]
  syncEnabled: boolean
  syncTargetIds: string[]
  settings: GlobalSettings
  onChangeWin: (patch: Partial<ControlWindowState>) => void
  onClose: () => void
  onRefreshDevices: () => void
  onToast: (msg: string) => void
}) {
  const [audioOn, setAudioOn] = useState(settings.controlAudio)
  // inputReady=false 表示 FRP 通道正在切换/重连：暂停向手机发送输入并显示遮罩，
  // 避免用户点击后没有任何反应（设备仍 online，但触控链路尚未就绪）。
  const inputReady = device.inputReady !== false
  // 控屏期间 pin 住该设备的 FRP 隧道：防止被 LRU 淘汰或空闲回收，
  // 避免"正在操作时隧道被回收 → 画面卡住/触控失效"。关闭窗口时自动释放。
  useEffect(() => {
    if (device.platform !== 'android') return
    void api.pinDevice(device.id, true).catch(() => {})
    return () => {
      void api.pinDevice(device.id, false).catch(() => {})
    }
  }, [device.id, device.platform])
  const [textInput, setTextInput] = useState('')
  const [recording, setRecording] = useState(false)
  const [recordedScripts, setRecordedScripts] = useState<RecordedScript[]>([])
  const [showRecordPanel, setShowRecordPanel] = useState(false)
  const [replayLoops, setReplayLoops] = useState(1)
  const [replayJitter, setReplayJitter] = useState(150)

  const [keymapEnabled, setKeymapEnabled] = useState(false)
  const [keymapEditing, setKeymapEditing] = useState(false)
  const [keymapItems, setKeymapItems] = useState<KeyMappingItem[]>([
    { id: 'k-w', type: 'key', key: 'Space', x: 0.85, y: 0.82 },
    { id: 'k-stick', type: 'stick', key: 'WASD', x: 0.2, y: 0.78, radius: 0.1 },
  ])

  // Virtual display creation with searchable multi-select App picker
  const [showVDisplayPicker, setShowVDisplayPicker] = useState(false)
  const [vdApps, setVdApps] = useState<AppPackage[]>([])
  const [vdAppsLoading, setVdAppsLoading] = useState(false)
  const [vdAppSearch, setVdAppSearch] = useState('')
  const [vdIncludeSys, setVdIncludeSys] = useState(false)
  const [vdSelectedPkgs, setVdSelectedPkgs] = useState<string[]>([])
  const [vdCreating, setVdCreating] = useState(false)

  const filteredVdApps = useMemo(() => {
    if (!vdAppSearch.trim()) return vdApps
    const kw = vdAppSearch.trim().toLowerCase()
    return vdApps.filter((a) => a.label.toLowerCase().includes(kw) || a.packageName.toLowerCase().includes(kw))
  }, [vdApps, vdAppSearch])

  const loadVdApps = async (includeSys: boolean) => {
    setVdAppsLoading(true)
    try {
      const list = await api.listDeviceApps(device.id, includeSys)
      setVdApps(list)
    } catch (e) {
      onToast(`获取应用列表失败: ${(e as Error).message}`)
    } finally {
      setVdAppsLoading(false)
    }
  }

  const openVDisplayPicker = async () => {
    setShowVDisplayPicker(true)
    setVdAppSearch('')
    setVdSelectedPkgs([])
    await loadVdApps(vdIncludeSys)
  }

  const toggleVdPkg = (pkg: string) => {
    setVdSelectedPkgs((prev) => (prev.includes(pkg) ? prev.filter((x) => x !== pkg) : [...prev, pkg]))
  }

  const confirmCreateVDisplay = async () => {
    setVdCreating(true)
    try {
      if (vdSelectedPkgs.length === 0) {
        const info = await api.createVDisplay(device.id, '')
        setShowVDisplayPicker(false)
        onRefreshDevices()
        onChangeWin({ displayId: info.displayId })
        onToast(`已创建空白虚拟屏 #${info.displayId}`)
      } else {
        let lastId = win.displayId
        let okCnt = 0
        for (const pkg of vdSelectedPkgs) {
          const info = await api.createVDisplay(device.id, pkg)
          lastId = info.displayId
          okCnt++
        }
        setShowVDisplayPicker(false)
        onRefreshDevices()
        onChangeWin({ displayId: lastId })
        onToast(`已批量创建 ${okCnt} 个虚拟屏并自动启动所选应用`)
      }
    } catch (e) {
      onToast((e as Error).message)
    } finally {
      setVdCreating(false)
    }
  }

  const destroyVDisplay = async (displayId: number) => {
    if (!window.confirm(`确定销毁虚拟屏 #${displayId} 吗？`)) return
    try {
      await api.destroyVDisplay(device.id, displayId)
      if (win.displayId === displayId) {
        onChangeWin({ displayId: 0 })
      }
      onRefreshDevices()
      onToast(`已销毁虚拟屏 #${displayId}`)
    } catch (e) {
      onToast((e as Error).message)
    }
  }

  const dragRef = useRef<{ startX: number; startY: number; origX: number; origY: number } | null>(null)
  const targets = syncEnabled && syncTargetIds.length > 0 ? syncTargetIds : [device.id]

  // Persistent binary WebSocket touch channel (<20ms scrcpy-level feel); automatically bypassed when
  // script recording or multi-device anti-bot random jitter is active.
  // 持久化 16 字节二进制 WebSocket 触控通道（<20ms scrcpy 级跟手）；录制或开启群控随机风控延迟时自动走原接口。
  const touchChanRef = useRef<TouchChannel | null>(null)
  useEffect(() => {
    if (!device.online) return
    const ch = new TouchChannel(device.id, win.displayId, targets)
    touchChanRef.current = ch
    return () => {
      ch.close()
      if (touchChanRef.current === ch) touchChanRef.current = null
    }
  }, [device.id, device.online])

  useEffect(() => {
    touchChanRef.current?.setDisplayId(win.displayId)
  }, [win.displayId])

  useEffect(() => {
    touchChanRef.current?.setTargets(targets)
  }, [targets.join(',')])

  const useRealtimeTouch =
    !recording && !(syncEnabled && targets.length > 1 && (settings.syncDelayMaxMs > 0 || settings.syncOffsetPx > 0))

  const sendInput = async (input: Omit<NormalizedInput, 'displayId'>) => {
    const jitter =
      syncEnabled && targets.length > 1
        ? Math.max(settings.syncDelayMinMs, Math.min(settings.syncDelayMaxMs, settings.syncDelayMaxMs))
        : 0
    const offsetPct = syncEnabled && targets.length > 1 && settings.syncOffsetPx > 0 ? settings.syncOffsetPx / 1000 : 0
    await api.syncInput(targets, {
      ...input,
      displayId: win.displayId,
      jitterMs: jitter,
      offsetPct,
    })
  }

  const switchAdjacent = (delta: number) => {
    const online = allDevices.filter((d) => d.online)
    if (online.length <= 1) return
    const idx = online.findIndex((d) => d.id === device.id)
    const next = online[(idx + delta + online.length) % online.length]
    if (next) onChangeWin({ deviceId: next.id, displayId: 0 })
  }

  // System shortcuts & game key mapping listener
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.target as HTMLElement)?.tagName === 'INPUT' || (e.target as HTMLElement)?.tagName === 'TEXTAREA') return
      if (settings.shortcutPrev && e.key === settings.shortcutPrev) {
        e.preventDefault()
        switchAdjacent(-1)
        return
      }
      if (settings.shortcutNext && e.key === settings.shortcutNext) {
        e.preventDefault()
        switchAdjacent(1)
        return
      }
      if (settings.shortcutKeymap && e.key === settings.shortcutKeymap) {
        e.preventDefault()
        setKeymapEnabled((v) => !v)
        return
      }
      if (keymapEnabled && !keymapEditing) {
        const keyLower = e.key === ' ' ? 'Space' : e.key.toUpperCase()
        const hit = keymapItems.find((it) => it.type === 'key' && it.key.toUpperCase() === keyLower.toUpperCase())
        if (hit) {
          e.preventDefault()
          sendInput({ action: 'tap', x: hit.x, y: hit.y })
        }
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [device.id, allDevices, keymapEnabled, keymapEditing, keymapItems, settings])

  const loadRecorder = async () => {
    try {
      const r = await api.recorder()
      setRecording(r.status.recording && r.status.deviceId === device.id)
      setRecordedScripts(r.scripts || [])
    } catch {
      // ignore
    }
  }

  useEffect(() => {
    if (showRecordPanel) loadRecorder()
  }, [showRecordPanel])

  const toggleRecord = async () => {
    if (recording) {
      const name = window.prompt('保存录制脚本名称：', `录制_${new Date().toLocaleTimeString()}`)
      if (!name) return
      await api.stopRecorder(name)
      setRecording(false)
      await loadRecorder()
      onToast(`已保存录制脚本：${name}`)
    } else {
      await api.startRecorder(device.id)
      setRecording(true)
      onToast('开始录制点击与滑动操作…')
    }
  }

  const winW = win.landscape ? Math.round(settings.controlHeight * 1.15) : Math.round(settings.controlHeight * 0.52)
  const winH = win.landscape ? Math.round(settings.controlHeight * 0.66) : settings.controlHeight

  return (
    <div
      className={`ctrl-float-win ${win.pinned ? 'pinned' : ''}`}
      style={{ left: win.x, top: win.y, width: winW, height: winH }}
    >
      {/* Draggable Title Bar */}
      <div
        className="ctrl-win-head"
        onMouseDown={(e) => {
          dragRef.current = { startX: e.clientX, startY: e.clientY, origX: win.x, origY: win.y }
          const move = (ev: MouseEvent) => {
            if (!dragRef.current) return
            onChangeWin({
              x: Math.max(0, dragRef.current.origX + ev.clientX - dragRef.current.startX),
              y: Math.max(0, dragRef.current.origY + ev.clientY - dragRef.current.startY),
            })
          }
          const up = () => {
            dragRef.current = null
            window.removeEventListener('mousemove', move)
            window.removeEventListener('mouseup', up)
          }
          window.addEventListener('mousemove', move)
          window.addEventListener('mouseup', up)
        }}
      >
        <div className="ctrl-win-title">
          {device.deviceNo ? `#${device.deviceNo} ` : ''}
          {device.alias || device.model || device.id}
          {syncEnabled && targets.length > 1 ? ` · 同步(${targets.length})` : ''}
        </div>
        <div className="ctrl-win-actions" onMouseDown={(e) => e.stopPropagation()}>
          <button className="ctrl-icon-btn" title="上一台" onClick={() => switchAdjacent(-1)}>◀</button>
          <button className="ctrl-icon-btn" title="下一台" onClick={() => switchAdjacent(1)}>▶</button>
          <button className={`ctrl-icon-btn ${win.landscape ? 'active' : ''}`} title="旋转横竖屏" onClick={() => onChangeWin({ landscape: !win.landscape })}>↻</button>
          <button className={`ctrl-icon-btn ${win.pinned ? 'active' : ''}`} title="窗口置顶" onClick={() => onChangeWin({ pinned: !win.pinned })}>📌</button>
          <button className="ctrl-icon-btn close" title="关闭" onClick={onClose}>✕</button>
        </div>
      </div>

      {/* Virtual Display + Media Bar */}
      <div className="ctrl-subbar">
        <div className="ctrl-disp-tabs">
          {(device.displays || [{ displayId: 0, name: '主屏', virtual: false }]).map((dp) => (
            <span key={dp.displayId} className={`ctrl-chip-wrap ${win.displayId === dp.displayId ? 'active' : ''}`}>
              <button
                className={`ctrl-chip ${win.displayId === dp.displayId ? 'active' : ''}`}
                title={dp.appBundle ? `${dp.name} (${dp.appBundle})` : dp.name}
                onClick={() => onChangeWin({ displayId: dp.displayId })}
              >
                {dp.virtual
                  ? `虚#${dp.displayId}${dp.appBundle ? ' ' + dp.appBundle.split('.').pop() : ''}`
                  : '主屏'}
              </button>
              {dp.virtual && (
                <button
                  className="ctrl-chip-del"
                  title={`销毁虚拟屏 #${dp.displayId}`}
                  onClick={(e) => {
                    e.stopPropagation()
                    destroyVDisplay(dp.displayId)
                  }}
                >
                  ×
                </button>
              )}
            </span>
          ))}
          <button className="ctrl-chip" title="选择 App 创建虚拟屏" onClick={openVDisplayPicker}>+虚屏</button>
        </div>
        <div className="ctrl-disp-tabs">
          <button className={`ctrl-chip ${audioOn ? 'active' : ''}`} onClick={() => setAudioOn((v) => !v)}>
            {audioOn ? '声音开' : '声音关'}
          </button>
          <button className={`ctrl-chip ${recording ? 'danger' : ''}`} onClick={toggleRecord}>
            {recording ? '停止录制' : '录制'}
          </button>
          <button className={`ctrl-chip ${showRecordPanel ? 'active' : ''}`} onClick={() => setShowRecordPanel((v) => !v)}>
            回放
          </button>
          <button className={`ctrl-chip ${keymapEnabled ? 'active' : ''}`} onClick={() => setKeymapEnabled((v) => !v)}>
            映射
          </button>
          {keymapEnabled && (
            <button className={`ctrl-chip ${keymapEditing ? 'active' : ''}`} onClick={() => setKeymapEditing((v) => !v)}>
              编辑键位
            </button>
          )}
        </div>
      </div>

      {/* Screen Canvas + Optional Keymap Overlay */}
      <div className="ctrl-stage">
        <VideoPlayer
          deviceId={device.id}
          displayId={win.displayId}
          profile="control"
          active={device.online}
          interactive={!keymapEditing && inputReady}
          onTouchDown={(x, y) => (useRealtimeTouch ? Boolean(touchChanRef.current?.down(x, y)) : false)}
          onTouchMove={(x, y) => (useRealtimeTouch ? Boolean(touchChanRef.current?.move(x, y)) : false)}
          onTouchUp={(x, y) => (useRealtimeTouch ? Boolean(touchChanRef.current?.up(x, y)) : false)}
          onScroll={(deltaY) => (useRealtimeTouch ? Boolean(touchChanRef.current?.scroll(deltaY)) : false)}
          onTap={(x, y) => {
            if (useRealtimeTouch && touchChanRef.current?.tap(x, y)) return
            sendInput({ action: 'tap', x, y })
          }}
          onSwipe={(x1, y1, x2, y2, dur) => sendInput({ action: 'swipe', x: x1, y: y1, x2, y2, durationMs: dur })}
          onText={(t) => sendInput({ action: 'text', x: 0, y: 0, text: t })}
          onKey={(k) => {
            if (useRealtimeTouch && touchChanRef.current?.key(k)) return
            sendInput({ action: 'key', x: 0, y: 0, key: k })
          }}
        />
        <AudioPlayer deviceId={device.id} enabled={audioOn && device.online} />
        {/* 通道切换遮罩：输入链路未就绪时明确告知，并拦截点击（遮罩自身接收指针事件）。 */}
        {!inputReady && (
          <div className="ctrl-switching-mask">
            <div className="ctrl-switching-title">通道切换中…</div>
            <div className="ctrl-switching-sub">
              正在恢复{' '}
              {device.transportMode === 'stcp'
                ? 'STCP 中继'
                : device.transportMode === 'xtcp_only'
                  ? 'XTCP 直连'
                  : device.transportMode === 'xtcp+stcp'
                    ? 'XTCP/STCP 通道'
                    : 'FRP 通道'}
              ，请稍候
            </div>
          </div>
        )}

        {keymapEnabled && (
          <div
            className="keymap-layer"
            style={{ pointerEvents: keymapEditing ? 'auto' : 'none' }}
            onClick={(e) => {
              if (!keymapEditing) return
              const rect = e.currentTarget.getBoundingClientRect()
              const x = (e.clientX - rect.left) / rect.width
              const y = (e.clientY - rect.top) / rect.height
              const k = window.prompt('输入绑定的单个按键（如 Q / E / Space）：')
              if (k) {
                setKeymapItems((prev) => [...prev, { id: `k-${Date.now()}`, type: 'key', key: k.trim(), x, y }])
              }
            }}
          >
            {keymapItems.map((it) => (
              <div
                key={it.id}
                className={`keymap-badge ${it.type === 'stick' ? 'stick' : ''}`}
                style={{ left: `${it.x * 100}%`, top: `${it.y * 100}%` }}
                onClick={(e) => {
                  if (!keymapEditing) return
                  e.stopPropagation()
                  if (window.confirm(`删除按键映射 [${it.key}]？`)) {
                    setKeymapItems((prev) => prev.filter((x) => x.id !== it.id))
                  }
                }}
              >
                {it.key}
              </div>
            ))}
          </div>
        )}

        {showVDisplayPicker && (
          <div className="ctrl-drawer" style={{ maxHeight: 380 }}>
            <div className="form-row" style={{ justifyContent: 'space-between', marginBottom: 6 }}>
              <b style={{ fontSize: 12 }}>选择 App 创建虚拟屏幕（支持多选）</b>
              <button className="btn btn-sm" onClick={() => setShowVDisplayPicker(false)}>取消</button>
            </div>
            <div className="form-row" style={{ gap: 6, marginBottom: 6 }}>
              <input
                className="input"
                style={{ height: 26, fontSize: 12 }}
                placeholder="搜索应用中文名或包名，例如 抖音 / 微信..."
                value={vdAppSearch}
                onChange={(e) => setVdAppSearch(e.target.value)}
              />
              <label className="chk-label" style={{ fontSize: 11 }}>
                <input
                  type="checkbox"
                  checked={vdIncludeSys}
                  onChange={(e) => {
                    setVdIncludeSys(e.target.checked)
                    loadVdApps(e.target.checked)
                  }}
                />
                系统
              </label>
            </div>
            {vdSelectedPkgs.length > 0 && (
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4, marginBottom: 6 }}>
                {vdSelectedPkgs.map((pkg) => {
                  const item = vdApps.find((a) => a.packageName === pkg)
                  return (
                    <span key={pkg} className="ctrl-chip-wrap active" style={{ fontSize: 11 }}>
                      <span style={{ padding: '1px 6px', color: '#fff' }}>{item?.label || pkg.split('.').pop()}</span>
                      <button className="ctrl-chip-del" onClick={() => toggleVdPkg(pkg)}>×</button>
                    </span>
                  )
                })}
                <button className="btn btn-sm" style={{ padding: '1px 6px' }} onClick={() => setVdSelectedPkgs([])}>清空</button>
              </div>
            )}
            <div style={{ maxHeight: 190, overflowY: 'auto', display: 'flex', flexDirection: 'column', gap: 3, marginBottom: 8, border: '1px solid var(--border)', borderRadius: 6, padding: 4 }}>
              {vdAppsLoading ? (
                <div className="muted" style={{ padding: 14, textAlign: 'center', fontSize: 11 }}>正在从手机读取应用列表…</div>
              ) : filteredVdApps.length === 0 ? (
                <div className="muted" style={{ padding: 14, textAlign: 'center', fontSize: 11 }}>
                  未找到匹配应用（若刚升级客户端，请先点一次顶部「一键烧录」更新手机底座）
                </div>
              ) : (
                filteredVdApps.map((a) => {
                  const checked = vdSelectedPkgs.includes(a.packageName)
                  return (
                    <label
                      key={a.packageName}
                      className={`file-row ${checked ? 'selected' : ''}`}
                      style={{ padding: '4px 8px', gap: 8 }}
                    >
                      <span style={{ display: 'flex', alignItems: 'center', gap: 6, overflow: 'hidden' }}>
                        <input type="checkbox" checked={checked} onChange={() => toggleVdPkg(a.packageName)} />
                        <span style={{ fontSize: 12, fontWeight: 500, whiteSpace: 'nowrap' }}>{a.label}</span>
                      </span>
                      <span className="muted mono" style={{ fontSize: 10, overflow: 'hidden', textOverflow: 'ellipsis' }}>
                        {a.packageName}
                      </span>
                    </label>
                  )
                })
              )}
            </div>
            <button
              className="btn btn-sm btn-primary"
              style={{ width: '100%', justifyContent: 'center' }}
              disabled={vdCreating}
              onClick={confirmCreateVDisplay}
            >
              {vdCreating
                ? '正在创建虚拟屏…'
                : vdSelectedPkgs.length > 0
                  ? `批量创建 ${vdSelectedPkgs.length} 个虚拟屏并启动所选应用`
                  : '创建空白虚拟屏（未选应用）'}
            </button>
          </div>
        )}

        {showRecordPanel && (
          <div className="ctrl-drawer">
            <div className="form-row" style={{ marginBottom: 8 }}>
              <span style={{ fontSize: 12 }}>循环次数</span>
              <input type="number" className="input" style={{ width: 55 }} value={replayLoops} onChange={(e) => setReplayLoops(Math.max(1, Number(e.target.value) || 1))} />
              <span style={{ fontSize: 12 }}>随机抖动ms</span>
              <input type="number" className="input" style={{ width: 65 }} value={replayJitter} onChange={(e) => setReplayJitter(Math.max(0, Number(e.target.value) || 0))} />
            </div>
            {recordedScripts.length === 0 ? (
              <div className="muted" style={{ fontSize: 12 }}>暂无录制脚本，点击上方「录制」开始</div>
            ) : (
              recordedScripts.map((r) => (
                <div key={r.id} className="file-row" style={{ padding: '4px 6px' }}>
                  <span style={{ fontSize: 12 }}>{r.name} ({r.steps.length}步)</span>
                  <button
                    className="btn btn-sm btn-primary"
                    onClick={async () => {
                      for (let i = 0; i < replayLoops; i++) {
                        await api.replayRecorder(r.id, targets, replayJitter)
                      }
                      onToast(`已回放 ${r.name} 到 ${targets.length} 台设备`)
                    }}
                  >
                    回放
                  </button>
                </div>
              ))
            )}
          </div>
        )}
      </div>

      {/* Text Input + Android Hardware Navigation Bar */}
      <div className="ctrl-foot">
        <div className="form-row" style={{ gap: 4, width: '100%' }}>
          <input
            className="input"
            style={{ height: 26, fontSize: 12 }}
            placeholder="输入中文/文字回车直发手机..."
            value={textInput}
            onChange={(e) => setTextInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && textInput.trim()) {
                sendInput({ action: 'text', x: 0, y: 0, text: textInput.trim() })
                setTextInput('')
              }
            }}
          />
          <button
            className="btn btn-sm btn-primary"
            onClick={() => {
              if (!textInput.trim()) return
              sendInput({ action: 'text', x: 0, y: 0, text: textInput.trim() })
              setTextInput('')
            }}
          >
            发送
          </button>
        </div>
        <div className="ctrl-nav-row">
          <button className="ctrl-nav-btn" onClick={() => sendInput({ action: 'key', x: 0, y: 0, key: 'back' })}>返回</button>
          <button className="ctrl-nav-btn" onClick={() => sendInput({ action: 'key', x: 0, y: 0, key: 'home' })}>主页</button>
          <button className="ctrl-nav-btn" onClick={() => sendInput({ action: 'key', x: 0, y: 0, key: 'recent' })}>多任务</button>
          <button className="ctrl-nav-btn" onClick={() => sendInput({ action: 'key', x: 0, y: 0, key: 'vol_up' })}>音+</button>
          <button className="ctrl-nav-btn" onClick={() => sendInput({ action: 'key', x: 0, y: 0, key: 'vol_down' })}>音-</button>
          <button className="ctrl-nav-btn" onClick={() => sendInput({ action: 'key', x: 0, y: 0, key: 'power' })}>电源</button>
        </div>
      </div>
    </div>
  )
}
