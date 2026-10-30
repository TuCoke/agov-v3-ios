import { useEffect, useState } from 'react'
import { useStore, usePerm } from '../../app/store'

// 内核在线更新只替换 agent.bin，原生库和模型通过独立发布链路管理。
// ACK 表示已受理；升级记录需等待新连接、运行版本和摘要核对。
type Kernel = { version: string; arch: string; size: number; sha256: string; url: string }

export function KernelUpdate({ onClose }: { onClose: () => void }) {
  const canRun = usePerm('device:admin')
  const devices = useStore((s) => s.devices)
  const [kernels, setKernels] = useState<Kernel[]>([])
  const [ver, setVer] = useState('')
  const [sel, setSel] = useState<Set<string>>(new Set())
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  useEffect(() => {
    fetch('/api/kernels')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((d: Kernel[]) => {
        const list = d || []
        setKernels(list)
        setVer((v) => v || (list[0] ? `${list[0].version}|${list[0].arch}` : ''))
      })
      .catch((e) => setErr('读取内核包失败: ' + (e.message || e)))
  }, [])

  const toggle = (id: string) =>
    setSel((p) => { const n = new Set(p); n.has(id) ? n.delete(id) : n.add(id); return n })

  const push = async () => {
    if (!canRun || !cur || !sel.size) return
    setBusy(true); setErr(''); setMsg('')
    try {
      const r = await fetch('/api/kernels/push', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({ deviceIds: [...sel], version: cur?.version, arch: cur?.arch }),
      })
      if (!r.ok) throw new Error((await r.text()).trim() || 'HTTP ' + r.status)
      const d = await r.json()
      // 设备要下载十几 MB 再替换并重启,不是点完就好了 —— 说清楚接下来会发生什么,
      // 免得看到设备短暂离线以为出了问题
      setMsg(`版本 ${d.version}：已预约 ${d.count} 台，批次 ${d.batchId}。请在任务页查看逐台结果；可在本面板的升级记录中查看重连、版本和摘要核对结果。`)
      setSel(new Set())
    } catch (e: any) {
      setErr(String(e.message || e))
    } finally {
      setBusy(false)
    }
  }

  const online = devices.filter((d) => d.online)
  const cur = kernels.find((k) => `${k.version}|${k.arch}` === ver)

  return (
    <div className="overlay" onClick={onClose}>
      <div className="settings" onClick={(e) => e.stopPropagation()}>
        <div className="bar">
          <span className="title">⬆ 内核更新</span>
          <span className="spacer" />
          <button className="btn" onClick={onClose}>关闭</button>
        </div>

        {!kernels.length && !err && (
          <p className="hint">
            还没有内核包。把 <b>kernel-&lt;版本&gt;-&lt;架构&gt;.bin</b> 放进服务端的
            <b> data/kernels/ </b>目录，文件内容为对应架构的裸 agent.bin。
          </p>
        )}

        {!!kernels.length && (
          <div className="setgroup">
            <label>目标版本</label>
            <select className="search" style={{ width: '100%' }} value={ver} onChange={(e) => setVer(e.target.value)}>
              {kernels.map((k) => (
                <option key={k.version + k.arch} value={`${k.version}|${k.arch}`}>
                  {k.version} · {k.arch} · {(k.size / 1048576).toFixed(1)} MB
                </option>
              ))}
            </select>
            {cur && <p className="hint">sha256 {cur.sha256.slice(0, 16)}… · 设备下载后会逐字节校验,对不上直接丢弃、不替换</p>}
          </div>
        )}

        <div className="setgroup">
          <label>推给哪些设备({sel.size} / {online.length} 台在线)</label>
          <div className="dev-pick">
            {!online.length && <span className="dim">没有在线设备</span>}
            {online.map((d) => (
              <span key={d.id} className={'chip' + (sel.has(d.id) ? ' on' : '')} onClick={() => toggle(d.id)}>
                {d.name || d.id}
              </span>
            ))}
          </div>
          {sel.size > 1 && (
            // 回滚依赖启动逻辑和备份可用，先更新一台再核对。
            // 万一是"能启动却连不上服务端",连推回滚的通道都没有 —— 所以先更一台。
            <p className="hint" style={{ color: 'var(--warn)' }}>
              建议先更 1 台，核对运行版本后再更新其他设备。回滚依赖备份和启动逻辑可运行，不能保证所有故障都能自动恢复。
            </p>
          )}
        </div>

        {msg && <p className="hint" style={{ color: 'var(--ok, #4caf50)' }}>{msg}</p>}
        {err && <div className="mat-err">{err}</div>}

        <KernelAutoPolicy enabled={canRun} kernels={kernels} cur={cur} />

        <KernelUpgradeHistory enabled={canRun} />

        <div className="row" style={{ justifyContent: 'flex-end' }}>
          <button className="btn" onClick={onClose}>取消</button>
          <button className="btn primary" disabled={!canRun || busy || !ver || !sel.size} onClick={push}>
            {busy ? '推送中…' : `推送到 ${sel.size} 台`}
          </button>
        </div>
      </div>
    </div>
  )
}

type UpgradeRecord = { runId: string; deviceId: string; version: string; state: string; updatedAt: number }

