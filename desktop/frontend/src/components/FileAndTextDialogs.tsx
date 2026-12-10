import React, { useEffect, useMemo, useState } from 'react'
import { api, Device, FileEntry } from '../api'

export function FileManagerAndDistributeDialog({
  devices,
  initialDeviceId,
  onClose,
  onToast,
}: {
  devices: Device[]
  initialDeviceId?: string
  onClose: () => void
  onToast: (msg: string) => void
}) {
  const [tab, setTab] = useState<'dual' | 'distribute'>('dual')
  const [localDir, setLocalDir] = useState('')
  const [localFiles, setLocalFiles] = useState<FileEntry[]>([])
  const [selectedLocal, setSelectedLocal] = useState<string[]>([])
  const [deviceId, setDeviceId] = useState(initialDeviceId || devices[0]?.id || '')
  const [remoteDir, setRemoteDir] = useState('/sdcard/Download')
  const [remoteFiles, setRemoteFiles] = useState<FileEntry[]>([])
  const [assignMap, setAssignMap] = useState<Record<string, FileEntry>>({})
  const [busy, setBusy] = useState(false)

  const loadLocal = async (dir: string) => {
    try {
      const list = await api.listLocalFiles(dir)
      setLocalFiles(list)
      setSelectedLocal([])
    } catch (e) {
      onToast((e as Error).message)
    }
  }

  const loadRemote = async (id: string, dir: string) => {
    if (!id) return
    try {
      const list = await api.listDeviceFiles(id, dir)
      setRemoteFiles(list)
    } catch (e) {
      onToast((e as Error).message)
    }
  }

  useEffect(() => {
    loadLocal(localDir)
  }, [localDir])

  useEffect(() => {
    if (deviceId) loadRemote(deviceId, remoteDir)
  }, [deviceId, remoteDir])

  const uploadSelected = async () => {
    if (selectedLocal.length === 0) return onToast('请先在左侧选择要上传的本地文件')
    const targets = tab === 'dual' ? (deviceId ? [deviceId] : []) : devices.map((d) => d.id)
    if (targets.length === 0) return onToast('没有目标设备')
    setBusy(true)
    try {
      const items = targets.flatMap((did) =>
        selectedLocal.map((lp) => {
          const name = lp.split(/[/\\]/).pop() || 'file'
          return { deviceId: did, localPath: lp, remotePath: `${remoteDir.replace(/\/$/, '')}/${name}` }
        }),
      )
      const res = await api.pushFiles(items)
      const errCnt = Object.keys(res.errors || {}).length
      onToast(errCnt === 0 ? `上传完成：共 ${items.length} 项` : `上传完成，其中 ${errCnt} 项失败`)
      if (deviceId) loadRemote(deviceId, remoteDir)
    } catch (e) {
      onToast((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  const randomAssign = () => {
    const filesOnly = localFiles.filter((f) => !f.isDir)
    if (filesOnly.length === 0) return onToast('右侧当前目录没有可分配的文件')
    const shuffled = [...filesOnly].sort(() => Math.random() - 0.5)
    const next: Record<string, FileEntry> = {}
    devices.forEach((d, idx) => {
      next[d.id] = shuffled[idx % shuffled.length]
    })
    setAssignMap(next)
  }

  const runDistribute = async () => {
    const items = Object.entries(assignMap).map(([did, f]) => ({
      deviceId: did,
      localPath: f.path,
      remotePath: `${remoteDir.replace(/\/$/, '')}/${f.name}`,
    }))
    if (items.length === 0) return onToast('请先为设备分配文件或点击「随机分配」')
    setBusy(true)
    try {
      const res = await api.pushFiles(items)
      const errCnt = Object.keys(res.errors || {}).length
      onToast(errCnt === 0 ? `已向 ${items.length} 台设备完成一对一分发` : `分发完成，失败 ${errCnt} 台`)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 920, maxWidth: '95vw', height: 600 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">文件管理 & 批量分发</div>
          <div className="form-row">
            <button className={`btn btn-sm ${tab === 'dual' ? 'btn-primary' : ''}`} onClick={() => setTab('dual')}>
              双栏文件管理
            </button>
            <button className={`btn btn-sm ${tab === 'distribute' ? 'btn-primary' : ''}`} onClick={() => setTab('distribute')}>
              一对一拖拽分发 ({devices.length} 台)
            </button>
            <button className="btn btn-sm" onClick={onClose}>关闭</button>
          </div>
        </div>

        {tab === 'dual' ? (
          <div className="dual-pane">
            <div className="pane-col">
              <div className="pane-head">
                <span>本地电脑</span>
                <div className="form-row" style={{ gap: 4 }}>
                  <input
                    className="input"
                    style={{ width: 220 }}
                    placeholder="输入目录路径回车，如 D:\"
                    value={localDir}
                    onChange={(e) => setLocalDir(e.target.value)}
                    onKeyDown={(e) => e.key === 'Enter' && loadLocal(localDir)}
                  />
                  <button className="btn btn-sm btn-primary" disabled={busy} onClick={uploadSelected}>
                    上传到设备 ({selectedLocal.length})
                  </button>
                </div>
              </div>
              <div className="pane-list">
                {localFiles.map((f) => (
                  <div
                    key={f.path}
                    className={`file-row ${selectedLocal.includes(f.path) ? 'selected' : ''}`}
                    onClick={() => {
                      if (f.isDir) return
                      setSelectedLocal((prev) =>
                        prev.includes(f.path) ? prev.filter((x) => x !== f.path) : [...prev, f.path],
                      )
                    }}
                    onDoubleClick={() => f.isDir && setLocalDir(f.path)}
                  >
                    <span>{f.isDir ? '[夹] ' : ''}{f.name}</span>
                    <span className="muted">{f.isDir ? '目录' : `${(f.size / 1024).toFixed(1)} KB`}</span>
                  </div>
                ))}
              </div>
            </div>

            <div className="pane-col">
              <div className="pane-head">
                <select className="input" style={{ width: 170 }} value={deviceId} onChange={(e) => setDeviceId(e.target.value)}>
                  {devices.map((d) => (
                    <option key={d.id} value={d.id}>
                      {d.deviceNo ? `#${d.deviceNo} ` : ''}{d.alias || d.model || d.id}
                    </option>
                  ))}
                </select>
                <input
                  className="input"
                  style={{ width: 190 }}
                  value={remoteDir}
                  onChange={(e) => setRemoteDir(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && loadRemote(deviceId, remoteDir)}
                />
                <button className="btn btn-sm" onClick={() => loadRemote(deviceId, remoteDir)}>刷新</button>
              </div>
              <div className="pane-list">
                {remoteFiles.map((f) => (
                  <div
                    key={f.path}
                    className="file-row"
                    onDoubleClick={() => f.isDir && setRemoteDir(f.path)}
                  >
                    <span>{f.isDir ? '[夹] ' : ''}{f.name}</span>
                    <span className="muted">{f.isDir ? '目录' : `${(f.size / 1024).toFixed(1)} KB`}</span>
                  </div>
                ))}
              </div>
            </div>
          </div>
        ) : (
          <div className="dual-pane">
            <div className="pane-col">
              <div className="pane-head">
                <span>设备列表 ({devices.length})</span>
                <button className="btn btn-sm btn-primary" disabled={busy} onClick={runDistribute}>
                  {busy ? '分发中…' : '开始分发'}
                </button>
              </div>
              <div className="pane-list">
                {devices.map((d) => {
                  const assigned = assignMap[d.id]
                  return (
                    <div
                      key={d.id}
                      className="file-row"
                      onDragOver={(e) => e.preventDefault()}
                      onDrop={(e) => {
                        e.preventDefault()
                        const p = e.dataTransfer.getData('text/plain')
                        const f = localFiles.find((x) => x.path === p)
                        if (f) setAssignMap((m) => ({ ...m, [d.id]: f }))
                      }}
                    >
                      <span>{d.deviceNo ? `#${d.deviceNo} ` : ''}{d.alias || d.model || d.id}</span>
                      <span className={assigned ? 'accent-text' : 'muted'}>
                        {assigned ? assigned.name : '拖拽右侧文件到此处'}
                      </span>
                    </div>
                  )
                })}
              </div>
            </div>

            <div className="pane-col">
              <div className="pane-head">
                <span>待分配文件</span>
                <div className="form-row" style={{ gap: 4 }}>
                  <input
                    className="input"
                    style={{ width: 200 }}
                    placeholder="本地文件夹路径"
                    value={localDir}
                    onChange={(e) => setLocalDir(e.target.value)}
                    onKeyDown={(e) => e.key === 'Enter' && loadLocal(localDir)}
                  />
                  <button className="btn btn-sm btn-primary" onClick={randomAssign}>随机分配</button>
                </div>
              </div>
              <div className="pane-list">
                {localFiles.map((f) => (
                  <div
                    key={f.path}
                    className="file-row"
                    draggable={!f.isDir}
                    onDragStart={(e) => e.dataTransfer.setData('text/plain', f.path)}
                    onDoubleClick={() => f.isDir && setLocalDir(f.path)}
                  >
                    <span>{f.isDir ? '[夹] ' : ''}{f.name}</span>
                    <span className="muted">{f.isDir ? '双击进入' : '可拖拽'}</span>
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export function TextDistributeDialog({
  devices,
  onClose,
  onToast,
}: {
  devices: Device[]
  onClose: () => void
  onToast: (msg: string) => void
}) {
  const [rawText, setRawText] = useState('')
  const [linesPerDevice, setLinesPerDevice] = useState(1)
  const [delimiter, setDelimiter] = useState('')
  const [colIndex, setColIndex] = useState(0)
  const [mode, setMode] = useState<'input' | 'file'>('input')
  const [savePath, setSavePath] = useState('/sdcard/Download/agov_text.txt')
  const [busy, setBusy] = useState(false)

  const parsedLines = useMemo(() => {
    const lines = rawText
      .split(/\r?\n/)
      .map((s) => s.trim())
      .filter(Boolean)
    if (!delimiter) return lines
    return lines.map((line) => {
      const parts = line.split(delimiter)
      return (parts[colIndex] ?? '').trim()
    })
  }, [rawText, delimiter, colIndex])

  const preview = useMemo(() => {
    const n = Math.max(1, linesPerDevice)
    return devices.map((d, idx) => {
      const chunk = parsedLines.slice(idx * n, (idx + 1) * n)
      return { device: d, text: chunk.join('\n'), count: chunk.length }
    })
  }, [devices, parsedLines, linesPerDevice])

  const run = async () => {
    const items = preview.filter((p) => p.text).map((p) => ({ deviceId: p.device.id, text: p.text }))
    if (items.length === 0) return onToast('请先在右侧输入要分发的文本')
    setBusy(true)
    try {
      const res = await api.distributeText(items, mode, savePath)
      const errCnt = Object.keys(res.errors || {}).length
      onToast(errCnt === 0 ? `已成功分发文本到 ${items.length} 台设备` : `分发完成，失败 ${errCnt} 台`)
      onClose()
    } catch (e) {
      onToast((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 880, maxWidth: '94vw', height: 580 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">文本分发 — 已选中 {devices.length} 台设备</div>
          <button className="btn btn-sm" onClick={onClose}>关闭</button>
        </div>
        <div className="dual-pane">
          <div className="pane-col">
            <div className="pane-head">
              <span>设备预览 ({preview.filter((x) => x.count > 0).length}/{devices.length})</span>
              <span className="muted" style={{ fontSize: 11 }}>
                需要 {devices.length * Math.max(1, linesPerDevice)} 行，当前 {parsedLines.length} 行
              </span>
            </div>
            <div className="pane-list">
              {preview.map((p) => (
                <div key={p.device.id} className="text-preview-row">
                  <div className="text-preview-dev">
                    {p.device.deviceNo ? `#${p.device.deviceNo} ` : ''}
                    {p.device.alias || p.device.model || p.device.id}
                  </div>
                  <div className="text-preview-val mono">{p.text || '(无内容)'}</div>
                </div>
              ))}
            </div>
          </div>

          <div className="pane-col" style={{ padding: 12, gap: 10 }}>
            <div className="form-row">
              <span className="muted" style={{ fontSize: 12 }}>每台行数：</span>
              <input
                type="number"
                min={1}
                className="input"
                style={{ width: 70 }}
                value={linesPerDevice}
                onChange={(e) => setLinesPerDevice(Math.max(1, parseInt(e.target.value, 10) || 1))}
              />
              <span className="muted" style={{ fontSize: 12 }}>分隔符：</span>
              <input
                className="input"
                style={{ width: 90 }}
                placeholder="如 ----"
                value={delimiter}
                onChange={(e) => setDelimiter(e.target.value)}
              />
              {delimiter && (
                <select className="input" style={{ width: 95 }} value={colIndex} onChange={(e) => setColIndex(Number(e.target.value))}>
                  {[0, 1, 2, 3, 4].map((i) => (
                    <option key={i} value={i}>第 {i + 1} 列</option>
                  ))}
                </select>
              )}
            </div>
            <div className="form-row">
              <span className="muted" style={{ fontSize: 12 }}>分发模式：</span>
              <label className="chk-label">
                <input type="radio" checked={mode === 'input'} onChange={() => setMode('input')} />
                直接输入（v4 SDK 原生中文输入）
              </label>
              <label className="chk-label">
                <input type="radio" checked={mode === 'file'} onChange={() => setMode('file')} />
                保存到文件
              </label>
            </div>
            {mode === 'file' && (
              <input
                className="input"
                placeholder="手机保存路径，例如 /sdcard/Download/account.txt"
                value={savePath}
                onChange={(e) => setSavePath(e.target.value)}
              />
            )}
            <textarea
              className="input mono"
              style={{ flex: 1, resize: 'none' }}
              placeholder={'每行一条数据（支持账号----密码----Token），自动按顺序分给左侧各台设备'}
              value={rawText}
              onChange={(e) => setRawText(e.target.value)}
            />
            <div className="form-row" style={{ justifyContent: 'flex-end' }}>
              <button className="btn" onClick={onClose}>取消</button>
              <button className="btn btn-primary" disabled={busy} onClick={run}>
                {busy ? '分发中…' : '开始分发'}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
