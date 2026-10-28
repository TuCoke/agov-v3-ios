import { useState } from 'react'
import { Menu } from '@mantine/core'
import { connMeta, inTauri, TASK_META, taskOf, usePerm, useStore, visibleOf } from '../../app/store'
import { DeviceEdit } from './DeviceEdit'
import { DeviceRemove } from './DeviceRemove'
import type { DeviceInfo } from '../../shared/types'

// AI员工 网格。任务状态直接长在卡片上 —— 没有单独的任务页,
// 免得为了看"这台在跑什么"还要来回切页面。
export function DeviceGrid() {
  const { devices, filter, status, onlineFirst, selected, thumbs, jobs, toggleSel, openDetail, setView, setFilter, setStatus } = useStore()
  const vis = visibleOf(devices, filter, status, onlineFirst)
  const canEdit = usePerm('device:edit')
  const canRemove = usePerm('device:remove')
  // 卡片上的 ⋯ 菜单弹出的两个弹窗。放在网格这一层而不是每张卡片里:
  // 一次只可能开一个,状态提到上面来,卡片就还是纯展示。
  const [edit, setEdit] = useState<DeviceInfo | null>(null)
  const [remove, setRemove] = useState<DeviceInfo | null>(null)
  // 【空了要分清是"一台都没有"还是"筛掉了"】。同一句"暂无"糊过去的话,
  // 筛选条件挂着的人会以为员工丢了,然后去查连接 —— 而其实只要点一下「全部」。
  const filtered = devices.length > 0

  return (
    <main>
      <div className="grid">
        {!vis.length && (
          <div className="empty-card">
            <div className="empty-ic">🤖</div>
            {filtered ? (
              <>
                <h3>没有符合条件的AI员工</h3>
                <p>当前筛选:{status === 'online' ? '仅在线' : status === 'offline' ? '仅离线' : '全部'}
                  {filter ? ` · 关键词「${filter}」` : ''}</p>
                <button className="btn" onClick={() => { setFilter(''); setStatus('all') }}>清除筛选</button>
              </>
            ) : (
              <>
                <h3>暂无AI员工</h3>
                <p>您还没有接入任何AI员工。</p>
                {inTauri()
                  ? <button className="btn primary" onClick={() => setView('flash')}>＋ 接入新AI员工</button>
                  : <p className="dim">接入要用 adb,请在桌面客户端里操作。</p>}
              </>
            )}
          </div>
        )}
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
                  {/* ⋯ 菜单:重命名 / 移除。
                      【为什么加在这里】这两件事原来只能从侧栏 hover 出来的那个 ✏ 进去 ——
                      一个藏在悬停态里的小图标,新用户根本发现不了,于是"这台不用了"
                      在界面上几乎等于做不到。卡片是人真正在看的地方,入口就该在这儿。
                      【放在标题栏而不是叠在画面上】:画面右上角已经被任务角标占了,
                      再叠一个按钮,跑任务的时候两者会打架。
                      stopPropagation 不能省:卡片本身点一下是打开投屏详情。 */}
                  {(canEdit || canRemove) && (
                    <span onClick={(e) => e.stopPropagation()}>
                      <Menu shadow="md" width={170} position="bottom-end" withinPortal>
                        <Menu.Target>
                          <button className="moreb" title="更多操作" aria-label="更多操作">⋯</button>
                        </Menu.Target>
                        <Menu.Dropdown>
                          {canEdit && (
                            <Menu.Item leftSection={<span>✏</span>} onClick={() => setEdit(d)}>
                              重命名 / 分组
                            </Menu.Item>
                          )}
                          {canRemove && (
                            <Menu.Item color="red" leftSection={<span>🗑</span>} onClick={() => setRemove(d)}>
                              移除AI员工
                            </Menu.Item>
                          )}
                        </Menu.Dropdown>
                      </Menu>
                    </span>
                  )}
                </span>
              </div>
            </div>
          )
        })}
      </div>
      {edit && <DeviceEdit dev={edit} onClose={() => setEdit(null)} />}
      {remove && <DeviceRemove devs={[remove]} onClose={() => setRemove(null)} />}
    </main>
  )
}
