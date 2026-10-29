import { useEffect, useRef, useState } from 'react'
import { Button } from '@mantine/core'

type Entry = { id: string; deviceId?: string; at: number; level: string; text: string }
type Page = { items: Entry[]; beforeAt?: number; beforeId?: string }

// 历史诊断日志与操作审计分别展示，诊断文本不能证明动作成功。
export function RuntimeLogs() {
  const [device, setDevice] = useState('')
  const [filter, setFilter] = useState('')
  const [revision, setRevision] = useState(0)
  const [page, setPage] = useState<Page>({ items: [] })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const pending = useRef<AbortController | null>(null)
  const generation = useRef(0)

  const load = async (older: boolean, selected: string, token: number) => {
    pending.current?.abort()
    const controller = new AbortController()
    pending.current = controller
    setBusy(true)
    const query = new URLSearchParams({ limit: '100' })
    if (selected) query.set('deviceId', selected)
    if (older && page.beforeAt && page.beforeId) {
      query.set('beforeAt', String(page.beforeAt))
      query.set('beforeId', page.beforeId)
    }
    try {
      const response = await fetch('/api/logs?' + query, { signal: controller.signal })
      if (!response.ok) throw new Error((await response.text()).trim() || `读取失败 (${response.status})`)
      const next = await response.json() as Page
      if (generation.current !== token || controller.signal.aborted) return
      setPage(previous => ({ ...next, items: older ? [...previous.items, ...next.items] : next.items }))
      setError('')
    } catch (reason) {
      if (generation.current === token && !controller.signal.aborted) setError(String(reason))
    } finally {
      if (generation.current === token && !controller.signal.aborted) setBusy(false)
    }
  }

  useEffect(() => {
    const token = ++generation.current
    setPage({ items: [] })
    void load(false, filter, token)
    return () => { ++generation.current; pending.current?.abort() }
    // 首次及筛选变化时刷新；更早页面使用当前游标，不作为自动加载依赖。
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [filter, revision])

  return <section style={{ marginTop: 24 }}>
    <h3>历史诊断日志</h3>
    <p className="page-sub">展示已保存且未到期的运行提示。日志可能因过载或存储故障缺失；操作是否发生请结合操作明细和运行记录核对。</p>
    <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
      <input aria-label="诊断日志设备ID" placeholder="设备ID，留空查看可见记录" value={device} onChange={event => setDevice(event.target.value)} />
      <Button size="xs" variant="default" onClick={() => { setFilter(device.trim()); setRevision(value => value + 1) }}>查询</Button>
    </div>
    {error && <p role="alert" className="page-err">{error}</p>}
    <div className="tablewrap" style={{ maxHeight: 420, overflow: 'auto' }}>
      <table className="dtable"><thead><tr><th>时间</th><th>设备</th><th>级别</th><th>内容</th></tr></thead>
        <tbody>{page.items.map(entry => <tr key={entry.id}>
          <td>{new Date(entry.at).toLocaleString()}</td><td>{entry.deviceId || '—'}</td><td>{entry.level}</td>
          <td style={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>{entry.text}</td>
        </tr>)}{!page.items.length && !busy && <tr><td colSpan={4}>暂无可见历史日志</td></tr>}</tbody>
      </table>
    </div>
    <Button size="xs" variant="default" style={{ marginTop: 8 }} loading={busy}
      disabled={busy || !page.beforeAt || !page.beforeId || page.items.length >= 2000}
      onClick={() => void load(true, filter, generation.current)}>加载更早记录</Button>
    {page.items.length >= 2000 && <p className="page-sub">本次已展示 2000 条，请按设备筛选后继续查询。</p>}
  </section>
}
