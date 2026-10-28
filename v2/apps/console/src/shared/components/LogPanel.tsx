import { useEffect, useRef, useState } from 'react'
import { useStore } from '../../app/store'
import { LogLine } from './LogLine'

const KEY = 'autogov.showlog'

// 后台日志:默认不显示;勾选"显示日志"才展开,且只显示最近 15 条(免刷屏)。
export function LogPanel() {
  const { logs, clearLogs } = useStore()
  const [show, setShow] = useState<boolean>(() => localStorage.getItem(KEY) === '1')
  const listRef = useRef<HTMLDivElement>(null)

  const toggle = (v: boolean) => {
    setShow(v)
    try {
      localStorage.setItem(KEY, v ? '1' : '0')
    } catch {
      /* ignore */
    }
  }

  const recent = logs.slice(-15) // 只保留最近 15 条

  useEffect(() => {
    if (!show) return
    const el = listRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [logs, show])

  return (
    <section className={'logpanel' + (show ? '' : ' collapsed')}>
      <div className="logbar" style={{ cursor: 'default' }}>
        <span className="t">📋 后台日志</span>
        <span className="badge">{logs.length}</span>
        <label className="chk" style={{ marginLeft: 8 }}>
          <input type="checkbox" checked={show} onChange={(e) => toggle(e.target.checked)} />
          显示日志
        </label>
        <span className="spacer" />
        {show && (
          <button className="btn" style={{ padding: '2px 8px' }} onClick={() => clearLogs()}>
            清空
          </button>
        )}
      </div>
      <div className="loglist" ref={listRef}>
        {recent.map((e, i) => (
          <LogLine key={i} e={e} showDev />
        ))}
      </div>
    </section>
  )
}
