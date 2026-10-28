import { useEffect, useState } from 'react'
import { usePerm } from '../../app/store'

type Schedule = { id: string; name: string; enabled: boolean; version: number; nextAt: number; everySeconds: number; canManage: boolean }
type SchemaField = { type?: string; enum?: unknown[]; description?: string; maxLength?: number }
type Capability = { name: string; description: string; targetKind: string; targetId: string; dynamicTarget?: boolean; inputSchema: { properties?: Record<string, SchemaField>; required?: string[] } }

type Occurrence = { id: string; dueAt: number; state: string; operationId?: string; batchId?: string }

// 定时定义由能力配置接口创建；任务页提供持久状态、触发记录和停用入口。
export function Schedules() {
  const allowed = usePerm('tool:view')
  const canCreate = usePerm('tool:invoke')
  const [capabilities, setCapabilities] = useState<Capability[]>([])
  const [capabilityName, setCapabilityName] = useState('')
  const [name, setName] = useState('')
  const [targetId, setTargetId] = useState('')
  const [mode, setMode] = useState('once')
  const [nextAt, setNextAt] = useState('')
  const [interval, setInterval] = useState('3600')
  const [cron, setCron] = useState('0 9 * * 1-5')
  const [timeZone, setTimeZone] = useState(Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC')
  const [excludedDates, setExcludedDates] = useState('')
  const [parameters, setParameters] = useState<Record<string, string>>({})
  const capability = capabilities.find((item) => item.name === capabilityName)

  useEffect(() => {
    if (!allowed || !canCreate) return
    const controller = new AbortController()
    fetch('/api/capabilities', { signal: controller.signal })
      .then(async (response) => { if (!response.ok) throw new Error(await response.text()); return response.json() as Promise<Capability[]> })
      .then((value) => { if (!controller.signal.aborted) setCapabilities(value) })
      .catch((err) => { if (!controller.signal.aborted) setError(String(err)) })
    return () => controller.abort()
  }, [allowed, canCreate])

  const [items, setItems] = useState<Schedule[]>([])
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [selected, setSelected] = useState('')
  const [occurrences, setOccurrences] = useState<Occurrence[]>([])
  const [refresh, setRefresh] = useState(0)

  useEffect(() => {
    if (!allowed) return
    const controller = new AbortController()
    setError('')
    fetch('/api/schedules', { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(await response.text())
        return response.json() as Promise<Schedule[]>
      })
      .then((value) => { if (!controller.signal.aborted) setItems(value) })
      .catch((err) => { if (!controller.signal.aborted) setError(String(err)) })
    return () => controller.abort()
  }, [allowed, refresh])

  useEffect(() => {
    setOccurrences([])
    if (!allowed || !selected) return
    const controller = new AbortController()
    fetch('/api/schedules?id=' + encodeURIComponent(selected) + '&occurrences=1', { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(await response.text())
        return response.json() as Promise<Occurrence[]>
      })
      .then((value) => { if (!controller.signal.aborted) setOccurrences(value) })
      .catch((err) => { if (!controller.signal.aborted) setError(String(err)) })
    return () => controller.abort()
  }, [allowed, selected, refresh])

  const disable = async (item: Schedule) => {
    setBusy(true); setError('')
    try {
      const response = await fetch('/api/schedules', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'disable', id: item.id, version: item.version }),
      })
      if (!response.ok) throw new Error(await response.text())
      setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) }
    finally { setBusy(false) }
  }

  const create = async () => {
    if (!capability || !name.trim()) { setError('请填写名称并选择能力'); return }
    setBusy(true); setError('')
    try {
      const input: Record<string, unknown> = {}
      for (const [key, value] of Object.entries(parameters)) {
        if (value === '') continue
        const field = capability.inputSchema.properties?.[key]
        if (field?.type === 'integer' || field?.type === 'number') {
          const number = Number(value)
          if (!Number.isFinite(number) || (field.type === 'integer' && !Number.isInteger(number))) throw new Error(key + ' 需要有效数字')
          input[key] = number
        } else if (field?.type === 'boolean') input[key] = value === 'true'
        else if (field?.type === 'object' || field?.type === 'array') input[key] = JSON.parse(value)
        else input[key] = value
      }
      const timestamp = mode === 'cron' ? 0 : nextAt ? new Date(nextAt).getTime() : Date.now() + 60000
      if (!Number.isFinite(timestamp)) throw new Error('执行时间无效')
      const response = await fetch('/api/schedules', {
        method: 'POST', headers: { 'Content-Type': 'application/json', 'Idempotency-Key': 'schedule-' + crypto.randomUUID() },
        body: JSON.stringify({ name: name.trim(), enabled: true, nextAt: timestamp,
          everySeconds: mode === 'interval' ? Number(interval) : 0,
          cron: mode === 'cron' ? cron : '', timeZone: mode === 'cron' ? timeZone : '',
          calendar: { excludedDates: mode === 'cron' ? excludedDates.split(/[,\s]+/).filter(Boolean) : [] },
          request: { capability: capability.name, target: { kind: capability.targetKind, id: capability.dynamicTarget ? targetId : capability.targetId }, input },
        }),
      })
      if (!response.ok) throw new Error(await response.text())
      setName(''); setParameters({}); setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) } finally { setBusy(false) }
  }

  if (!allowed) return null
  const label: Record<string, string> = { claimed: '执行中或待核对', succeeded: '调用已返回', failed: '调用失败，已停用', unknown: '结果未知，已停用' }
  return <section className="tk-batch">
    <h4>定时调度</h4>
    {canCreate && <details><summary>创建定时任务</summary>
      <label>名称 <input value={name} maxLength={128} onChange={(event) => setName(event.target.value)} /></label>
      <label>调用能力 <select value={capabilityName} onChange={(event) => { setCapabilityName(event.target.value); setParameters({}) }}>
        <option value="">请选择</option>{capabilities.map((item) => <option key={item.name} value={item.name}>{item.description || item.name}</option>)}
      </select></label>
      {capability?.dynamicTarget && <label>目标设备 ID <input value={targetId} onChange={(event) => setTargetId(event.target.value)} /></label>}
      <label>执行方式 <select value={mode} onChange={(event) => setMode(event.target.value)}><option value="once">执行一次</option><option value="interval">固定间隔</option><option value="cron">日历计划</option></select></label>
      {mode !== 'cron' && <label>首次执行时间 <input type="datetime-local" value={nextAt} onChange={(event) => setNextAt(event.target.value)} /></label>}
      {mode === 'interval' && <label>间隔秒数（至少 60）<input type="number" min={60} value={interval} onChange={(event) => setInterval(event.target.value)} /></label>}
      {mode === 'cron' && <>
        <label>计划 <input value={cron} onChange={(event) => setCron(event.target.value)} /></label>
        <p className="hint">分、时、日、月、周；默认每周一至周五 9 点。支持数字、*、范围、逗号和 / 间隔。</p>
        <label>时区 <input value={timeZone} onChange={(event) => setTimeZone(event.target.value)} /></label>
        <label>排除日期 <input placeholder="2026-12-25, 2027-01-01" value={excludedDates} onChange={(event) => setExcludedDates(event.target.value)} /></label>
      </>}
      {capability && <details><summary>能力参数</summary>{Object.entries(capability.inputSchema.properties || {}).filter(([key]) => !['type', 'id', 'sessionId', 'requestId', 'deadlineAt', 'cmd'].includes(key)).map(([key, field]) => <label key={key}>{field.description || key}{capability.inputSchema.required?.includes(key) ? '（必填）' : ''}
        {field.type === 'boolean' ? <select value={parameters[key] || ''} onChange={(event) => setParameters((values) => ({ ...values, [key]: event.target.value }))}><option value="">使用默认值</option><option value="true">是</option><option value="false">否</option></select>
          : <input type={field.type === 'number' || field.type === 'integer' ? 'number' : 'text'} value={parameters[key] || ''} onChange={(event) => setParameters((values) => ({ ...values, [key]: event.target.value }))} />}
      </label>)}</details>}
      <button className="btn" disabled={busy || !capability} onClick={create}>创建并启用</button>
    </details>}
    <p className="hint">最近 200 项。失败或结果未知会停用后续触发；服务重启不会自动重播未确认操作。</p>
    <p className="hint">停用只取消后续触发及当前调用；已经预约的流程批次请在任务列表单独停止。</p>
    <button className="btn" disabled={busy} onClick={() => setRefresh((value) => value + 1)}>刷新定时任务</button>
    {error && <p role="alert">{error}</p>}
    {!items.length && !error && <p className="hint">暂无已配置的定时任务。</p>}
    {items.map((item) => <div key={item.id}>
      <span>{item.name} · {item.enabled ? '已启用，下次 ' + new Date(item.nextAt).toLocaleString('zh-CN') : '已停用或单次已领取'}</span>
      <button className="btn" disabled={busy} onClick={() => setSelected((value) => value === item.id ? '' : item.id)}>触发记录</button>
      {item.enabled && item.canManage && <button className="btn" disabled={busy} onClick={() => disable(item)}>停用</button>}
      {selected === item.id && <ol>{occurrences.map((entry) => <li key={entry.id}>
        {new Date(entry.dueAt).toLocaleString('zh-CN')} · {label[entry.state] || entry.state}{entry.operationId ? ' · 操作 ' + entry.operationId : ''}{entry.batchId ? ' · 批次 ' + entry.batchId : ''}
      </li>)}</ol>}
    </div>)}
  </section>
}
