import type { LogEntry } from '../types'

const shortDev = (id?: string) => (id && id.length > 8 ? id.slice(0, 8) : id || '')

export function LogLine({ e, showDev }: { e: LogEntry; showDev?: boolean }) {
  return (
    <div className={'logline ' + (e.level || 'info')}>
      <span className="lt">{e.time || ''}</span>
      {showDev && (
        <span className="ld" title={e.deviceId || ''}>
          {shortDev(e.deviceId)}
        </span>
      )}
      <span className="lx">{e.text || ''}</span>
    </div>
  )
}
