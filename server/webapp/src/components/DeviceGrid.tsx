import { connMeta, useStore, visibleOf } from '../store'

export function DeviceGrid() {
  const { devices, filter, selected, thumbs, toggleSel, openDetail } = useStore()
  const vis = visibleOf(devices, filter)

  return (
    <main>
      <div className="grid">
        {!vis.length && <div className="empty">等待设备上线…(手机接上 adb 后自动出现)</div>}
        {vis.map((d) => (
          <div
            key={d.id}
            className={'cell' + (selected.has(d.id) ? ' sel' : '')}
            onClick={() => openDetail(d.id)}
          >
            <input
              type="checkbox"
              className="pick"
              checked={selected.has(d.id)}
              onClick={(e) => e.stopPropagation()}
              onChange={(e) => toggleSel(d.id, e.target.checked)}
            />
            <div className="shot" style={thumbs[d.id] ? { backgroundImage: `url(${thumbs[d.id]})` } : undefined} />
            <div className="cap">
              <span className="nm" title={`${d.name || d.id} · ${d.w}×${d.h}`}>{d.name || d.id}</span>
              <span className="meta">
                <span className={'cbadge ' + connMeta(d.conn).cls} title={connMeta(d.conn).title}>{connMeta(d.conn).label}</span>
                <span className={'bat' + (d.battery > 0 && d.battery <= 20 ? ' low' : '')}>{d.battery ? d.battery + '%' : '--'}</span>
              </span>
            </div>
          </div>
        ))}
      </div>
    </main>
  )
}
