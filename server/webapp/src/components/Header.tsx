import { useStore, visibleOf } from '../store'

export function Header() {
  const { filter, setFilter, selected, selectAll, syncKM, setSyncKM, send, devices, setSettingsOpen, setKernelOpen, setShellOpen } = useStore()
  const vis = visibleOf(devices, filter)
  const allSel = vis.length > 0 && vis.every((d) => selected.has(d.id))

  const batchKey = (key: number) => {
    const ids = [...selected]
    if (!ids.length) {
      alert('先在网格里勾选设备')
      return
    }
    send({ type: 'batch', deviceIds: ids, cmd: { cmd: 'key', key } })
  }
  const setZoom = (v: number) => document.documentElement.style.setProperty('--cell', v + 'px')

  return (
    <header>
      <span className="brand">🎛 云控台</span>
      <input className="search" placeholder="搜索备注/IP…" value={filter} onChange={(e) => setFilter(e.target.value)} />
      <span className="sep" />
      <label className="chk">
        <input type="checkbox" checked={allSel} onChange={(e) => selectAll(e.target.checked)} />
        全选
      </label>
      <label className="chk">
        <input type="checkbox" checked={syncKM} onChange={(e) => setSyncKM(e.target.checked)} />
        键鼠同步
      </label>
      <span className="sep" />
      <button className="btn" onClick={() => batchKey(3)}>主页</button>
      <button className="btn" onClick={() => batchKey(4)}>返回</button>
      <button className="btn" onClick={() => batchKey(187)}>多任务</button>
      <span className="spacer" />
      <span className="zoom">
        缩放 <input type="range" min={110} max={260} defaultValue={150} onChange={(e) => setZoom(+e.target.value)} />
      </span>
      <span className="sep" />
      <button className="btn" title="远程执行:把一段 shell 脚本下发到选中设备并回传输出" onClick={() => setShellOpen(true)}>$ 执行</button>
      <button className="btn" title="内核更新:把新的 agent+so 推给设备(设备自行下载→校验→切槽→重启,失败自动回滚)" onClick={() => setKernelOpen(true)}>⬆ 内核</button>
      <button className="btn" title="系统设置(公网 frpc 地址等)" onClick={() => setSettingsOpen(true)}>⚙ 设置</button>
    </header>
  )
}
