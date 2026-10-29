import { useEffect, useState } from 'react'
import { useStore, usePerm } from '../../app/store'
import { DeviceSafety } from './DeviceSafety'
import { RunEvidence } from './RunEvidence'
import { Schedules } from '../schedules/Schedules'

// 任务页:看每次派发的进度。
//
// 存在的理由很直接 —— 点完"立即派发"之后,在此之前你完全不知道发没发成功。
// 一次派发可能是 3 条素材 × 2 台设备 = 6 份活,跑上好几分钟,期间必须能回答:
// 哪份在跑、跑到第几步、哪份排着队、哪份失败了、为什么失败。

type ItemState = 'waiting' | 'working' | 'suspended' | 'done' | 'completed' | 'failed' | 'canceled' | 'canceling' | 'interrupted'
type Item = {
	 outcome?: { stopReason: string; success?: boolean; successBy: string }
  id: string
  deviceId: string
  title: string
  flow: string
  state: ItemState
  step: number
  steps: number
  error?: string
  queuedAt: number
  startedAt?: number
  endedAt?: number
}
type Batch = { id: string; flow: string; createdAt: number; jobs: Item[]; live?: boolean }
type SavedRun = Omit<Item, 'state' | 'queuedAt'> & {
  batchId: string; createdAt: number
  state: 'queued' | 'running' | 'waiting' | 'succeeded' | 'completed' | 'failed' | 'canceled' | 'canceling' | 'interrupted'
}
type RunEvent = { runId: string; sequence: number; state: SavedRun['state']; step: number; at: number }
type EventPage = { items: RunEvent[]; nextSequence: number; throughSequence: number; hasMore: boolean }
const EVENT_LABEL: Record<SavedRun['state'], string> = {
  queued: '已入队', running: '执行进度', succeeded: '已完成', failed: '执行失败',
  waiting: '等待人工确认或回调，进度已保存',
  completed: '执行结束，结果待验证',
  canceled: '已取消', canceling: '请求取消', interrupted: '执行中断，需核对',
}

// 只把专门核对过的内核运行身份展示为升级已核对，不提升普通业务流程的成功状态。
const verifiedUpgrade = (item: Item) => item.state === 'completed' && item.outcome?.success === true
  && item.outcome.stopReason === 'kernel_runtime_verified' && item.outcome.successBy === 'new_session_runtime_sha256'

const LABEL: Record<ItemState, string> = {
  waiting: '排队中', working: '执行中', done: '完成', failed: '失败', canceled: '已取消',
  suspended: '等待确认或回调',
  canceling: '正在取消', interrupted: '已中断，需核对',
  completed: '待验证',
}

const STOP_REASON: Record<string, string> = {
  finished: '执行结束', canceled: '已停止', takeover: '需要人工接管',
  stuck: '连续无进展', max_steps: '达到步数上限', model_failed: '模型调用失败',
  perceive_failed: '设备观察失败', no_action: '模型未给出动作', crashed: '执行器异常',
  setup_failed: '初始化失败', loop: '重复循环',
  prepared: '已准备发布页面',
  flow_returned: '流程执行结束，业务效果待验证',
  dispatch_lease_expired: '执行者失联，已中断并隔离设备',
  queued_dispatch_expired: '排队超过有效期，未执行',
  waiting_dispatch_expired: '等待及恢复宽限期已过，任务已取消',
  execution_failed: '执行未正常结束',
  update_acknowledged: '设备返回更新回执，重连及实际版本待验证',
  kernel_runtime_verified: '新版内核已稳定重连，运行版本与 SHA256 已核对',
  update_unconfirmed: '尚未取得更新回执',
}

