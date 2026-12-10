import React, { useEffect, useMemo, useState } from 'react'
import { api, AppPackage, Device } from '../api'

export function AppOpsDialog({
  targetDevices,
  onClose,
  onToast,
}: {
  targetDevices: Device[]
  onClose: () => void
  onToast: (msg: string) => void
}) {
  const [apps, setApps] = useState<AppPackage[]>([])
  const [loading, setLoading] = useState(false)
  const [includeSys, setIncludeSys] = useState(false)
  const [q, setQ] = useState('')
  const [busyPkg, setBusyPkg] = useState('')

  const primary = targetDevices.find((d) => d.platform === 'android' && d.online) || targetDevices[0]

  const load = async () => {
    if (!primary) return
    setLoading(true)
    try {
      const list = await api.listDeviceApps(primary.id, includeSys)
      setApps(list)
    } catch (e) {
      onToast((e as Error).message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [primary?.id, includeSys])

  const filtered = useMemo(() => {
    if (!q.trim()) return apps
    const kw = q.trim().toLowerCase()
    return apps.filter((a) => a.packageName.toLowerCase().includes(kw) || a.label.toLowerCase().includes(kw))
  }, [apps, q])

  const doAction = async (action: 'launch' | 'stop' | 'clear' | 'uninstall', pkg: string) => {
    if (action === 'uninstall' && !window.confirm(`确定要从选中的 ${targetDevices.length} 台设备卸载 ${pkg} 吗？`)) return
    if (action === 'clear' && !window.confirm(`确定清除选中设备上 ${pkg} 的应用数据吗？`)) return
    setBusyPkg(pkg)
    try {
      const res = await api.runAppAction(
        targetDevices.map((d) => d.id),
        action,
        pkg,
      )
      const okCount = Object.values(res.results).filter((v) => !v.startsWith('失败')).length
      onToast(`操作完成：成功 ${okCount}/${targetDevices.length} 台`)
      if (action === 'uninstall') load()
    } catch (e) {
      onToast((e as Error).message)
    } finally {
      setBusyPkg('')
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 720, height: 560 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">应用操作 — 作用目标 {targetDevices.length} 台设备</div>
          <button className="btn btn-sm" onClick={onClose}>关闭</button>
        </div>
        <div className="modal-body" style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          <div className="form-row">
            <input
              className="input"
              placeholder="搜索包名或应用名..."
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
            <label className="chk-label">
              <input type="checkbox" checked={includeSys} onChange={(e) => setIncludeSys(e.target.checked)} />
              含系统应用
            </label>
            <button className="btn btn-sm" onClick={load} disabled={loading}>
              {loading ? '读取中…' : `刷新 (${apps.length})`}
            </button>
          </div>
          <div className="table-scroll" style={{ flex: 1 }}>
            {filtered.length === 0 ? (
              <div className="muted" style={{ textAlign: 'center', padding: 36 }}>
                {loading ? '正在拉取设备应用列表…' : '暂无应用数据（请先勾选在线安卓设备）'}
              </div>
            ) : (
              <table className="data-table">
                <thead>
                  <tr>
                    <th>应用</th>
                    <th>包名</th>
                    <th style={{ width: 250 }}>批量操作</th>
                  </tr>
                </thead>
                <tbody>
                  {filtered.map((a) => (
                    <tr key={a.packageName}>
                      <td>{a.label}</td>
                      <td className="mono muted" style={{ fontSize: 11 }}>{a.packageName}</td>
                      <td>
                        <div className="form-row" style={{ gap: 4 }}>
                          <button className="btn btn-sm btn-primary" disabled={busyPkg === a.packageName} onClick={() => doAction('launch', a.packageName)}>启动</button>
                          <button className="btn btn-sm" disabled={busyPkg === a.packageName} onClick={() => doAction('stop', a.packageName)}>停止</button>
                          <button className="btn btn-sm" disabled={busyPkg === a.packageName} onClick={() => doAction('clear', a.packageName)}>清数据</button>
                          <button className="btn btn-sm btn-danger" disabled={busyPkg === a.packageName || a.system} onClick={() => doAction('uninstall', a.packageName)}>卸载</button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
