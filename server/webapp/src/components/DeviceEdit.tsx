import { useState } from 'react'
import type { DeviceInfo } from '../types'

// 设备档案编辑:备注名/分组/备注 → POST /api/devices(服务端存盘,重连不丢;存后自动重广播)。
export function DeviceEdit({ dev, onClose }: { dev: DeviceInfo; onClose: () => void }) {
  const [name, setName] = useState(dev.name || '')
  const [group, setGroup] = useState(dev.group || '')
  const [note, setNote] = useState(dev.note || '')
  const [msg, setMsg] = useState('')

  const save = () => {
    fetch('/api/devices', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      // 中文键对齐服务端 Profile 的 JSON tag
      body: JSON.stringify({ id: dev.id, 备注名: name, 分组: group, 备注: note }),
    })
      .then((r) => (r.ok ? r.json() : Promise.reject(r.statusText)))
      .then(() => onClose()) // 服务端会重广播设备列表,前台自动刷新
      .catch((e) => setMsg('保存失败:' + String(e)))
  }

  return (
    <div className="modal-bg" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h3>设备档案</h3>
        <div className="hint">{dev.model || '设备'} · {dev.id}</div>
        <div className="txt"><label style={{ flex: '0 0 56px' }}>备注名</label>
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="如 小米A14-主号" /></div>
        <div className="txt"><label style={{ flex: '0 0 56px' }}>分组</label>
          <input value={group} onChange={(e) => setGroup(e.target.value)} placeholder="如 小红书号 / 抖音号 / 测试机" /></div>
        <div className="txt"><label style={{ flex: '0 0 56px' }}>备注</label>
          <input value={note} onChange={(e) => setNote(e.target.value)} placeholder="如 已登录小红书,养号中" /></div>
        {msg && <div className="hint">{msg}</div>}
        <div className="row" style={{ marginTop: 12, justifyContent: 'flex-end' }}>
          <button className="btn" onClick={onClose}>取消</button>
          <button className="btn primary" onClick={save}>保存</button>
        </div>
      </div>
    </div>
  )
}