export function Tasks() {
  const devices = useStore((s) => s.devices)
  const [batches, setBatches] = useState<Batch[]>([])
  const [err, setErr] = useState('')
  const [expanded, setExpanded] = useState<string | null>(null)
  const [events, setEvents] = useState<RunEvent[]>([])
  const [eventError, setEventError] = useState('')
  const [loadingEvents, setLoadingEvents] = useState(false)
  const [eventAfter, setEventAfter] = useState(0)
  const [eventThrough, setEventThrough] = useState(0)
  const [moreEvents, setMoreEvents] = useState(false)
	const canControl = usePerm('device:control')
  const canRun = usePerm('flow:run')
	const [stopping, setStopping] = useState<Record<string, boolean>>({})

  // 每次打开重新读取，避免把旧事件当作运行中的最新结果。
  const showEvents = async (id: string) => {
    if (expanded === id) { setExpanded(null); return }
    setEventAfter(0); setEventThrough(0); setMoreEvents(false)
    setExpanded(id)
  }

  useEffect(() => {
    if (!expanded) return
    const controller = new AbortController()
    if (eventAfter === 0) setEvents([])
    setEventError('')
    setLoadingEvents(true)
    fetch('/api/runs?id=' + encodeURIComponent(expanded) + '&events=1&page=1&limit=100&afterSequence=' + eventAfter + '&throughSequence=' + eventThrough, { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(await response.text())
        return response.json() as Promise<EventPage>
      })
      .then((page) => {
        if (controller.signal.aborted) return
        setEvents((previous) => (eventAfter === 0 ? page.items : [...previous, ...page.items]).slice(-5000))
        setEventThrough(page.throughSequence); setMoreEvents(page.hasMore)
      })
      .catch((error) => { if (!controller.signal.aborted) setEventError(String(error)) })
      .finally(() => { if (!controller.signal.aborted) setLoadingEvents(false) })
    return () => controller.abort()
  }, [expanded, eventAfter])

	const stopBatch = async (id: string) => {
		setStopping((state) => ({ ...state, [id]: true }))
		try {
			const response = await fetch('/api/dispatch/stop', {
				method: 'POST', headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ batchId: id }),
			})
			if (!response.ok) throw new Error(await response.text())
			await load()
		} catch (error) {
			setErr(error instanceof Error ? error.message : String(error))
			setStopping((state) => ({ ...state, [id]: false }))
		}
	}

  const stopRun = async (id: string) => {
    setStopping((state) => ({ ...state, [id]: true }))
    try {
      const response = await fetch('/api/runs/cancel?runId=' + encodeURIComponent(id), { method: 'POST' })
      if (!response.ok) throw new Error(await response.text())
      await load()
    } catch (error) { setErr(error instanceof Error ? error.message : String(error)) }
    finally { setStopping((state) => ({ ...state, [id]: false })) }
  }

  const load = async () => {
    try {
      const responses = await Promise.all([fetch('/api/dispatch/status'), fetch('/api/runs')])
      for (const response of responses) if (!response.ok) throw new Error('HTTP ' + response.status)
      const [current, saved] = await Promise.all(responses.map((response) => response.json())) as [Batch[], SavedRun[]]
      const merged = new Map<string, Batch>((current || []).map((batch) => [batch.id, { ...batch, live: true }]))
      const states: Record<SavedRun['state'], ItemState> = {
        queued: 'waiting', running: 'working', succeeded: 'done', failed: 'failed',
        waiting: 'suspended',
        completed: 'completed',
        canceled: 'canceled', canceling: 'canceling', interrupted: 'interrupted',
      }
      // 数据库是跨实例状态的来源；本地批次只补充进程内错误和计时信息。
      for (const run of saved || []) {
        let batch = merged.get(run.batchId)
        if (!batch) {
          batch = { id: run.batchId, flow: run.flow, createdAt: run.createdAt, jobs: [], live: false }
          merged.set(run.batchId, batch)
        }
        const index = batch.jobs.findIndex((item) => item.id === run.id)
        const local = index >= 0 ? batch.jobs[index] : undefined
        const item = { ...local, ...run, state: states[run.state], queuedAt: run.createdAt,
          error: local?.state === states[run.state] ? local.error : undefined }
        if (index >= 0) batch.jobs[index] = item
        else batch.jobs.push(item)
      }
      setBatches([...merged.values()].sort((a, b) => b.createdAt - a.createdAt))
      setErr('')
    } catch (error) { setErr(error instanceof Error ? error.message : String(error)) }
  }

  // 轮询而不是只靠 WS 推送:推送会在页面没打开时错过,进来看到的就是空的。
  // 3 秒一次足够 —— 一份活要跑几分钟,再快也没有新信息。
  useEffect(() => {
    load()
    const t = setInterval(load, 3000)
    return () => clearInterval(t)
  }, [])

  const nameOf = (id: string) => devices.find((d) => d.id === id)?.name || id
  const fmt = (ms?: number) => (ms ? new Date(ms).toLocaleTimeString('zh-CN', { hour12: false }) : '')
  const dur = (it: Item) =>
    it.startedAt && it.endedAt ? `${Math.round((it.endedAt - it.startedAt) / 1000)}s` : ''

  return (
    <main className="tasks">
      <div className="tk-head">
        <h3>任务</h3>
        <span className="hint">同一台设备上的任务排队依次执行,不同设备并行</span>
        <div className="spacer" />
        <button className="btn" onClick={load}>刷新</button>
      </div>

      {err && <div className="mat-err">{err}</div>}
      <DeviceSafety />
      <Schedules />
      <p className="hint">历史区最多展示最近 100 条运行记录，较早批次可能只展示部分任务。事件记录反映执行状态，具体手机操作仍以设备结果为准。</p>
      {!batches.length && !err && <p className="hint">还没有派发过任务。去素材库选素材 → 派发到设备。</p>}

      {batches.map((b) => {
        const done = b.jobs.filter((t) => t.state === 'done' || verifiedUpgrade(t)).length
        const failed = b.jobs.filter((t) => t.state === 'failed').length
		const canceled = b.jobs.filter((t) => t.state === 'canceled').length
        const interrupted = b.jobs.filter((t) => t.state === 'interrupted').length
        const completed = b.jobs.filter((t) => t.state === 'completed' && !verifiedUpgrade(t)).length
        const active = b.jobs.length - done - failed - canceled - interrupted - completed
        return (
          <div key={b.id} className="tk-batch">
            <div className="tk-batch-head">
              <b>{b.flow}</b>
              <span className="hint">{fmt(b.createdAt)}</span>
              <div className="spacer" />
              {/* 一眼看清这批的结果,不用去数下面那些行 */}
              <span className="tk-sum">
                {done > 0 && <span className="ok">完成 {done}</span>}
                {failed > 0 && <span className="bad">失败 {failed}</span>}
				{canceled > 0 && <span className="hint">已取消 {canceled}</span>}
                {interrupted > 0 && <span className="bad">已中断 {interrupted}</span>}
                {completed > 0 && <span className="hint">结果待验证 {completed}</span>}
                {active > 0 && <span className="run">{b.live ? '进行中' : '状态待核对'} {active}</span>}
                <span className="hint">/ 共 {b.jobs.length}</span>
              </span>
			  {canControl && b.live && active > 0 && <button className="btn" disabled={stopping[b.id]} onClick={() => stopBatch(b.id)}>
				{stopping[b.id] ? '正在停止…' : '停止批次'}
			  </button>}
            </div>
            {!b.live && <p className="hint">此批次来自持久记录，可能由其他实例执行；未开始任务和已保存的等待节点可被重新领取，在途动作不会自动重放。</p>}

            {b.jobs.map((it) => {
              const pct = it.steps > 0 ? Math.round((it.step / it.steps) * 100) : 0
              return (
                <div key={it.id}>
                <div className={'tk-item ' + it.state}>
                  <span className="tk-dev">{nameOf(it.deviceId)}</span>
                  <span className="tk-mat">{it.title}</span>
                  <span className={'tk-state ' + it.state}>{verifiedUpgrade(it) ? '内核已核对' : LABEL[it.state]}</span>
                  {/* 进度条只在跑起来之后才有意义;排队中显示 0 会让人以为卡在第一步 */}
                  {it.state === 'working' && (
                    <>
                      <span className="tk-bar"><i style={{ width: pct + '%' }} /></span>
                      <span className="tk-step">{it.step}/{it.steps}</span>
                    </>
                  )}
                  {(it.state === 'done' || it.state === 'completed') && <span className="tk-step">{it.step}/{it.steps} 步 · {dur(it)}</span>}
                  {b.live && it.state === 'waiting' && <span className="hint">等前面的跑完</span>}
                  {it.error && <span className="tk-err" title={it.error}>{it.error}</span>}
                  {it.outcome && <span className="hint">{STOP_REASON[it.outcome.stopReason] || it.outcome.stopReason}</span>}
                  {it.state === 'suspended' && <p className="hint">进度已保存，等待返回后会重新检查权限并接续。此设备保留给当前流程；如需人工操作，请先停止任务。</p>}
                  {canControl && canRun && ['waiting', 'working', 'suspended'].includes(it.state) && <button className="btn" disabled={stopping[it.id]} onClick={() => void stopRun(it.id)}>
                    {stopping[it.id] ? '正在请求…' : '请求取消运行'}
                  </button>}
                  <button className="btn" aria-expanded={expanded === it.id} onClick={() => showEvents(it.id)}>
                    {expanded === it.id ? '收起记录' : '查看记录'}
                  </button>
                </div>
                {expanded === it.id && <div className="hint" aria-live="polite">
                  {loadingEvents && <p>正在读取记录…</p>}
                  {eventError && <p className="mat-err">{eventError}</p>}
                  {!loadingEvents && !eventError && events.length === 0 && <p>暂无持久事件记录。</p>}
                  <ol>{events.map((event) => <li key={event.sequence}>
                    {new Date(event.at).toLocaleString('zh-CN', { hour12: false })} · {EVENT_LABEL[event.state]} · 进度 {event.step}/{it.steps}
                  </li>)}</ol>
                  {moreEvents && <button className="btn" disabled={loadingEvents} onClick={() => setEventAfter(events[events.length - 1]?.sequence || 0)}>加载后续记录</button>}
                  <RunEvidence runId={it.id} runState={it.state} />
                </div>}
                </div>
              )
            })}
          </div>
        )
      })}
    </main>
  )
}
