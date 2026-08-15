import { useEffect, useState } from 'react'
import { useStore } from '../store'

// 任务页:看每次派发的进度。
//
// 存在的理由很直接 —— 点完"立即派发"之后,在此之前你完全不知道发没发成功。
// 一次派发可能是 3 条素材 × 2 台设备 = 6 份活,跑上好几分钟,期间必须能回答:
// 哪份在跑、跑到第几步、哪份排着队、哪份失败了、为什么失败。

type ItemState = 'waiting' | 'working' | 'done' | 'failed'
type Item = {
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
type Batch = { id: string; flow: string; createdAt: number; jobs: Item[] }

const LABEL: Record<ItemState, string> = {
  waiting: '排队中', working: '执行中', done: '完成', failed: '失败',
}

export function Tasks() {
  const devices = useStore((s) => s.devices)
  const [batches, setBatches] = useState<Batch[]>([])
  const [err, setErr] = useState('')

  const load = () =>
    fetch('/api/dispatch/status')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((d) => { setBatches(d || []); setErr('') })
      .catch((e) => setErr(String(e.message || e)))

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
      {!batches.length && !err && <p className="hint">还没有派发过任务。去素材库选素材 → 派发到设备。</p>}

      {batches.map((b) => {
        const done = b.jobs.filter((t) => t.state === 'done').length
        const failed = b.jobs.filter((t) => t.state === 'failed').length
        const active = b.jobs.length - done - failed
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
                {active > 0 && <span className="run">进行中 {active}</span>}
                <span className="hint">/ 共 {b.jobs.length}</span>
              </span>
            </div>

            {b.jobs.map((it) => {
              const pct = it.steps > 0 ? Math.round((it.step / it.steps) * 100) : 0
              return (
                <div key={it.id} className={'tk-item ' + it.state}>
                  <span className="tk-dev">{nameOf(it.deviceId)}</span>
                  <span className="tk-mat">{it.title}</span>
                  <span className={'tk-state ' + it.state}>{LABEL[it.state]}</span>
                  {/* 进度条只在跑起来之后才有意义;排队中显示 0 会让人以为卡在第一步 */}
                  {it.state === 'working' && (
                    <>
                      <span className="tk-bar"><i style={{ width: pct + '%' }} /></span>
                      <span className="tk-step">{it.step}/{it.steps}</span>
                    </>
                  )}
                  {it.state === 'done' && <span className="tk-step">{it.steps} 步 · {dur(it)}</span>}
                  {it.state === 'waiting' && <span className="hint">等前面的跑完</span>}
                  {it.error && <span className="tk-err" title={it.error}>{it.error}</span>}
                </div>
              )
            })}
          </div>
        )
      })}
    </main>
  )
}
