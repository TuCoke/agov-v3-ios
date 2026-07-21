import { useEffect, useRef, useState } from 'react'
import { useStore } from '../store'
import { LogLine } from './LogLine'

export function LogPanel() {
  const { logs, clearLogs } = useStore()
  const [collapsed, setCollapsed] = useState(false)
  const listRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const el = listRef.current
    if (!el) return
    const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 40
    if (atBottom) el.scrollTop = el.scrollHeight
  }, [logs])

  return (
    <section className={'logpanel' + (collapsed ? ' collapsed' : '')}>
      <div className="logbar" onClick={() => setCollapsed((c) => !c)}>
        <span className="t">📋 后台日志</span>
        <span className="badge">{logs.length}</span>
        <span className="spacer" />
        <button className="btn" style={{ padding: '2px 8px' }} onClick={(e) => { e.stopPropagation(); clearLogs() }}>
          清空
        </button>
        <span style={{ color: 'var(--dim)', width: 14, textAlign: 'center' }}>{collapsed ? '▸' : '▾'}</span>
      </div>
      <div className="loglist" ref={listRef}>
        {logs.map((e, i) => (
          <LogLine key={i} e={e} showDev />
        ))}
      </div>
    </section>
  )
}
