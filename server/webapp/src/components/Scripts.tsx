import { useEffect, useState } from 'react'
import { useStore } from '../store'

// flow 模板(与服务端 flows.Flow 的中文 JSON 对齐)
interface Step {
  动作: string
  值?: string
  变量?: string
  可选?: boolean
}
interface Flow {
  名称: string
  应用?: string
  变量?: string[]
  步骤: Step[]
}

// 脚本管理:flow 模板库。变量槽 = 内容运行时注入(录一次,内容随便变)。
export function Scripts() {
  const [flows, setFlows] = useState<Flow[]>([])
  const [runFlow, setRunFlow] = useState<Flow | null>(null)
  const [editFlow, setEditFlow] = useState<Flow | null>(null)
  const [err, setErr] = useState('')

  const load = () => {
    setErr('')
    fetch('/api/flows')
      .then((r) => r.json())
      .then((d) => setFlows(Array.isArray(d) ? d : []))
      .catch((e) => setErr(String(e)))
  }
  useEffect(load, [])

  const del = (name: string) => {
    if (!confirm(`删除脚本「${name}」?`)) return
    fetch('/api/flows?name=' + encodeURIComponent(name), { method: 'DELETE' }).then(load)
  }

  return (
    <main>
      <div className="scripts">
        <div className="sc-head">
          <h3>脚本管理</h3>
          <span className="hint">flow 模板 · 变量槽 = 运行时注入内容(录一次,内容随便变,条条不重样)</span>
          <span className="spacer" />
          <button className="btn" onClick={load}>刷新</button>
        </div>
        {err && <div className="empty">加载失败:{err}</div>}
        {!flows.length && !err && <div className="empty">还没有脚本。biz 录制或 AI 生成的 flow 会出现在这里。</div>}
        {!!flows.length && (
          <table className="sc-table">
            <thead>
              <tr><th>名称</th><th>目标 App</th><th>步骤</th><th>变量槽</th><th>操作</th></tr>
            </thead>
            <tbody>
              {flows.map((f) => (
                <tr key={f.名称}>
                  <td>{f.名称}</td>
                  <td className="dim">{f.应用 || '—'}</td>
                  <td>{f.步骤?.length || 0}</td>
                  <td>{f.变量?.length ? f.变量.join(', ') : <span className="dim">无</span>}</td>
                  <td className="sc-ops">
                    <button className="btn primary" onClick={() => setRunFlow(f)}>运行</button>
                    <button className="btn" onClick={() => setEditFlow(f)}>查看</button>
                    <button className="btn" onClick={() => del(f.名称)}>删</button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
      {runFlow && <RunDialog flow={runFlow} onClose={() => setRunFlow(null)} />}
      {editFlow && <EditDialog flow={editFlow} onClose={() => setEditFlow(null)} onSaved={load} />}
    </main>
  )
}

// 查看/编辑:步骤列表(变量槽高亮)+ 可编辑原始 JSON,保存回服务端。
function EditDialog({ flow, onClose, onSaved }: { flow: Flow; onClose: () => void; onSaved: () => void }) {
  const [raw, setRaw] = useState(() => JSON.stringify(flow, null, 2))
  const [msg, setMsg] = useState('')

  // 一步的人话摘要
  const desc = (s: Step) => {
    if (s.变量) return `${s.动作} ← 变量「${s.变量}」`
    if (s.值 !== undefined) return `${s.动作}:${s.值}`
    const anyS = s as unknown as { x?: number; y?: number; 秒?: number }
    if (anyS.x !== undefined) return `${s.动作} (${anyS.x?.toFixed(3)}, ${anyS.y?.toFixed(3)})`
    if (anyS.秒 !== undefined) return `${s.动作} ${anyS.秒}s`
    return s.动作
  }

  const save = () => {
    let f: Flow
    try {
      f = JSON.parse(raw)
    } catch (e) {
      setMsg('JSON 解析失败:' + String(e))
      return
    }
    fetch('/api/flows', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(f) })
      .then((r) => (r.ok ? r.json() : Promise.reject(r.statusText)))
      .then(() => {
        setMsg('✓ 已保存')
        onSaved()
      })
      .catch((e) => setMsg('保存失败:' + String(e)))
  }

  return (
    <div className="modal-bg" onClick={onClose}>
      <div className="modal wide" onClick={(e) => e.stopPropagation()}>
        <h3>{flow.名称} · 步骤({flow.步骤?.length || 0})</h3>
        <div className="hint">变量槽 = 运行时注入内容(下方高亮);导航步固定。</div>
        <ol className="step-list">
          {flow.步骤?.map((s, i) => (
            <li key={i} className={s.变量 ? 'has-var' : ''}>
              {desc(s)}
              {s.可选 && <span className="dim">(可选)</span>}
            </li>
          ))}
        </ol>
        <div className="hint" style={{ marginTop: 10 }}>原始 JSON(可改后保存):</div>
        <textarea className="json-edit" value={raw} onChange={(e) => setRaw(e.target.value)} spellCheck={false} rows={12} />
        {msg && <div className="hint">{msg}</div>}
        <div className="row" style={{ marginTop: 12, justifyContent: 'flex-end' }}>
          <button className="btn" onClick={onClose}>关闭</button>
          <button className="btn primary" onClick={save}>保存</button>
        </div>
      </div>
    </div>
  )
}

// 运行弹窗:填变量(内容)+ 选设备 → 下发 flow_run
function RunDialog({ flow, onClose }: { flow: Flow; onClose: () => void }) {
  const devices = useStore((s) => s.devices)
  const selected = useStore((s) => s.selected)
  const send = useStore((s) => s.send)
  const [params, setParams] = useState<Record<string, string>>({})
  const [picked, setPicked] = useState<Set<string>>(new Set(selected))

  const toggle = (id: string) =>
    setPicked((p) => {
      const n = new Set(p)
      n.has(id) ? n.delete(id) : n.add(id)
      return n
    })

  const run = () => {
    const ids = [...picked]
    if (!ids.length) {
      alert('先选至少一台设备')
      return
    }
    send({ type: 'flow_run', flow: flow.名称, deviceIds: ids, params })
    onClose()
  }

  return (
    <div className="modal-bg" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h3>运行「{flow.名称}」</h3>
        {flow.变量?.length ? (
          <>
            <div className="hint">填写内容(留空则跳过该步):</div>
            {flow.变量.map((v) => (
              <div className="txt" key={v}>
                <label style={{ flex: '0 0 56px' }}>{v}</label>
                <input
                  value={params[v] || ''}
                  onChange={(e) => setParams((p) => ({ ...p, [v]: e.target.value }))}
                  placeholder={'输入' + v}
                />
              </div>
            ))}
          </>
        ) : (
          <div className="hint">此脚本无变量(纯动作)</div>
        )}
        <div className="hint" style={{ marginTop: 10 }}>选设备({picked.size} 台):</div>
        <div className="dev-pick">
          {!devices.length && <span className="dim">无在线设备</span>}
          {devices.map((d) => (
            <label key={d.id} className={'chip' + (picked.has(d.id) ? ' on' : '')}>
              <input type="checkbox" checked={picked.has(d.id)} onChange={() => toggle(d.id)} />
              {d.name || d.id}
            </label>
          ))}
        </div>
        <div className="row" style={{ marginTop: 14, justifyContent: 'flex-end' }}>
          <button className="btn" onClick={onClose}>取消</button>
          <button className="btn primary" onClick={run}>运行</button>
        </div>
      </div>
    </div>
  )
}