// KernelAutoPolicy 全局目标版本 + 自动升级看板。
//
// 设计口径(和运维需求对齐):
//   - 目标版本是【全局】的,不分租户;设了之后旧内核设备会被自动升级
//   - 设备在跑任务时【不升级】,任务结束后的下一次比对才升
//   - 连续失败 3 次转 blocked,停止自动升级,等人工介入
const KERNEL_STATE: Record<string, string> = {
  up_to_date: '已是最新',
  outdated: '待升级',
  blocked: '自动升级已停止',
  unknown: '未比对',
}
function KernelAutoPolicy({ enabled, kernels, cur }: { enabled: boolean; kernels: Kernel[]; cur?: Kernel }) {
  const [policy, setPolicy] = useState<Record<string, string>>({})
  const [states, setStates] = useState<{ deviceId: string; version: string; arch: string; state: string; failCount: number }[]>([])
  const [counts, setCounts] = useState<Record<string, number>>({})
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState('')
  const [error, setError] = useState('')

  const refresh = async () => {
    try {
      const r = await fetch('/api/kernels/devices')
      if (!r.ok) throw new Error(await r.text())
      const d = await r.json() as { policy?: Record<string, string>; devices?: any[]; counts?: Record<string, number> }
      setPolicy(d.policy || {})
      setStates((d.devices || []) as any)
      setCounts(d.counts || {})
      setError('')
    } catch (e: any) { setError(String(e.message || e)) }
  }
  useEffect(() => { if (enabled) void refresh() }, [enabled])

  const save = async (version: string) => {
    if (!cur) return
    setBusy(true); setMsg(''); setError('')
    try {
      const r = await fetch('/api/kernels/policy', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({ arch: cur.arch, version }),
      })
      if (!r.ok) throw new Error((await r.text()).trim() || 'HTTP ' + r.status)
      setMsg(version
        ? `${cur.arch} 目标版本已设为 ${version}：在线且空闲的旧内核设备会自动升级，运行中的设备等任务结束后再升。`
        : `${cur.arch} 的自动升级已取消(不会再有设备自动升级)。`)
      await refresh()
    } catch (e: any) { setError(String(e.message || e)) } finally { setBusy(false) }
  }

  if (!enabled) return null
  const arch = cur?.arch || ''
  const desired = arch ? policy[arch] || '' : ''
  const outdated = states.filter((s) => s.state === 'outdated')
  const blocked = states.filter((s) => s.state === 'blocked')

  return (
    <div className="setgroup">
      <label>自动升级(全局)
        <button className="btn" style={{ marginLeft: 8 }} disabled={busy} onClick={() => void refresh()}>刷新</button>
      </label>
      <p className="hint">
        全局目标版本：{Object.keys(policy).length
          ? Object.entries(policy).map(([a, v]) => `${a} → ${v}`).join(' · ')
          : '未设置(不会有设备自动升级)'}
      </p>
      <div className="row" style={{ gap: 8 }}>
        <button className="btn primary" disabled={busy || !cur || !arch || desired === cur.version}
          onClick={() => void save(cur!.version)}>
          设为 {arch || '—'} 目标版本
        </button>
        <button className="btn" disabled={busy || !arch || !desired} onClick={() => void save('')}>
          取消自动升级
        </button>
      </div>
      <p className="hint">
        已是最新 {counts.up_to_date || 0} 台 · 待升级 {counts.outdated || 0} 台 · 已停止 {counts.blocked || 0} 台
        {outdated.length > 0 && ' —— 在线且空闲的会在一轮扫描内自动排队'}
      </p>
      {outdated.length > 0 && (
        <p className="hint">
          待升级：{outdated.slice(0, 12).map((s) => `${s.deviceId}(${s.version}→${desired || '?'})`).join('、')}
          {outdated.length > 12 ? ` 等 ${outdated.length} 台` : ''}
        </p>
      )}
      {blocked.length > 0 && (
        <p className="hint" style={{ color: 'var(--warn)' }}>
          自动升级已停止：{blocked.map((s) => s.deviceId).join('、')}（连续失败 {blocked[0]?.failCount || 3} 次，需人工处理后手动推送）
        </p>
      )}
      {msg && <p className="hint" style={{ color: 'var(--ok, #4caf50)' }}>{msg}</p>}
      {error && <p role="alert" className="mat-err">{error}</p>}
    </div>
  )
}

const UPGRADE_STATE: Record<string, string> = { starting: '正在下发', acknowledged: '等待新版重连', verified: '运行版本和摘要已核对', unknown: '结果待核对' }
function KernelUpgradeHistory({ enabled }: { enabled: boolean }) {
  const [records, setRecords] = useState<UpgradeRecord[]>([])
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const refresh = async (signal?: AbortSignal) => {
    try {
      const response = await fetch('/api/kernels/updates', { signal })
      if (!response.ok) throw new Error(await response.text())
      const result = await response.json() as UpgradeRecord[]
      if (!signal?.aborted) { setRecords(result); setError('') }
    } catch (reason) { if (!signal?.aborted) setError(String(reason)) }
  }
  useEffect(() => {
    if (!enabled) return
    const controller = new AbortController()
    void refresh(controller.signal)
    return () => controller.abort()
  }, [enabled])
  const reconcile = async (runId: string) => {
    setBusy(true)
    try {
      const response = await fetch('/api/kernels/updates?runId=' + encodeURIComponent(runId), { method: 'POST' })
      if (!response.ok) throw new Error(await response.text())
      await refresh()
    } catch (reason) { setError(String(reason)) } finally { setBusy(false) }
  }
  if (!enabled) return null
  return <div className="setgroup">
    <label>最近升级记录 <button className="btn" disabled={busy} onClick={() => void refresh()}>刷新</button></label>
    {error && <p role="alert" className="mat-err">{error}</p>}
    <div style={{ maxHeight: 240, overflow: 'auto' }}>
      {records.map(record => <div key={record.runId} style={{ marginBottom: 8 }}>
        <b>{record.deviceId}</b> · {record.version} · {UPGRADE_STATE[record.state] || record.state}
        {record.state !== 'verified' && <button className="btn" disabled={busy} onClick={() => void reconcile(record.runId)}>只读核对</button>}
      </div>)}
      {!records.length && <p className="hint">暂无升级核对记录</p>}
    </div>
  </div>
}
