import { useEffect, useState } from 'react'
import { usePerm } from '../../app/store'
import { jsonRequest } from '../../services/http'

type Evidence = { id: string; sha256: string }
type Verification = { version: number; actorId: string; verdict: string; source: string; ruleId?: string; ruleVersion?: string; operationId?: string; note: string; evidence: Evidence[]; createdAt: number }
type Rule = { id: string; version: string }

export function RunVerification({ runId, runState, evidence }: { runId: string; runState: string; evidence: Evidence[] }) {
  const canAudit = usePerm('audit:view')
  const canControl = usePerm('device:control')
  const canRun = usePerm('flow:run')
  const canTool = usePerm('tool:invoke')
  const [rules, setRules] = useState<Rule[]>([])
  const [ruleId, setRuleId] = useState('')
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
  useEffect(() => {
    const controller = new AbortController()
    setRules([]); setRuleId('')
    if (canAudit && runState === 'completed') jsonRequest<Rule[]>('/api/runs/verifications/automatic?runId=' + encodeURIComponent(runId), { signal: controller.signal })
      .then((value) => { if (!controller.signal.aborted) { setRules(value); setRuleId(value[0]?.id || '') } })
      .catch((err) => { if (!controller.signal.aborted) setError(String(err)) })
    return () => controller.abort()
  }, [runId, runState, canAudit, refresh])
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
  const automatic = async () => {
    setBusy(true); setError('')
    try {
      // getRandomValues 也适用于内网 HTTP 页面；核对请求标识不依赖 randomUUID 的安全上下文。
      const checkId = Array.from(crypto.getRandomValues(new Uint8Array(16)), (value) => value.toString(16).padStart(2, '0')).join('')
      await jsonRequest('/api/runs/verifications/automatic?runId=' + encodeURIComponent(runId), {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ruleId, version: items[0]?.version || 0, checkId }),
      })
      setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) } finally { setBusy(false) }
  }
  return <section>
    <h5>业务结果核对</h5>
    <p className="hint">用户登录后可引用证据签署结论。修正结论会保留历史；不会重跑任务或解除设备隔离。</p>
    {error && <p role="alert">{error}</p>}
    {items.map((item) => <p key={item.version}>版本 {item.version} · {item.verdict === 'confirmed' ? '达到目标' : item.verdict === 'rejected' ? '未达到目标' : '无法判定，需进一步核对'} · {item.source === 'tool_rule' ? `工具规则 ${item.ruleId} / ${item.ruleVersion}` : '人工签署'} · 操作人 {item.actorId} · {new Date(item.createdAt).toLocaleString('zh-CN')}<br />
      {item.operationId && <>工具操作：{item.operationId}<br /></>}
      {item.note}<br />证据：{item.evidence.map((value) => value.id + ' / SHA256 ' + value.sha256).join('；')}
    </p>)}
    {runState === 'completed' && canControl && canRun && <>
      {canTool && rules.length > 0 && <div>
        <p className="hint">使用只读工具查询业务状态并按固定规则判定。缺失或矛盾的结果保留为无法判定，不会重发原业务操作。</p>
        <select aria-label="自动核对规则" disabled={busy} value={ruleId} onChange={(event) => setRuleId(event.target.value)}>
          {rules.map((rule) => <option key={rule.id} value={rule.id}>{rule.id} / {rule.version}</option>)}
        </select>
        <button className="btn" disabled={busy || !ruleId} onClick={() => void automatic()}>查询并自动判定</button>
      </div>}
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
