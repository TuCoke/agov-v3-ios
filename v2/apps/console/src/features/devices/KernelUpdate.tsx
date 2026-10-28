import { useEffect, useState } from 'react'
import { useStore, usePerm } from '../../app/store'

// 内核更新面板:看哪台在什么版本、把新内核推给选中的设备。
//
// 内核 = agent.bin + so + 模型,设备侧按 A/B 双槽装:整包下到备槽、校验、切指针,
// 新内核连不上服务端会自动退回旧槽。所以这里点下去是【不可逆但可自愈】的操作 ——
// 界面上不做二次确认弹窗,但默认只勾一台(见下面"先更一台"的提示)。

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
        setVer((v) => v || list[0]?.version || '')
      })
      .catch((e) => setErr('读取内核包失败: ' + (e.message || e)))
  }, [])

  const toggle = (id: string) =>
    setSel((p) => { const n = new Set(p); n.has(id) ? n.delete(id) : n.add(id); return n })

  const push = async () => {
    if (!canRun || !ver || !sel.size) return
    setBusy(true); setErr(''); setMsg('')
    try {
      const r = await fetch('/api/kernels/push', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({ deviceIds: [...sel], version: ver, arch: 'arm64' }),
      })
      if (!r.ok) throw new Error((await r.text()).trim() || 'HTTP ' + r.status)
      const d = await r.json()
      // 设备要下载十几 MB 再切槽重启,不是点完就好了 —— 说清楚接下来会发生什么,
      // 免得看到设备短暂离线以为出了问题
      setMsg(`版本 ${d.version}：已预约 ${d.count} 台，批次 ${d.batchId}。请在任务页查看逐台结果；更新完成仍需检查设备重连及实际版本。`)
      setSel(new Set())
    } catch (e: any) {
      setErr(String(e.message || e))
    } finally {
      setBusy(false)
    }
  }

  const online = devices.filter((d) => d.online)
  const cur = kernels.find((k) => k.version === ver)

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
            还没有内核包。把 <b>kernel-&lt;版本&gt;-arm64.tar.gz</b> 放进服务端的
            <b> data/kernels/ </b>目录即可(包里平铺 agent.bin + so + 模型)。
          </p>
        )}

        {!!kernels.length && (
          <div className="setgroup">
            <label>目标版本</label>
            <select className="search" style={{ width: '100%' }} value={ver} onChange={(e) => setVer(e.target.value)}>
              {kernels.map((k) => (
                <option key={k.version + k.arch} value={k.version}>
                  {k.version} · {k.arch} · {(k.size / 1048576).toFixed(1)} MB
                </option>
              ))}
            </select>
            {cur && <p className="hint">sha256 {cur.sha256.slice(0, 16)}… · 设备下载后会逐字节校验,对不上直接丢弃、不切槽</p>}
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
            // 有 A/B 回滚兜底,但回滚要靠设备自己起得来才行。
            // 万一是"能启动却连不上服务端",连推回滚的通道都没有 —— 所以先更一台。
            <p className="hint" style={{ color: 'var(--warn)' }}>
              建议先更 1 台、确认正常后再推其余。新内核万一起不来会自动回滚,但"能起来却连不上"的情况只能靠设备自己退回去。
            </p>
          )}
        </div>

        {msg && <p className="hint" style={{ color: 'var(--ok, #4caf50)' }}>{msg}</p>}
        {err && <div className="mat-err">{err}</div>}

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
