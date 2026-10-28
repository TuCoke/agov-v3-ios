import { useState } from 'react'
import { Button, Modal } from '@mantine/core'
import type { DeviceInfo } from '../../shared/types'

// 「已移除」列表 + 一键恢复接入。
//
// 【为什么必须有这一页】
// 服务端把移除做成了可恢复的(留一行无主行,备注名分组都在)。但如果界面上看不到
// "移除过什么",可恢复等于不存在 —— 用户点错一下,就只能扛着 USB 线去手机跟前
// 重装一遍。一个每天都可能被点到的按钮不该有那种量级的后果。
//
// 【恢复不是立刻上线】。恢复只是把主人写回库里;手机上的 agent 本来就在不停重连,
// 下一次重连(几秒到几十秒)就能进来。这一点要在界面上说,否则用户点完看列表
// 还是空的,会以为没生效、然后反复点。
export function RemovedDevices({
  list,
  onClose,
  onChanged,
}: {
  list: DeviceInfo[]
  onClose: () => void
  onChanged: () => void
}) {
  const [busy, setBusy] = useState('')
  const [err, setErr] = useState('')
  const [okMsg, setOkMsg] = useState('')

  const restore = (d: DeviceInfo) => {
    setBusy(d.id)
    setErr('')
    setOkMsg('')
    fetch('/api/devices/restore?id=' + encodeURIComponent(d.id), { method: 'POST' })
      .then(async (r) => {
        if (!r.ok) throw new Error((await r.text()).trim() || String(r.status))
        setOkMsg(`已恢复「${d.name || d.id}」—— 等它自己重连就会出现在列表里(几秒到几十秒)`)
        onChanged()
      })
      .catch((e) => setErr(String(e.message || e)))
      .finally(() => setBusy(''))
  }

  return (
    <Modal opened onClose={onClose} title={`已移除的AI员工(${list.length})`} zIndex={200} size="lg">
      <div className="form">
        {!list.length && <p className="form-hint">没有已移除的AI员工。</p>}
        {list.map((d) => (
          <div key={d.id} className="rmrow">
            <span className="rmname">{d.name || d.id}</span>
            <span className="dim">{d.model || '未知型号'}</span>
            <span className="dim ip">{d.id}</span>
            <span className="spacer" />
            <Button size="compact-sm" loading={busy === d.id} onClick={() => restore(d)}>
              恢复接入
            </Button>
          </div>
        ))}
        {okMsg && <p className="form-hint">{okMsg}</p>}
        {err && <p className="form-err">{err}</p>}
        <p className="form-hint">
          恢复会<b>重新占一个名额</b>。名额已经被别的手机占满时会拒绝 ——
          先移除一台再来恢复这台。
          <br />
          不打算再用的机器可以就这么放着:无主记录不占名额,只是拦住它自己连回来。
        </p>
        <div className="form-actions">
          <Button variant="default" onClick={onClose}>关闭</Button>
        </div>
      </div>
    </Modal>
  )
}
