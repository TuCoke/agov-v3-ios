import { useState } from 'react'
import { usePerm } from '../../app/store'
import { DeviceRemove } from './DeviceRemove'
import type { DeviceInfo } from '../../shared/types'

// 设备档案编辑:备注名/分组/备注 → POST /api/devices(服务端存盘,重连不丢;存后自动重广播)。
export function DeviceEdit({ dev, onClose }: { dev: DeviceInfo; onClose: () => void }) {
  const [name, setName] = useState(dev.name || '')
  const [group, setGroup] = useState(dev.group || '')
  const [note, setNote] = useState(dev.note || '')
  const [msg, setMsg] = useState('')
  const [removing, setRemoving] = useState(false)
  const canRemove = usePerm('device:remove')

  const save = () => {
    fetch('/api/devices', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      // 中文键对齐服务端 Profile 的 JSON tag
      body: JSON.stringify({ id: dev.id, name, group, note }),
    })
      .then((r) => (r.ok ? r.json() : Promise.reject(r.statusText)))
      .then(() => onClose()) // 服务端会重广播设备列表,前台自动刷新
      .catch((e) => setMsg('保存失败:' + String(e)))
  }

  return (
    <div className="modal-bg" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h3>AI员工档案</h3>
        <div className="hint">{dev.model || "AI员工"} · {dev.id}</div>
        <div className="txt"><label style={{ flex: '0 0 56px' }}>备注名</label>
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="如 小米A14-主号" /></div>
        <div className="txt"><label style={{ flex: '0 0 56px' }}>分组</label>
          <input value={group} onChange={(e) => setGroup(e.target.value)} placeholder="如 小红书号 / 抖音号 / 测试机" /></div>
        <div className="txt"><label style={{ flex: '0 0 56px' }}>备注</label>
          <input value={note} onChange={(e) => setNote(e.target.value)} placeholder="如 已登录小红书,养号中" /></div>
        {msg && <div className="hint">{msg}</div>}
        <div className="row" style={{ marginTop: 12, justifyContent: 'flex-end' }}>
          {/* 【移除放在左边、和保存拉开距离】。它是这个弹窗里后果最大的动作,
              挨着"保存"放迟早会点错。
              这里只负责【打开确认框】—— 确认文案和真正的请求都在 DeviceRemove 里,
              三个入口(卡片 ⋯ / 详情 ⋯ / 这里)共用同一份,免得说法各不相同。 */}
          {canRemove && <button className="btn danger" onClick={() => setRemoving(true)}>移除AI员工</button>}
          <span className="spacer" />
          <button className="btn" onClick={onClose}>取消</button>
          <button className="btn primary" onClick={save}>保存</button>
        </div>
        {/* 【必须挂在 .modal 里面,不能是 .modal-bg 的直接子节点】。
            Mantine 的 Modal 是 portal 到 body 的,但 React 的合成事件仍沿着
            【组件树】冒泡 —— 挂在外层的话,在确认框里点任何一下都会冒到
            .modal-bg 的 onClick 上,把整个档案弹窗(连带确认框)一起关掉。
            .modal 这一层已经 stopPropagation,挂在它里面才不会串味。 */}
        {removing && (
          <DeviceRemove
            devs={[dev]}
            onClose={() => setRemoving(false)}
            // 移除成功后连档案弹窗一起收掉:这台设备已经不在了,
            // 留着一个"改备注名"的表单在屏幕上,点保存只会 404。
            onDone={onClose}
          />
        )}
      </div>
    </div>
  )
}
