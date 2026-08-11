import { useState } from 'react'
import { useStore, type View } from '../store'
import { DeviceEdit } from './DeviceEdit'
import { PLATFORMS } from '../platforms'
import type { DeviceInfo } from '../types'

const TABS: { k: View; label: string; icon: string }[] = [
  { k: 'devices', label: '设备', icon: '📱' },
  { k: 'scripts', label: '自动化', icon: '🤖' },
  { k: 'content', label: '素材库', icon: '🗂' },
  { k: 'tasks', label: '任务', icon: '📋' },
]

// 左侧边栏:导航 + 按分组归类的设备列表(点开投屏详情;✏ 改备注名/分组)。
// 没有「任务」这一项 —— 任务在设备页里做(勾选设备 → 跑脚本,进度显示在卡片角标)。
export function Sidebar() {
  const view = useStore((s) => s.view)
  const setView = useStore((s) => s.setView)
  const matPlatform = useStore((s) => s.matPlatform)
  const setMatPlatform = useStore((s) => s.setMatPlatform)
  const devices = useStore((s) => s.devices)
  const openId = useStore((s) => s.openId)
  const openDetail = useStore((s) => s.openDetail)
  const [edit, setEdit] = useState<DeviceInfo | null>(null)

  // 按分组归类
  const groups: Record<string, DeviceInfo[]> = {}
  for (const d of devices) {
    const g = d.group?.trim() || '未分组'
    ;(groups[g] ||= []).push(d)
  }
  const groupNames = Object.keys(groups).sort((a, b) => (a === '未分组' ? 1 : b === '未分组' ? -1 : a.localeCompare(b)))

  return (
    <aside className="sidebar">
      <div className="brand">🎛 云控台</div>
      <nav className="side-nav">
        {TABS.map((t) => (
          <div key={t.k}>
            <button className={'side-item' + (view === t.k ? ' on' : '')} onClick={() => setView(t.k)}>
              <span className="ic">{t.icon}</span>
              {t.label}
            </button>
            {/* 素材库展开平台子项。素材本身平台无关,这里只是筛选入口;加平台改 platforms.ts */}
            {t.k === 'content' && view === 'content' && (
              <div className="side-sub">
                <button
                  className={'side-subitem' + (matPlatform === null ? ' on' : '')}
                  onClick={() => setMatPlatform(null)}
                >
                  全部
                </button>
                {PLATFORMS.map((p) => (
                  <button
                    key={p.key}
                    className={'side-subitem' + (matPlatform === p.key ? ' on' : '')}
                    onClick={() => setMatPlatform(p.key)}
                  >
                    <span className="ic">{p.icon}</span>
                    {p.label}
                  </button>
                ))}
              </div>
            )}
          </div>
        ))}
      </nav>
      <div className="side-sep">设备({devices.length})</div>
      <div className="dev-tree">
        {!devices.length && <div className="hint" style={{ padding: '4px 12px' }}>等待设备上线…</div>}
        {groupNames.map((g) => (
          <div key={g} className="dev-group">
            <div className="dg-name">{g} · {groups[g].length}</div>
            {groups[g].map((d) => (
              <div
                key={d.id}
                className={'dev-row' + (openId === d.id ? ' on' : '')}
                onClick={() => {
                  setView('devices')
                  openDetail(d.id)
                }}
              >
                <span className={'dot' + (d.online ? ' on' : '')} />
                <span className="dnm" title={(d.model || '') + ' · ' + d.id}>{d.name || d.id}</span>
                <span className="dbat">{d.battery ? d.battery + '%' : ''}</span>
                <button className="dedit" title="重命名/分组" onClick={(e) => { e.stopPropagation(); setEdit(d) }}>✏</button>
              </div>
            ))}
          </div>
        ))}
      </div>
      {edit && <DeviceEdit dev={edit} onClose={() => setEdit(null)} />}
    </aside>
  )
}
