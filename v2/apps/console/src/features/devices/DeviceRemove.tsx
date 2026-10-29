import { useState } from 'react'
import { Button, Modal } from '@mantine/core'
import type { DeviceInfo } from '../../shared/types'

type Dev = Pick<DeviceInfo, 'id' | 'name' | 'model' | 'online'>

// 单台和批量移除共用入口。清理仅针对新版内核，回执不等于清理完成。
// 默认只解绑；有在途控制或未核对结果时，服务端拒绝移除。
export function DeviceRemove({
  devs,
  onClose,
  onDone,
}: {
  devs: Dev[]
  onClose: () => void
  onDone?: () => void
}) {
  const onlineN = devs.filter((d) => d.online !== false).length
  const offlineN = devs.length - onlineN
  // 清理必须由用户明确选择，不能默认请求删除设备端文件。
  const [wipe, setWipe] = useState(false)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [fails, setFails] = useState<string[]>([])

  const submit = async () => {
    setBusy(true)
    setErr('')
    setFails([])
    const bad: string[] = []
    // 【一台一台顺序发,不并发】。带 wipe 时每台都要等设备回执(最多 10 秒),
    // 并发过去会让服务端同时挂十几个等待;而移除本来就不是个要抢时间的操作。
    for (const d of devs) {
      const label = d.name || d.id
      try {
        const q = `id=${encodeURIComponent(d.id)}${wipe && d.online !== false ? '&wipe=1' : ''}`
        const r = await fetch('/api/devices?' + q, { method: 'DELETE' })
        const txt = (await r.text()).trim()
        if (!r.ok) {
          bad.push(`${label}:${txt || r.status}`)
          continue
        }
        // 服务端明确返回清理未核实时，保留提示，不能把 ACK 展示成清理完成。
        let j: any = {}
        try { j = JSON.parse(txt) } catch { /* 老服务端不回 JSON,当成功 */ }
        if (wipe && d.online !== false && j.wiped === false) {
          bad.push(`${label}:已解绑；${j.wipeMsg || '新版内核清理结果待核对'}`)
        }
      } catch (e: any) {
        bad.push(`${label}:${String(e?.message || e)}`)
      }
    }
    setBusy(false)
    if (bad.length) {
      setFails(bad)
      onDone?.() // 成功的那些已经生效了,让上层刷新
      return
    }
    onDone?.()
    onClose()
  }

  const many = devs.length > 1
  const names = devs.slice(0, 8).map((d) => d.name || d.id).join('、')

  return (
    // zIndex 高于档案弹窗(.modal-bg 是 50):它可能是从那上面弹出来的。
    <Modal opened onClose={onClose} title={many ? `移除 ${devs.length} 个AI员工` : '移除AI员工'} zIndex={300}>
      <div className="form">
        <p className="form-hint" style={{ fontSize: 13 }}>
          要移除 <b>{names}</b>
          {devs.length > 8 ? ` 等共 ${devs.length} 台` : ''}
          {!many && devs[0]?.model ? `(${devs[0].model})` : ''} 吗?
          {offlineN > 0 && (
            <>
              <br />
              其中 <b>{offlineN} 台离线</b> —— 离线设备只能解绑，不能请求远程清理。后续可通过 USB 处理设备端文件。
            </>
          )}
        </p>

        {/* 明确区分解绑成功与设备端清理结果。 */}
        <div className="pickrow">
          <label className={'pickcard' + (wipe ? ' on' : '') + (onlineN > 0 ? '' : ' off')}>
            <input type="radio" checked={wipe} disabled={onlineN === 0} onChange={() => setWipe(true)} />
            <div>
              <b>解绑并请求清理新版内核{many && onlineN > 0 ? `(在线的 ${onlineN} 台)` : ''}</b>
              <span>
                请求清理 v2 内核及其文件，旧版 APK 保留。设备回执不能证明清理完成，
                结果需要核对；重新使用可能需要 USB 安装。
              </span>
            </div>
          </label>
          <label className={'pickcard' + (!wipe ? ' on' : '')}>
            <input type="radio" checked={!wipe} onChange={() => setWipe(false)} />
            <div>
              <b>只解绑,不动手机</b>
              <span>
                手机上的软件原样留着,只是连不上服务端。名额一样释放,
                随时能在顶栏「已移除」里一键恢复接入(备注名、分组都还在)。
              </span>
            </div>
          </label>
        </div>

        <div className="danger-box">
          <div className="db-title">两种都会发生</div>
          <ul>
            <li>移除成功后从员工列表消失，当前连接断开；有在途任务或未知结果时会拒绝移除</li>
            <li>卡的名额释放{many ? ` ${devs.length} 个` : '一个'},可以拿去装别的手机</li>
            <li>
              这些手机<b>不会再自己连回来</b> —— 重连会被服务端拒绝
            </li>
          </ul>
        </div>

        {!!fails.length && (
          <div className="form-err">
            {fails.length} 台没完全成功:
            <ul style={{ margin: '4px 0 0', paddingLeft: 18 }}>
              {fails.map((f, i) => <li key={i}>{f}</li>)}
            </ul>
          </div>
        )}
        {err && <p className="form-err">{err}</p>}
        <div className="form-actions">
          <Button variant="default" onClick={onClose} disabled={busy}>
            {fails.length ? '关闭' : '取消'}
          </Button>
          <Button color="red" onClick={submit} loading={busy}>
            {wipe ? '解绑并请求清理' : '只解绑'}
            {many ? ` ${devs.length} 台` : ''}
          </Button>
        </div>
      </div>
    </Modal>
  )
}
