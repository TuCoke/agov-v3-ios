import React, { useMemo, useState } from 'react'
import { api, Device, DeviceGroup, SavedCommand, ScriptRecord } from '../api'

export function BulkDeviceNoDialog({
  devices,
  onClose,
  onDone,
}: {
  devices: Device[]
  onClose: () => void
  onDone: (msg: string) => void
}) {
  const [startNo, setStartNo] = useState('1')
  const [values, setValues] = useState<Record<string, string>>(() => {
    const m: Record<string, string> = {}
    devices.forEach((d) => {
      m[d.id] = d.deviceNo ? String(d.deviceNo) : ''
    })
    return m
  })
  const [saving, setSaving] = useState(false)

  const fillSequential = () => {
    const s = parseInt(startNo, 10)
    if (isNaN(s) || s < 0 || s > 9999) return
    const next: Record<string, string> = {}
    devices.forEach((d, idx) => {
      next[d.id] = String(Math.min(9999, s + idx))
    })
    setValues(next)
  }

  const clearAll = () => {
    const next: Record<string, string> = {}
    devices.forEach((d) => (next[d.id] = '0'))
    setValues(next)
  }

  const save = async () => {
    setSaving(true)
    try {
      const items = devices.map((d) => {
        const n = parseInt(values[d.id] || '0', 10)
        return { id: d.id, update: { deviceNo: isNaN(n) ? 0 : Math.max(0, Math.min(9999, n)) } }
      })
      await api.batchUpdateDevices(items)
      onDone(`已更新 ${items.length} 台设备序号`)
      onClose()
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 560 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">批量修改序号（{devices.length} 台）</div>
          <button className="btn btn-sm" onClick={onClose}>关闭</button>
        </div>
        <div className="modal-body">
          <div className="form-row" style={{ marginBottom: 10 }}>
            <span className="muted" style={{ fontSize: 12 }}>起始序号 (0-9999)：</span>
            <input className="input" style={{ width: 90 }} value={startNo} onChange={(e) => setStartNo(e.target.value)} />
            <button className="btn btn-sm btn-primary" onClick={fillSequential}>连续填入</button>
            <button className="btn btn-sm" onClick={clearAll}>清空序号</button>
          </div>
          <div className="table-scroll">
            <table className="data-table">
              <thead>
                <tr>
                  <th>行号</th>
                  <th>设备</th>
                  <th>当前序号</th>
                  <th>新序号</th>
                </tr>
              </thead>
              <tbody>
                {devices.map((d, idx) => (
                  <tr key={d.id}>
                    <td>{idx + 1}</td>
                    <td>{d.alias || d.model || d.id}</td>
                    <td className="muted">{d.deviceNo || '-'}</td>
                    <td>
                      <input
                        className="input"
                        style={{ width: 90 }}
                        value={values[d.id] ?? ''}
                        onChange={(e) => setValues((m) => ({ ...m, [d.id]: e.target.value }))}
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
        <div className="modal-footer">
          <button className="btn" onClick={onClose}>取消</button>
          <button className="btn btn-primary" disabled={saving} onClick={save}>
            {saving ? '保存中…' : '保存'}
          </button>
        </div>
      </div>
    </div>
  )
}

export function BulkRemarkDialog({
  devices,
  onClose,
  onDone,
}: {
  devices: Device[]
  onClose: () => void
  onDone: (msg: string) => void
}) {
  const [prefix, setPrefix] = useState('')
  const [values, setValues] = useState<Record<string, string>>(() => {
    const m: Record<string, string> = {}
    devices.forEach((d) => {
      m[d.id] = d.alias || ''
    })
    return m
  })
  const [saving, setSaving] = useState(false)

  const fillWithNo = () => {
    const next: Record<string, string> = {}
    devices.forEach((d, idx) => {
      const no = d.deviceNo || idx + 1
      next[d.id] = `${prefix}${no}`
    })
    setValues(next)
  }

  const appendContent = () => {
    if (!prefix) return
    const next: Record<string, string> = {}
    devices.forEach((d) => {
      next[d.id] = `${values[d.id] || ''}${prefix}`
    })
    setValues(next)
  }

  const save = async () => {
    setSaving(true)
    try {
      const items = devices.map((d) => ({ id: d.id, update: { alias: values[d.id] ?? '' } }))
      await api.batchUpdateDevices(items)
      onDone(`已更新 ${items.length} 台设备备注`)
      onClose()
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 620 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">批量修改备注（{devices.length} 台）</div>
          <button className="btn btn-sm" onClick={onClose}>关闭</button>
        </div>
        <div className="modal-body">
          <div className="form-row" style={{ marginBottom: 10 }}>
            <input
              className="input"
              placeholder="前缀/追加内容，例如 抖音-"
              value={prefix}
              onChange={(e) => setPrefix(e.target.value)}
            />
            <button className="btn btn-sm btn-primary" onClick={fillWithNo}>填入序号</button>
            <button className="btn btn-sm" onClick={appendContent}>追加内容</button>
            <button
              className="btn btn-sm"
              onClick={() => {
                const next: Record<string, string> = {}
                devices.forEach((d) => (next[d.id] = ''))
                setValues(next)
              }}
            >
              清空
            </button>
          </div>
          <div className="table-scroll">
            <table className="data-table">
              <thead>
                <tr>
                  <th>设备 ID</th>
                  <th>当前备注</th>
                  <th>新备注（按回车切下一台）</th>
                </tr>
              </thead>
              <tbody>
                {devices.map((d, idx) => (
                  <tr key={d.id}>
                    <td className="mono">{d.deviceNo ? `#${d.deviceNo} ` : ''}{d.id}</td>
                    <td className="muted">{d.alias || d.model}</td>
                    <td>
                      <input
                        id={`remark-inp-${idx}`}
                        className="input"
                        value={values[d.id] ?? ''}
                        onChange={(e) => setValues((m) => ({ ...m, [d.id]: e.target.value }))}
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') {
                            document.getElementById(`remark-inp-${idx + 1}`)?.focus()
                          }
                        }}
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
        <div className="modal-footer">
          <button className="btn" onClick={onClose}>取消</button>
          <button className="btn btn-primary" disabled={saving} onClick={save}>
            {saving ? '保存中…' : '保存备注'}
          </button>
        </div>
      </div>
    </div>
  )
}

export function BootScriptDialog({
  devices,
  scripts,
  commands,
  onClose,
  onDone,
}: {
  devices: Device[]
  scripts: ScriptRecord[]
  commands: SavedCommand[]
  onClose: () => void
  onDone: (msg: string) => void
}) {
  const [selected, setSelected] = useState(devices[0]?.bootScript || '')
  const [saving, setSaving] = useState(false)

  const save = async () => {
    setSaving(true)
    try {
      await api.batchUpdateDevices(devices.map((d) => ({ id: d.id, update: { bootScript: selected } })))
      onDone(selected ? `已为 ${devices.length} 台设备设置开机脚本` : `已清空 ${devices.length} 台设备的开机脚本`)
      onClose()
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 460 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">开机脚本设置（{devices.length} 台）</div>
          <button className="btn btn-sm" onClick={onClose}>关闭</button>
        </div>
        <div className="modal-body">
          <p className="muted" style={{ fontSize: 12, marginTop: 0 }}>
            设备重新上线时自动触发该脚本或指令：
          </p>
          <select className="input" value={selected} onChange={(e) => setSelected(e.target.value)}>
            <option value="">不执行</option>
            {scripts.map((s) => (
              <option key={s.id} value={`script:${s.id}`}>
                [脚本包] {s.name} v{s.version}
              </option>
            ))}
            {commands.map((c) => (
              <option key={c.id} value={`cmd:${c.id}`}>
                [指令] {c.name}
              </option>
            ))}
          </select>
        </div>
        <div className="modal-footer">
          <button className="btn" onClick={onClose}>取消</button>
          <button className="btn btn-primary" disabled={saving} onClick={save}>
            应用
          </button>
        </div>
      </div>
    </div>
  )
}

export function OfflineDevicesDialog({
  devices,
  groups,
  onClose,
  onLocate,
}: {
  devices: Device[]
  groups: DeviceGroup[]
  onClose: () => void
  onLocate: (dev: Device) => void
}) {
  const [q, setQ] = useState('')
  const groupName = (id: string) => groups.find((g) => g.id === id)?.name || '默认分组'
  const offline = useMemo(() => {
    const list = devices.filter((d) => !d.online)
    if (!q.trim()) return list
    const kw = q.trim().toLowerCase()
    return list.filter(
      (d) =>
        d.id.toLowerCase().includes(kw) ||
        (d.alias || '').toLowerCase().includes(kw) ||
        (d.model || '').toLowerCase().includes(kw) ||
        String(d.deviceNo || '').includes(kw) ||
        groupName(d.groupId).toLowerCase().includes(kw),
    )
  }, [devices, q, groups])

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 620 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">离线设备（共 {devices.filter((d) => !d.online).length} 台）</div>
          <button className="btn btn-sm" onClick={onClose}>关闭</button>
        </div>
        <div className="modal-body">
          <div className="form-row" style={{ marginBottom: 10 }}>
            <input
              className="input"
              placeholder="搜索设备名称、序号或分组..."
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
            {q && <button className="btn btn-sm" onClick={() => setQ('')}>清空</button>}
          </div>
          {offline.length === 0 ? (
            <div className="muted" style={{ textAlign: 'center', padding: 28 }}>没有匹配的离线设备</div>
          ) : (
            <div className="table-scroll">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>序号</th>
                    <th>设备</th>
                    <th>所属分组</th>
                    <th>上次在线 / 原因</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  {offline.map((d) => (
                    <tr key={d.id}>
                      <td>{d.deviceNo || '-'}</td>
                      <td>{d.alias || d.model || d.id}</td>
                      <td>{groupName(d.groupId)}</td>
                      <td className="muted" style={{ fontSize: 11 }}>{d.lastError || d.lastSeen?.slice(0, 19).replace('T', ' ')}</td>
                      <td>
                        <button
                          className="btn btn-sm btn-primary"
                          onClick={() => {
                            onLocate(d)
                            onClose()
                          }}
                        >
                          定位
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
