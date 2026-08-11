import { useState } from 'react'
import { useStore } from '../store'

// 远程 shell:贴一段脚本,选设备,跑,看输出。
//
// 存在意义是"临时的、一次性的事":查个日志、看个进程、清个目录。
// 反复要用的操作应该沉淀成流程动作(flows)或 agent 能力,而不是每次手敲脚本 ——
// 手敲的东西没人记得、也没法批量复用。

type Result = { 设备: string; 成功: boolean; 输出: string; 错误?: string }

export function ShellRun({ onClose }: { onClose: () => void }) {
  const devices = useStore((s) => s.devices)
  const selected = useStore((s) => s.selected)
  const [script, setScript] = useState('')
  const [sel, setSel] = useState<Set<string>>(new Set(selected))
  const [timeout_, setTimeout_] = useState(60)
  const [busy, setBusy] = useState(false)
  const [results, setResults] = useState<Result[]>([])
  const [err, setErr] = useState('')

  const online = devices.filter((d) => d.online)
  const toggle = (id: string) =>
    setSel((p) => { const n = new Set(p); n.has(id) ? n.delete(id) : n.add(id); return n })

  const run = async () => {
    if (!script.trim() || !sel.size) return
    setBusy(true); setErr(''); setResults([])
    try {
      const r = await fetch('/api/shell', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({ 设备: [...sel], 脚本: script, 超时: timeout_ }),
      })
      if (!r.ok) throw new Error((await r.text()).trim() || 'HTTP ' + r.status)
      const d = await r.json()
      setResults(d.结果 || [])
    } catch (e: any) {
      setErr(String(e.message || e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="overlay" onClick={onClose}>
      <div className="settings shellrun" onClick={(e) => e.stopPropagation()}>
        <div className="bar">
          <span className="title">$ 远程执行</span>
          <span className="spacer" />
          <button className="btn" onClick={onClose}>关闭</button>
        </div>

        <div className="setgroup">
          <label>脚本(支持多行;在设备上以 agent 的身份执行)</label>
          <textarea
            className="shell-editor"
            rows={8}
            spellCheck={false}
            placeholder={'如:\nls -la /sdcard/Pictures/autogo\ngetprop service.adb.tcp.port\nps -A | grep agent'}
            value={script}
            onChange={(e) => setScript(e.target.value)}
          />
          <p className="hint">
            权限 = agent 自身(免 root 时是 shell uid)。脚本落成临时文件执行,内容原样跑,不用管转义。
          </p>
        </div>

        <div className="setgroup">
          <label>设备({sel.size} / {online.length} 台在线)</label>
          <div className="dev-pick">
            {!online.length && <span className="dim">没有在线设备</span>}
            {online.map((d) => (
              <span key={d.id} className={'chip' + (sel.has(d.id) ? ' on' : '')} onClick={() => toggle(d.id)}>
                {d.name || d.id}
              </span>
            ))}
          </div>
        </div>

        <div className="setgroup">
          <label>超时(秒)</label>
          <input className="search" style={{ width: 120 }} type="number" min={5} max={600}
                 value={timeout_} onChange={(e) => setTimeout_(Number(e.target.value) || 60)} />
        </div>

        {err && <div className="mat-err">{err}</div>}

        {/* 每台设备的输出分开显示 —— 合成一坨的话,排查时分不清哪条是哪台的 */}
        {results.map((r) => (
          <div key={r.设备} className="shell-out">
            <div className="shell-out-head">
              <b>{r.设备}</b>
              <span className={r.成功 ? 'ok' : 'bad'}>{r.成功 ? '成功' : '失败'}</span>
              {r.错误 && <span className="hint">{r.错误}</span>}
            </div>
            <pre>{r.输出 || '(无输出)'}</pre>
          </div>
        ))}

        <div className="row" style={{ justifyContent: 'flex-end' }}>
          <button className="btn" onClick={onClose}>关闭</button>
          <button className="btn primary" disabled={busy || !script.trim() || !sel.size} onClick={run}>
            {busy ? '执行中…' : `在 ${sel.size} 台上执行`}
          </button>
        </div>
      </div>
    </div>
  )
}
