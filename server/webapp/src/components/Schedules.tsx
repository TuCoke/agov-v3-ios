import { useEffect, useState } from 'react'
import { usePerm } from '../store'

type Schedule = { id: string; name: string; enabled: boolean; version: number; nextAt: number; everySeconds: number; canManage: boolean }
type Occurrence = { id: string; dueAt: number; state: string; operationId?: string; batchId?: string }

// 定时定义由能力配置接口创建；任务页提供持久状态、触发记录和停用入口。
export function Schedules() {
  const allowed = usePerm('tool:view')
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

  if (!allowed) return null
  const label: Record<string, string> = { claimed: '执行中或待核对', succeeded: '调用已返回', failed: '调用失败，已停用', unknown: '结果未知，已停用' }
  return <section className="tk-batch">
    <h4>定时调度</h4>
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
