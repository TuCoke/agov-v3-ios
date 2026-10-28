import { useEffect, useState } from 'react'
import { usePerm, useStore } from '../../app/store'

type Hold = { deviceId: string; state: string; version: number; memoryVersion: number; memoryOnly: boolean; command: string; runId?: string; operationId?: string; updatedAt: number }
type Operation = { id: string; state: string; version: number }

// 解除必须对应当前读取的版本；切换设备、刷新或失败后都重新确认。
export function DeviceSafety() {
  const allowed = usePerm('device:admin')
  const canReconcile = usePerm('tool:reconcile')
  const devices = useStore((s) => s.devices)
  const [device, setDevice] = useState('')
  const [hold, setHold] = useState<Hold | null>(null)
  const [confirmed, setConfirmed] = useState(false)
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)
  const [refresh, setRefresh] = useState(0)
  const [operation, setOperation] = useState<Operation | null>(null)
  const [outcome, setOutcome] = useState('')
  const [note, setNote] = useState('')

  useEffect(() => {
    setOperation(null); setOutcome(''); setNote('')
    if (!hold?.operationId || hold.state !== 'unknown') return
    const controller = new AbortController()
    fetch('/api/operations?id=' + encodeURIComponent(hold.operationId), { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(await response.text())
        return response.json() as Promise<Operation>
      })
      .then((value) => { if (!controller.signal.aborted) setOperation(value) })
      .catch((error) => { if (!controller.signal.aborted) setMessage(String(error)) })
    return () => controller.abort()
  }, [hold?.operationId, hold?.state, refresh])

  useEffect(() => {
    setHold(null); setConfirmed(false); setMessage(''); setBusy(false)
    if (!allowed || !device) return
    const controller = new AbortController()
    setBusy(true)
    fetch('/api/devices/hold?deviceId=' + encodeURIComponent(device), { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(await response.text())
        return response.json() as Promise<Hold>
      })
      .then((value) => { if (!controller.signal.aborted) setHold(value) })
      .catch((error) => { if (!controller.signal.aborted) setMessage(String(error)) })
      .finally(() => { if (!controller.signal.aborted) setBusy(false) })
    return () => controller.abort()
  }, [device, allowed, refresh])

  const resolve = async () => {
    if (!allowed || !hold || hold.deviceId !== device || hold.state !== 'unknown' || !confirmed || busy) return
    if (hold.operationId && (!operation || (operation.state === 'unknown' && (!canReconcile || !outcome || !note.trim())))) return
    setBusy(true)
    try {
      if (operation?.state === 'unknown') {
        const reconcile = await fetch('/api/operations/reconcile', {
          method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ id: operation.id, version: operation.version, state: outcome, note }),
        })
        if (!reconcile.ok) throw new Error(await reconcile.text())
        setOperation(await reconcile.json() as Operation)
      }
      const response = await fetch('/api/devices/hold', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ deviceId: device, version: hold.version, memoryVersion: hold.memoryVersion, confirmed: true }),
      })
      if (!response.ok) throw new Error(await response.text())
      setHold(null); setMessage('已解除隔离。旧任务不会自动重跑，请按实际情况重新安排。')
    } catch (error) { setHold(null); setMessage(String(error) + ' 请刷新后重新核对。') }
    finally { setBusy(false); setConfirmed(false) }
  }

  if (!allowed) return null
  return <section className="tk-batch">
    <h4>设备执行隔离</h4>
    {device && !devices.find((item) => item.id === device)?.features?.includes('action_ack_v1') && <p className="hint">该设备未声明基础动作回执能力，自动点击和滑动需要升级 Agent。</p>}
    <p className="hint">动作结果未知会阻止后续自动执行；可通过人工控制检查手机。解除前请确认原命令已经结束。</p>
    <select value={device} disabled={busy} onChange={(event) => setDevice(event.target.value)}>
      <option value="">选择设备</option>
      {devices.map((item) => <option key={item.id} value={item.id}>{item.name || item.id}</option>)}
    </select>
    <button className="btn" disabled={busy || !device} onClick={() => setRefresh((value) => value + 1)}>刷新隔离状态</button>
    {busy && <p>处理中…</p>}
    {message && <p role="status">{message}</p>}
    {hold && <div>
      <p>{hold.state === 'released' ? '已解除' : hold.state === 'pending' ? '命令等待确认' : '结果未知，已隔离'} · {hold.command} · 版本 {hold.version}</p>
      {hold.memoryOnly && <p className="hint">存储故障留下了额外的内存隔离。请核对手机现场，当前数据库记录可能不是本次异常的完整说明。</p>}
      {hold.state === 'pending' && <p className="hint">执行中不能解除。服务崩溃遗留的记录需要管理员在独占恢复后核对。</p>}
      {hold.state === 'unknown' && <>
        {hold.operationId && <p>关联操作：{hold.operationId} · {operation?.state || '尚未读取'}</p>}
        {operation?.state === 'unknown' && canReconcile && <div>
          <select value={outcome} disabled={busy} onChange={(event) => setOutcome(event.target.value)}>
            <option value="">选择已核对的命令结果</option>
            <option value="succeeded">确认命令已执行</option>
            <option value="failed">确认命令已结束且失败</option>
          </select>
          <input aria-label="核对依据" value={note} maxLength={300} disabled={busy} placeholder="填写核对依据，不要填写凭据" onChange={(event) => setNote(event.target.value)} />
        </div>}
        {operation?.state === 'unknown' && !canReconcile && <p>需要具备工具结果核对权限的管理员先核对关联操作。</p>}
        <label><input type="checkbox" checked={confirmed} disabled={busy} onChange={(event) => setConfirmed(event.target.checked)} />已核对手机现场，确认原命令不再执行</label>
        <button className="btn" disabled={!confirmed || busy || (!!hold.operationId && (!operation || !['succeeded', 'failed'].includes(operation.state) && (!canReconcile || !outcome || !note.trim())))} onClick={resolve}>确认核对并解除</button>
      </>}
    </div>}
  </section>
}
