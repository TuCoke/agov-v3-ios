import { useEffect, useState } from 'react'
import { usePerm } from '../../app/store'
import { jsonRequest } from '../../services/http'

type Evidence = { id: string; sha256: string }
type Verification = { version: number; actorId: string; verdict: string; note: string; evidence: Evidence[]; createdAt: number }

export function RunVerification({ runId, runState, evidence }: { runId: string; runState: string; evidence: Evidence[] }) {
  const canAudit = usePerm('audit:view')
  const canControl = usePerm('device:control')
  const canRun = usePerm('flow:run')
  const [items, setItems] = useState<Verification[]>([])
  const [selected, setSelected] = useState<string[]>([])
  const [note, setNote] = useState('')
  const [verdict, setVerdict] = useState('confirmed')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [refresh, setRefresh] = useState(0)
  useEffect(() => {
    const controller = new AbortController()
    setItems([]); setSelected([]); setNote(''); setError('')
    if (canAudit) jsonRequest<Verification[]>('/api/runs/verifications?runId=' + encodeURIComponent(runId), { signal: controller.signal })
      .then((value) => { if (!controller.signal.aborted) setItems(value) })
      .catch((err) => { if (!controller.signal.aborted) setError(String(err)) })
    return () => controller.abort()
  }, [runId, canAudit, refresh])
  if (!canAudit) return null
  const submit = async () => {
    setBusy(true); setError('')
    try {
      await jsonRequest('/api/runs/verifications?runId=' + encodeURIComponent(runId), {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ version: items[0]?.version || 0, verdict, note, evidence: selected }),
      })
      setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) } finally { setBusy(false) }
  }
  return <section>
    <h5>业务结果核对</h5>
    <p className="hint">用户登录后可引用证据签署结论。修正结论会保留历史；不会重跑任务或解除设备隔离。</p>
    {error && <p role="alert">{error}</p>}
    {items.map((item) => <p key={item.version}>版本 {item.version} · {item.verdict === 'confirmed' ? '人工确认达到目标' : '人工确认未达到目标'} · 核对人 {item.actorId} · {new Date(item.createdAt).toLocaleString('zh-CN')}<br />
      {item.note}<br />证据：{item.evidence.map((value) => value.id + ' / SHA256 ' + value.sha256).join('；')}
    </p>)}
    {runState === 'completed' && canControl && canRun && <>
      {evidence.map((item) => <label key={item.id} style={{ display: 'block' }}>
        <input type="checkbox" disabled={busy} checked={selected.includes(item.id)} onChange={(event) => setSelected((value) => event.target.checked ? [...value, item.id] : value.filter((id) => id !== item.id))} />
        引用证据 {item.id}
      </label>)}
      <select aria-label="业务核对结论" value={verdict} disabled={busy} onChange={(event) => setVerdict(event.target.value)}>
        <option value="confirmed">确认达到目标</option><option value="rejected">确认未达到目标</option>
      </select>
      <input aria-label="业务核对说明" placeholder="说明核对依据，不要填写凭据" maxLength={600} disabled={busy} value={note} onChange={(event) => setNote(event.target.value)} />
      <button className="btn" disabled={busy || !note.trim() || selected.length < 1 || selected.length > 20} onClick={() => void submit()}>保存核对版本</button>
    </>}
  </section>
}
