import { useState } from 'react'
import { useStore, inTauri, type View } from '../../app/store'
import { DeviceEdit } from '../../features/devices/DeviceEdit'
import { PLATFORMS } from '../platforms'
import type { DeviceInfo } from '../types'

// 左侧边栏:导航 + 按分组归类的设备列表(点开投屏详情;✏ 改备注名/分组)。
//
// 【菜单来自服务端】(store.menus,由 /api/menus 按角色算出)。
// 前端不再自己写死一份 —— 写死的话"该显示什么"就有了前后端两个来源,
// 迟早不一致,而不一致的表现是"菜单点得进去、里面全是 403"。
export function Sidebar() {
  const view = useStore((s) => s.view)
  const setView = useStore((s) => s.setView)
  const menus = useStore((s) => s.menus)
  const flashing = useStore((s) => s.flashing)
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
      {/* 手机上只留图标(.btxt 被隐藏):导航条和它挤在同一行,每个字都在跟按钮抢位置 */}
      <div className="brand">🎛<span className="btxt"> 云控台</span></div>
      <nav className="side-nav">
        {/* 装机只在客户端壳里有 —— 浏览器里没有 adb,做不了这件事。
            它不走服务端菜单表:那张表是按【角色】算的,而这一项取决于
            【你在哪运行】,两回事混进一处会让两边都变得难解释。 */}
        {inTauri() && (
          <button className={'side-item' + (view === 'flash' ? ' on' : '')} onClick={() => setView('flash')}>
            <span className="ic">🔌</span>
            接入AI员工
            {/* 【装机时切走了也得看得见还在跑】。之前切页面会把装机页整个卸载,
                回来是第一屏,人以为停了又点一次装同一台。现在页面不卸载了,
                这个数字是给"人在别的页面"时看的。 */}
            {flashing > 0 && <span className="side-badge">{flashing}</span>}
          </button>
        )}
        {menus.map((t) => (
          <div key={t.key}>
            <button className={'side-item' + (view === t.key ? ' on' : '')} onClick={() => setView(t.key)}>
              <span className="ic">{t.icon}</span>
              {t.label}
            </button>
            {/* 素材库展开平台子项。素材本身平台无关,这里只是筛选入口;加平台改 platforms.ts */}
            {t.key === 'content' && view === 'content' && (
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
      <div className="side-sep">AI员工({devices.length})</div>
      <div className="dev-tree">
        {!devices.length && <div className="hint" style={{ padding: '4px 12px' }}>等待AI员工上线…</div>}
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
