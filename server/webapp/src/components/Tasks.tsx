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
  设备: string
  素材: string
  流程: string
  状态: ItemState
  当前步: number
  总步数: number
  错误?: string
  入队: number
  开始?: number
  结束?: number
}
type Batch = { id: string; 流程: string; 创建: number; 任务: Item[] }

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
    it.开始 && it.结束 ? `${Math.round((it.结束 - it.开始) / 1000)}s` : ''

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
        const done = b.任务.filter((t) => t.状态 === 'done').length
        const failed = b.任务.filter((t) => t.状态 === 'failed').length
        const active = b.任务.length - done - failed
        return (
          <div key={b.id} className="tk-batch">
            <div className="tk-batch-head">
              <b>{b.流程}</b>
              <span className="hint">{fmt(b.创建)}</span>
              <div className="spacer" />
              {/* 一眼看清这批的结果,不用去数下面那些行 */}
              <span className="tk-sum">
                {done > 0 && <span className="ok">完成 {done}</span>}
                {failed > 0 && <span className="bad">失败 {failed}</span>}
                {active > 0 && <span className="run">进行中 {active}</span>}
                <span className="hint">/ 共 {b.任务.length}</span>
              </span>
            </div>

            {b.任务.map((it) => {
              const pct = it.总步数 > 0 ? Math.round((it.当前步 / it.总步数) * 100) : 0
              return (
                <div key={it.id} className={'tk-item ' + it.状态}>
                  <span className="tk-dev">{nameOf(it.设备)}</span>
                  <span className="tk-mat">{it.素材}</span>
                  <span className={'tk-state ' + it.状态}>{LABEL[it.状态]}</span>
                  {/* 进度条只在跑起来之后才有意义;排队中显示 0 会让人以为卡在第一步 */}
                  {it.状态 === 'working' && (
                    <>
                      <span className="tk-bar"><i style={{ width: pct + '%' }} /></span>
                      <span className="tk-step">{it.当前步}/{it.总步数}</span>
                    </>
                  )}
                  {it.状态 === 'done' && <span className="tk-step">{it.总步数} 步 · {dur(it)}</span>}
                  {it.状态 === 'waiting' && <span className="hint">等前面的跑完</span>}
                  {it.错误 && <span className="tk-err" title={it.错误}>{it.错误}</span>}
                </div>
              )
            })}
          </div>
        )
      })}
    </main>
  )
}
