import { useEffect, useRef, useState } from 'react'
import { usePerm } from '../../app/store'
import { jsonRequest } from '../../services/http'

type Evidence = { id: string; sha256: string }
type Verification = { version: number; actorId: string; verdict: string; source: string; ruleId?: string; ruleVersion?: string; operationId?: string; note: string; evidence: Evidence[]; createdAt: number }
type Rule = { id: string; version: string; background: boolean }
type VerificationJob = { id: string; ruleId: string; state: string; version: number; attempts: number; nextAt: number; deadline: number; errorCode?: string; lastOperationId?: string }
type JobEvent = { sequence: number; state: string; attempt: number; errorCode?: string; operationId?: string; at: number }
const JOB_STATE: Record<string, string> = { queued: '等待查询', running: '正在查询', confirmed: '已确认达到目标', rejected: '已确认未达到目标', exhausted: '已达查询上限或有效期，需人工处理', stopped: '已停止，需核对原因', canceled: '已取消' }
const JOB_ERROR: Record<string, string> = { query_failed: '查询未成功返回', permission_revoked: '身份或权限已变化', definition_changed: '规则或工具版本已变化', run_changed: '运行不再适用', manual_changed: '核对版本已被其他操作修改', invalid_result: '查询结果不符合契约', expired_output: '查询结果已过期', evidence_failed: '证据未能保存', lease_expired: '原查询进程失联，等待恢复', deadline: '超过有效期', attempts_exhausted: '达到查询次数上限', capacity: '后台预约容量不足', user_canceled: '用户取消' }
const requestID = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), (value) => value.toString(16).padStart(2, '0')).join('')

export function RunVerification({ runId, runState, evidence }: { runId: string; runState: string; evidence: Evidence[] }) {
  const canAudit = usePerm('audit:view')
  const canControl = usePerm('device:control')
  const canRun = usePerm('flow:run')
  const canTool = usePerm('tool:invoke')
  const [rules, setRules] = useState<Rule[]>([])
  const [ruleId, setRuleId] = useState('')
  const [items, setItems] = useState<Verification[]>([])
  const [jobs, setJobs] = useState<VerificationJob[]>([])
  const [historyId, setHistoryId] = useState('')
  const [history, setHistory] = useState<JobEvent[]>([])
  const pendingJob = useRef<{ signature: string; id: string } | null>(null)
  const [selected, setSelected] = useState<string[]>([])
  const [note, setNote] = useState('')
  const [verdict, setVerdict] = useState('confirmed')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [refresh, setRefresh] = useState(0)
  useEffect(() => {
    const controller = new AbortController()
    setItems([]); setJobs([]); setSelected([]); setNote(''); setError('')
    let loading = false
    const load = async () => {
      if (!canAudit || loading) return
      loading = true
      try {
        const query = '?runId=' + encodeURIComponent(runId)
        const [values, reservations] = await Promise.all([
          jsonRequest<Verification[]>('/api/runs/verifications' + query, { signal: controller.signal }),
          jsonRequest<VerificationJob[]>('/api/runs/verifications/jobs' + query, { signal: controller.signal }),
        ])
        if (!controller.signal.aborted) { setItems(values); setJobs(reservations) }
      } catch (err) { if (!controller.signal.aborted) setError(String(err)) } finally { loading = false }
    }
    void load()
    const timer = canAudit && runState === 'completed' ? setInterval(() => void load(), 5000) : undefined
    return () => { if (timer !== undefined) clearInterval(timer); controller.abort() }
  }, [runId, runState, canAudit, refresh])
  useEffect(() => { setHistoryId(''); setHistory([]); pendingJob.current = null }, [runId])
  useEffect(() => {
    const controller = new AbortController()
    if (canAudit && historyId) jsonRequest<JobEvent[]>('/api/runs/verifications/jobs?runId=' + encodeURIComponent(runId) + '&jobId=' + encodeURIComponent(historyId), { signal: controller.signal })
      .then((value) => { if (!controller.signal.aborted) setHistory(value) })
      .catch((err) => { if (!controller.signal.aborted) setError(String(err)) })
    return () => controller.abort()
  }, [runId, historyId, jobs, canAudit])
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
      const checkId = requestID()
      await jsonRequest('/api/runs/verifications/automatic?runId=' + encodeURIComponent(runId), {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ruleId, version: items[0]?.version || 0, checkId }),
      })
      setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) } finally { setBusy(false) }
  }
  const background = async () => {
    setBusy(true); setError('')
    try {
      const version = items[0]?.version || 0
      const signature = JSON.stringify([runId, ruleId, version])
      if (pendingJob.current?.signature !== signature) pendingJob.current = { signature, id: requestID() }
      await jsonRequest('/api/runs/verifications/jobs?runId=' + encodeURIComponent(runId), {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'create', ruleId, version, requestId: pendingJob.current!.id }),
      })
      pendingJob.current = null
      setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) } finally { setBusy(false) }
  }
  const cancelJob = async (job: VerificationJob) => {
    setBusy(true); setError('')
    try {
      await jsonRequest('/api/runs/verifications/jobs?runId=' + encodeURIComponent(runId), {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'cancel', id: job.id, version: job.version }),
      })
      setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) } finally { setBusy(false) }
  }
  return <section>
    <h5>业务结果核对</h5>
    <p className="hint">用户登录后可引用证据签署结论。修正结论会保留历史；不会重跑任务或解除设备隔离。</p>
    {error && <p role="alert">{error}</p>}
    {jobs.map((job) => <div key={job.id}>
      <p>后台核对 {job.ruleId} · {JOB_STATE[job.state] || job.state} · 已处理 {job.attempts} 轮<br />
        有效期至 {new Date(job.deadline).toLocaleString('zh-CN')}
        {job.errorCode && <><br />{JOB_ERROR[job.errorCode] || '查询异常，请查看操作记录'}</>}
        {job.lastOperationId && <><br />最近工具操作：{job.lastOperationId}</>}
      </p>
      {canControl && canRun && canTool && ['queued', 'running'].includes(job.state) && <button className="btn" disabled={busy} onClick={() => void cancelJob(job)}>取消后台核对</button>}
      <button className="btn" onClick={() => { setHistory([]); setHistoryId((value) => value === job.id ? '' : job.id) }}>查看查询历史</button>
      {historyId === job.id && <ol>{history.map((event) => <li key={event.sequence}>
        {new Date(event.at).toLocaleString('zh-CN')} · 第 {event.attempt} 轮 · {JOB_STATE[event.state] || event.state}
        {event.errorCode && <> · {JOB_ERROR[event.errorCode] || '查询异常'}</>}
        {event.operationId && <> · 工具操作 {event.operationId}</>}
      </li>)}</ol>}
    </div>)}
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
        {rules.find((rule) => rule.id === ruleId)?.background && <button className="btn" disabled={busy || jobs.some((job) => ['queued', 'running'].includes(job.state))} onClick={() => void background()}>预约后台持续核对</button>}
        <p className="hint">后台核对会按配置持续查询，服务重启后可恢复。人工签署或其他查询修改核对版本后，原后台预约会停止。</p>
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
