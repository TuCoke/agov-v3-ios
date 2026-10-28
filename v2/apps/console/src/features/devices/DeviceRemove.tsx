import { useState } from 'react'
import { Button, Modal } from '@mantine/core'
import type { DeviceInfo } from '../../shared/types'

type Dev = Pick<DeviceInfo, 'id' | 'name' | 'model' | 'online'>

// 移除AI员工的确认弹窗。**单台和批量共用这一个**。
//
// 【为什么一个组件吃下 1 台和 N 台】入口有四处(顶栏批量、卡片 ⋯、详情 ⋯、档案弹窗)。
// 拆成"单台版"和"批量版"两个组件的话,两边的后果说明迟早写得不一样 ——
// 而这是个不可逆动作,文案不一致就是真的会让人误操作。
//
// 【两种移除,后果差一个量级,所以必须让人选】
//
//   移除并清空手机(默认)：卸掉 AutoAgent、删掉设备上的内核文件(agent.bin / 三个 so /
//                          两套模型 / A、B 双槽),再解绑。手机恢复成装机前的样子。
//                          **不可逆** —— 要回来只能重新装机(需要 USB)。
//   只解绑                ：手机上的软件原样留着,只是连不上服务端了。名额一样释放,
//                          随时能在「已移除」里一键恢复接入。
//
// 默认给"清空手机",因为这才是"这台不用了"的真实含义:不清的话,手机上留着一个
// 连不上服务端、却还在后台跑着耗电的 agent —— 而它又被无主行拦着不会自己回来,
// 等于一个永远清不掉的僵尸。
//
// 【清空必须由 agent 自己做,不是 adb】移除最常用的场景是"那台机器不在手边"。
// 只能 adb 卸的话,这个功能对远程机器等于不存在。agent 就在设备上、是 root/shell 身份,
// 卸 APK + 删文件它全干得了;adb 那条路是桌面客户端的兜底(agent 已经连不上时用)。
//
// 【离线设备清不了】—— 命令要有连接才发得出去,这是物理事实。所以离线台数会单独说明,
// 而不是让人点完拿到一个假的成功。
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
  // 一台在线的都没有 → 清空这条路本来就走不通,直接落到"只解绑"
  const [wipe, setWipe] = useState(onlineN > 0)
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
        // 清空是尽力而为:命令发下去了但设备中途掉线,服务端会如实回 wiped=false。
        // 解绑已经生效,但手机上还留着东西 —— 这种半成功必须说出来。
        let j: any = {}
        try { j = JSON.parse(txt) } catch { /* 老服务端不回 JSON,当成功 */ }
        if (wipe && d.online !== false && j.wiped === false) {
          bad.push(`${label}:已解绑,但${j.wipeMsg || '手机没清空'}`)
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
              其中 <b>{offlineN} 台离线</b> —— 离线的清空不了(命令要有连接才发得出去),
              这几台只会解绑;等它上线后再移除一次,或者用 USB 手动卸载。
            </>
          )}
        </p>

        {/* 两个选项都把后果写在标题下面。用户在这里做的是一个不可逆决定,
            光写"清空手机"四个字不够 —— 得说清"清掉什么、还能不能回来"。 */}
        <div className="pickrow">
          <label className={'pickcard' + (wipe ? ' on' : '') + (onlineN > 0 ? '' : ' off')}>
            <input type="radio" checked={wipe} disabled={onlineN === 0} onChange={() => setWipe(true)} />
            <div>
              <b>移除并清空手机{many && onlineN > 0 ? `(在线的 ${onlineN} 台)` : ''}</b>
              <span>
                卸掉 AutoAgent、删掉内核文件(agent、三个 so、两套模型、A/B 双槽),
                手机恢复成装机前的样子。<b>不可逆</b>,要回来只能重新装机(需要 USB)。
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
            <li>从员工列表消失,当前连接被断开,正在跑的任务中断</li>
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
            {wipe ? '移除并清空' : '只解绑'}
            {many ? ` ${devs.length} 台` : ''}
          </Button>
        </div>
      </div>
    </Modal>
  )
}
