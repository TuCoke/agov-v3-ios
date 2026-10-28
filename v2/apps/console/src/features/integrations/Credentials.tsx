import { useEffect, useState } from 'react'
import { usePerm } from '../../app/store'
import { jsonRequest } from '../../services/http'

type Credential = { ref: string; version: number; enabled: boolean; updatedAt: number }

export function Credentials() {
  const allowed = usePerm('settings:edit')
  const [items, setItems] = useState<Credential[]>([])
  const [reference, setReference] = useState('')
  const [secret, setSecret] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [refresh, setRefresh] = useState(0)
  useEffect(() => {
    if (!allowed) return
    const controller = new AbortController()
    jsonRequest<Credential[]>('/api/credentials', { signal: controller.signal }).then((value) => {
      if (!controller.signal.aborted) setItems(value)
    }).catch((err) => { if (!controller.signal.aborted) setError(String(err)) })
    return () => controller.abort()
  }, [allowed, refresh])
  const update = async (enabled: boolean, item?: Credential) => {
    const ref = item?.ref || reference
    const existing = item || items.find((value) => value.ref === ref)
    setBusy(true); setError('')
    try {
      await jsonRequest('/api/credentials', { method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ref, version: existing?.version || 0, enabled, secret: enabled ? secret : '' }),
      })
      setSecret(''); setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) } finally { setBusy(false) }
  }
  if (!allowed) return null
  return <section className="setgroup">
    <h4>第三方工具凭据</h4>
    <p className="hint">工具通过引用名称使用凭据；更新后，后续调用读取新版本。凭据不会回显。</p>
    {error && <p role="alert">{error}</p>}
    <label>引用名称 <input value={reference} maxLength={96} onChange={(event) => setReference(event.target.value)} /></label>
    <label>新凭据 <input type="password" autoComplete="new-password" value={secret} onChange={(event) => setSecret(event.target.value)} /></label>
    <button className="btn" disabled={busy || !reference || !secret} onClick={() => update(true)}>保存新版本</button>
    {items.map((item) => <p key={item.ref}>{item.ref} · 版本 {item.version} · {item.enabled ? '有效' : '已撤销'}
      <button className="btn" disabled={busy} onClick={() => { setReference(item.ref); setSecret('') }}>更新</button>
      {item.enabled && <button className="btn" disabled={busy} onClick={() => update(false, item)}>撤销</button>}
    </p>)}
  </section>
}
