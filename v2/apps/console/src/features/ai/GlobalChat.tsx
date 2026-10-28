import { useState } from 'react'
import { useStore } from '../../app/store'
import { ChatComposer } from './ChatComposer'

// AI员工 页最外层的「群发指令」坞。勾几台 → 说一句话 → 每台各自去干。
//
// 【为什么要有外层这一个】原来 AI 执行只能进到某一台的详情里发,一台一台点 ——
// 而这套系统的日常是"一句话让 20 台一起干"。这正好也是我们自己定的宗旨:
// 能自动就别让人点、多设备批量一键(见 ui-ux-principles)。
//
// 【为什么不是把 20 台的对话混在一起显示】混流在 3 台以上就没法读了(每台每步都在刷)。
// 这里显示的是【每台一行的进度】:名字 · 第几步 · 状态 · 最新那句思考(截断);
// 点一行进那台的详情看完整对话。指令本身只显示一条 —— 它对所有目标是同一句。
//
// 【一台一条 brain 消息,不是一条批量消息】服务端的 brain 是单设备的
// (Manager 按 deviceID 存任务,同一台已有任务会被拒)。十台就是十个独立任务,
// 各自能单独暂停/停止 —— 这才是对的粒度,见 store.runBrain。
export function GlobalChat() {
  const devices = useStore((s) => s.devices)
  const selected = useStore((s) => s.selected)
  const chats = useStore((s) => s.chats)
  const brainState = useStore((s) => s.brainState)
  const send = useStore((s) => s.send)
  const runBrain = useStore((s) => s.runBrain)
  const openDetail = useStore((s) => s.openDetail)
  const [input, setInput] = useState('')
  const [periodic, setPeriodic] = useState(false)
  // 【手机上默认收起】桌面有的是垂直空间,手机没有 —— 这一坨展开着就把设备网格挤没了。
  // 用 innerWidth 而不是 useMediaQuery:后者首帧返回 undefined,会先展开再收起、闪一下。
  const [open, setOpen] = useState(() => typeof window === 'undefined' || window.innerWidth > 720)

  const ids = [...selected]
  // 只发给【在线】的:离线设备发过去也是排在服务端等,而 brain 第一步就要截图,
  // 必然失败。与其让用户等一串失败回执,不如当场说清"3 台里 1 台离线,没发它"。
  const online = ids.filter((id) => devices.find((d) => d.id === id)?.online !== false)
  const offlineN = ids.length - online.length

  // 有任务在跑的设备(不限于当前勾选的 —— 别人发的、上一批还没跑完的都要看得见)
  const running = Object.keys(brainState)
  const rows = (running.length ? running : online).slice(0, 30)

  const lastOf = (id: string) => {
    const list = chats[id] || []
    for (let i = list.length - 1; i >= 0; i--) {
      const m = list[i]
      if (m.role === 'ai' && (m.text || (m.acts || []).length)) return { step: m.step, text: m.text || (m.acts || [])[0] || '' }
      if (m.role === 'sys' && m.kind && m.kind !== 'info') return { step: undefined, text: m.text }
    }
    return null
  }

  const run = () => {
    const n = runBrain(online, input, periodic)
    if (n > 0) {
      setInput('')
      setOpen(true)
    }
  }

  const hint = !ids.length
    ? '先在上面勾选AI员工'
    : online.length
      ? `发给 ${online.length} 台` + (offlineN ? `(${offlineN} 台离线,不发)` : '')
      : `勾了 ${ids.length} 台但全部离线`

  return (
    <div className="gchat">
      <div className="gchat-head" onClick={() => setOpen(!open)}>
        <span className="gt">🧠 群发指令</span>
        {/* 收起时也要能看到"有几台在跑"和"勾了几台" —— 否则收起等于失去感知,
            用户只能反复展开确认。这两个数是这条坞在收起状态下的全部价值。 */}
        {!!running.length && <span className="stat on"><i className="dot" />{running.length} 台执行中</span>}
        {!open && !running.length && !!ids.length && <span className="dim" style={{ fontSize: 11.5 }}>已选 {ids.length} 台</span>}
        <span className="spacer" />
        {!!running.length && (
          <button
            className="btn danger"
            title="掐掉所有设备上正在跑的 AI 任务(不看是哪台,服务端自己查)"
            onClick={(e) => { e.stopPropagation(); send({ type: 'brain_stop_all' }) }}
          >
            全部停止
          </button>
        )}
        <span className="dim" style={{ fontSize: 11 }}>{open ? '收起' : '展开'}</span>
      </div>

      {open && (
        <>
          {!!rows.length && (
            <div className="gchat-rows">
              {rows.map((id) => {
                const d = devices.find((x) => x.id === id)
                const st = brainState[id]
                const last = lastOf(id)
                return (
                  <div className="grow" key={id} onClick={() => openDetail(id)} title="点开看完整对话">
                    <span className={'gdot ' + (st || 'idle')} />
                    <span className="gname">{d?.name || id}</span>
                    {last?.step ? <span className="gstep">第 {last.step} 步</span> : null}
                    <span className="glast">{last?.text || (st ? '启动中…' : '待命')}</span>
                    <span className="spacer" />
                    {st && (
                      <button
                        className="btn"
                        onClick={(e) => { e.stopPropagation(); send({ type: 'brain_stop', deviceId: id }) }}
                      >
                        停止
                      </button>
                    )}
                  </div>
                )
              })}
            </div>
          )}
          <ChatComposer
            value={input}
            onChange={setInput}
            onSend={run}
            disabled={!online.length}
            placeholder={
              online.length
                ? '说一句话,勾选的AI员工各自去做…(Enter 发送,Shift+Enter 换行)'
                : '先在上面勾选AI员工,再说话'
            }
            periodic={periodic}
            onPeriodic={setPeriodic}
            targetHint={hint}
          />
        </>
      )}
    </div>
  )
}
