import { useEffect, useState } from 'react'
import { usePerm } from '../../app/store'
import { jsonRequest } from '../../services/http'
import { RunVerification } from './RunVerification'

type Evidence = { id: string; mediaType: string; size: number; sha256: string; createdAt: number; expiresAt: number }
type WaitNode = { id: string; version: number; kind: string; state: string; step: number; expiresAt: number }

export function RunEvidence({ runId, runState }: { runId: string; runState: string }) {
  const canAudit = usePerm('audit:view')
  const canControl = usePerm('device:control')
  const canRun = usePerm('flow:run')
  const [evidence, setEvidence] = useState<Evidence[]>([])
  const [nodes, setNodes] = useState<WaitNode[]>([])
  const [note, setNote] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [refresh, setRefresh] = useState(0)
  useEffect(() => {
    const controller = new AbortController()
    setError('')
    const query = '?runId=' + encodeURIComponent(runId)
    const load = async () => {
      const waits = await jsonRequest<WaitNode[]>('/api/workflow/waits' + query, { signal: controller.signal })
      const files = canAudit ? await jsonRequest<Evidence[]>('/api/artifacts' + query, { signal: controller.signal }) : []
      if (!controller.signal.aborted) { setNodes(waits); setEvidence(files) }
    }
    load().catch((err) => { if (!controller.signal.aborted) setError(String(err)) })
	let polling = false
	const timer = ['working', 'suspended'].includes(runState) ? setInterval(() => {
		if (polling) return
		polling = true
		load().catch((err) => { if (!controller.signal.aborted) setError(String(err)) }).finally(() => { polling = false })
	}, 3000) : undefined
    return () => { if (timer !== undefined) clearInterval(timer); controller.abort() }
  }, [runId, runState, canAudit, refresh])
  const confirm = async (node: WaitNode) => {
    setBusy(true); setError('')
    try {
      await jsonRequest('/api/workflow/waits?runId=' + encodeURIComponent(runId), {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: node.id, version: node.version, output: { approved: true, note } }),
      })
      setNote(''); setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) } finally { setBusy(false) }
  }
  const download = async (item: Evidence) => {
    setError('')
    try {
      const response = await fetch('/api/artifacts?id=' + encodeURIComponent(item.id))
      if (!response.ok) throw new Error(await response.text())
      const url = URL.createObjectURL(await response.blob())
      const anchor = document.createElement('a'); anchor.href = url; anchor.download = item.id; anchor.click()
      setTimeout(() => URL.revokeObjectURL(url), 1000)
    } catch (err) { setError(String(err)) }
  }
  const upload = async (file?: File) => {
    if (!file) return
    if (file.size > 16 * 1024 * 1024) { setError('证据文件最多 16 MB'); return }
    setBusy(true); setError('')
    try {
      await jsonRequest('/api/artifacts?runId=' + encodeURIComponent(runId), {
        method: 'POST', headers: { 'Content-Type': file.type || 'text/plain' }, body: file,
      })
      setRefresh((value) => value + 1)
    } catch (err) { setError(String(err)) } finally { setBusy(false) }
  }
  return <section>
    <h5>等待节点与执行证据</h5>
    <button className="btn" disabled={busy} onClick={() => setRefresh((value) => value + 1)}>刷新</button>
    {error && <p role="alert">{error}</p>}
    {nodes.map((node) => <p key={node.id}>第 {node.step + 1} 步 · {node.kind === 'human' ? '人工确认' : '外部回调'} · {node.state} · 到期 {new Date(node.expiresAt).toLocaleString('zh-CN')}
      {node.kind === 'human' && node.state === 'pending' && canControl && canRun && <>
        <input placeholder="确认说明" value={note} onChange={(event) => setNote(event.target.value)} />
        <button className="btn" disabled={busy || !note.trim()} onClick={() => confirm(node)}>确认并继续</button>
      </>}
    </p>)}
    {canAudit && <>
      <p className="hint">证据默认保留 7 天。上传内容用于核对，不会自动将任务标记为业务成功。</p>
      {canControl && <label>上传截图或核对记录 <input type="file" disabled={busy} accept="image/png,image/jpeg,application/json,text/plain" onChange={(event) => { void upload(event.target.files?.[0]); event.target.value = '' }} /></label>}
      {evidence.map((item) => <p key={item.id}>{item.mediaType} · {item.size} 字节 · SHA256 {item.sha256}
        <button className="btn" onClick={() => download(item)}>下载核对</button>
      </p>)}
      <RunVerification runId={runId} runState={runState} evidence={evidence} />
    </>}
  </section>
}
