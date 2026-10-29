import { useEffect, useState } from 'react'
import { Button } from '@mantine/core'
import { RuntimeLogs } from './RuntimeLogs'

// 操作日志:谁在什么时候做了什么。
//
// 管理日志与逐操作明细分别展示；请求记录不能当成设备效果已验证。

type Entry = {
  username: string
  action: string
  target?: string
  detail?: string
  ip?: string
  at: number
}

// 动作名翻译。用映射而不是在后端存中文:后端存的是稳定的机器标识
// (device:remove 这种),显示成什么话是界面的事,改文案不用动数据。
const ACTION: Record<string, { label: string; danger?: boolean }> = {
  'device:remove': { label: '移除设备', danger: true },
  'device:edit': { label: '修改设备' },
  'token:issue': { label: '发放卡密' },
  'token:revoke': { label: '吊销卡密', danger: true },
  'member:add': { label: '添加成员' },
  'member:update': { label: '修改成员权限' },
  'member:remove': { label: '移除成员', danger: true },
  'settings:edit': { label: '修改系统设置' },
  'shell:run': { label: '下发 shell 脚本', danger: true },
  'kernel:push': { label: '推送内核更新' },
  'flow:run': { label: '执行脚本' },
  'brain:run': { label: 'AI 执行' },
  'dispatch': { label: '素材派发' },
}

export function Audit() {
  const [list, setList] = useState<Entry[]>([])
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(false)

  const load = () => {
    setLoading(true)
    return fetch('/api/audit')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((d) => { setList(d || []); setErr('') })
      .catch((e) => setErr(String(e.message || e)))
      .finally(() => setLoading(false))
  }

  useEffect(() => { void load() }, [])

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <h2 className="page-title">操作日志</h2>
          <p className="page-sub">管理操作与设备操作明细</p>
        </div>
        <Button size="xs" variant="default" loading={loading} onClick={() => void load()}>刷新</Button>
      </div>

      {err && <div className="page-err">{err}</div>}

      <div className="tablewrap">
        <table className="dtable">
          <thead>
            <tr><th style={{ width: 160 }}>时间</th><th style={{ width: 120 }}>谁</th><th>做了什么</th><th>对象</th><th style={{ width: 130 }}>来源</th></tr>
          </thead>
          <tbody>
            {list.map((e, i) => {
              const a = ACTION[e.action]
              return (
                <tr key={i}>
                  <td className="mono dim">{new Date(e.at * 1000).toLocaleString()}</td>
                  <td>{e.username}</td>
                  <td className={a?.danger ? 'act-danger' : ''}>
                    {a?.label || e.action}
                    {e.detail && <span className="dim"> · {e.detail}</span>}
                  </td>
                  <td className="mono dim">{e.target || '—'}</td>
                  <td className="mono dim">{e.ip || '—'}</td>
                </tr>
              )
            })}
            {!list.length && !loading && (
              <tr><td colSpan={5} className="dim" style={{ textAlign: 'center', padding: 28 }}>还没有记录</td></tr>
            )}
          </tbody>
        </table>
      </div>
      <InteractionEvents />
      <RuntimeLogs />
    </div>
  )
}

type Interaction = {
  id: string; actorId: string; source: string; action: string
  targetKind: string; targetId: string; runId?: string; phase: string; at: number
}
type EventPage = { items: Interaction[]; beforeAt?: number; beforeId?: string }
const PHASE: Record<string, string> = {
  verified: '已核对', starting: '开始处理', acknowledged: '设备已受理', requested: '请求已接收', returned: '工具或步骤已返回', failed: '执行报告失败', unknown: '结果未知，需核对',
}
const SOURCE: Record<string, string> = { materials: '素材管理', kernel_update: '内核升级', provisioning: '装机与归属', console: '控制台', workflow: '流程', mcp: '工具', admin: '设备管理' }

function InteractionEvents() {
  const [page, setPage] = useState<EventPage>({ items: [] })
  const [device, setDevice] = useState('')
  const [appliedDevice, setAppliedDevice] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [generation, setGeneration] = useState(0)

  // 刷新或切换筛选时取消旧读取，避免旧页面覆盖新的筛选结果。
  useEffect(() => {
    const controller = new AbortController()
    setBusy(true)
    const query = new URLSearchParams({ limit: '100' })
    if (appliedDevice) query.set('deviceId', appliedDevice)
    fetch('/api/audit/events?' + query, { signal: controller.signal })
      .then(async response => { if (!response.ok) throw new Error(await response.text()); return response.json() as Promise<EventPage> })
      .then(result => { setPage(result); setError('') })
      .catch(reason => { if (!controller.signal.aborted) setError(String(reason)) })
      .finally(() => { if (!controller.signal.aborted) setBusy(false) })
    return () => controller.abort()
  }, [appliedDevice, generation])

  const loadOlder = async () => {
    if (busy || !page.beforeAt || !page.beforeId) return
    setBusy(true)
    try {
      const query = new URLSearchParams({ limit: '100', beforeAt: String(page.beforeAt), beforeId: page.beforeId })
      if (appliedDevice) query.set('deviceId', appliedDevice)
      const response = await fetch('/api/audit/events?' + query)
      if (!response.ok) throw new Error(await response.text())
      const next = await response.json() as EventPage
      setPage(previous => ({ ...next, items: [...previous.items, ...next.items] }))
      setError('')
    } catch (reason) { setError(String(reason)) } finally { setBusy(false) }
  }

  return <section style={{ marginTop: 24 }}>
    <h3>操作明细</h3>
    <p className="page-sub">包含控制台点击请求、流程步骤和工具调用。已返回不代表业务效果已验证；输入正文和凭据不在此展示。</p>
    <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
      <input aria-label="筛选设备ID" placeholder="设备ID，留空查看当前可见记录" value={device} disabled={busy} onChange={event => setDevice(event.target.value)} />
      <Button size="xs" variant="default" disabled={busy} onClick={() => { setAppliedDevice(device.trim()); setGeneration(value => value + 1) }}>查询 / 刷新</Button>
    </div>
    {error && <div className="page-err">{error}</div>}
    <div className="tablewrap"><table className="dtable">
      <thead><tr><th>时间</th><th>发起身份</th><th>来源</th><th>操作</th><th>目标</th><th>阶段</th><th>运行</th></tr></thead>
      <tbody>{page.items.map(event => <tr key={event.id}>
        <td className="mono dim">{new Date(event.at).toLocaleString()}</td>
        <td className="mono dim">{event.actorId || '—'}</td>
        <td>{SOURCE[event.source] || event.source}</td><td>{event.action}</td>
        <td className="mono dim">{event.targetId}</td><td>{PHASE[event.phase] || event.phase}</td>
        <td className="mono dim">{event.runId || '—'}</td>
      </tr>)}</tbody>
    </table></div>
    {!page.items.length && !busy && !error && <p className="dim">没有可见操作记录</p>}
    {!!page.beforeAt && page.items.length < 1000 && <Button size="xs" variant="default" loading={busy} onClick={() => void loadOlder()}>加载更早记录</Button>}
    {page.items.length >= 1000 && <p className="dim">已显示1000条，请按设备筛选后继续查询。</p>}
  </section>
}
