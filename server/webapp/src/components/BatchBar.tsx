import { useState } from 'react'
import { useStore } from '../store'

// 批量动作条:勾选了设备才出现的"上下文工具条"(仿 Gmail 批量条)。
// 全走现成路由:开App=launch(服务端解析包名+fanout);其余=batch(任意cmd fanout到N台)。
export function BatchBar() {
  const selected = useStore((s) => s.selected)
  const selectAll = useStore((s) => s.selectAll)
  const send = useStore((s) => s.send)
  const [app, setApp] = useState('')

  const n = selected.size
  if (!n) return null // 没选就不占地方

  const ids = () => [...selected]
  const batch = (cmd: Record<string, unknown>) => send({ type: 'batch', deviceIds: ids(), cmd })
  const openApp = () => {
    const v = app.trim()
    if (!v) return
    send({ type: 'launch', app: v, deviceIds: ids() }) // launch 路由会 ResolvePackage
  }
  const restartAgent = () => {
    if (confirm(`重启这 ${n} 台的 agent?(由看护自动重拉,约 2 秒恢复)`)) batch({ cmd: 'restart_agent' })
  }

  return (
    <div className="batchbar">
      <span className="bcount">已选 {n} 台</span>
      <button className="btn" onClick={() => selectAll(false)}>清空</button>
      <span className="sep" />
      <input
        className="search"
        style={{ width: 150 }}
        value={app}
        onChange={(e) => setApp(e.target.value)}
        onKeyDown={(e) => e.key === 'Enter' && openApp()}
        placeholder="App名/包名,如 微信"
      />
      <button className="btn primary" onClick={openApp}>开App</button>
      <span className="sep" />
      <button className="btn" onClick={() => batch({ cmd: 'wake' })}>亮屏</button>
      <button className="btn" onClick={() => batch({ cmd: 'sleep' })}>息屏</button>
      <button className="btn" title="立即刷新已选设备的缩略图快照" onClick={() => batch({ cmd: 'snap' })}>截屏刷新</button>
      <span className="spacer" />
      <button className="btn" title="重启选中设备的 agent(看护自动重拉)" onClick={restartAgent}>重启agent</button>
    </div>
  )
}
