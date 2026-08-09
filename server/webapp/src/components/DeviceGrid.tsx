import { connMeta, TASK_META, taskOf, useStore, visibleOf } from '../store'

// 设备网格。任务状态直接长在卡片上 —— 没有单独的任务页,
// 免得为了看"这台在跑什么"还要来回切页面。
export function DeviceGrid() {
  const { devices, filter, selected, thumbs, jobs, toggleSel, openDetail } = useStore()
  const vis = visibleOf(devices, filter)

  return (
    <main>
      <div className="grid">
        {!vis.length && <div className="empty">等待设备上线…(手机接上 adb 后自动出现)</div>}
        {vis.map((d) => {
          const hit = taskOf(jobs, d.id)
          const meta = hit ? TASK_META[hit.task.state] : null
          return (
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
              {/* 任务角标:跑到第几步、成没成,一眼看到,不用点进去 */}
              {hit && meta && (
                <span
                  className={'tflag ' + meta.cls}
                  title={`${hit.job.flow}${hit.task.content ? ' · ' + hit.task.content : ''}${hit.task.err ? '\n' + hit.task.err : ''}`}
                >
                  {meta.label}
                  {hit.task.state === 'running' && hit.task.steps ? ` ${hit.task.step || 0}/${hit.task.steps}` : ''}
                </span>
              )}
              <div className="shot" style={thumbs[d.id] ? { backgroundImage: `url(${thumbs[d.id]})` } : undefined} />
              <div className="cap">
                <span className="nm" title={`${d.name || d.id} · ${d.w}×${d.h}`}>{d.name || d.id}</span>
                <span className="meta">
                  <span className={'cbadge ' + connMeta(d.conn).cls} title={connMeta(d.conn).title}>{connMeta(d.conn).label}</span>
                  <span className={'bat' + (d.battery > 0 && d.battery <= 20 ? ' low' : '')}>{d.battery ? d.battery + '%' : '--'}</span>
                </span>
              </div>
            </div>
          )
        })}
      </div>
    </main>
  )
}
