import React, { useEffect } from 'react'
import { CloudConfig, Device, DeviceGroup, GlobalSettings } from '../api'

export interface DeviceContextMenuProps {
  x: number
  y: number
  device: Device
  selectedCount: number
  groups: DeviceGroup[]
  showAddress: boolean
  onClose: () => void
  onOpenControl: () => void
  onBatchOpen: () => void
  onRefresh: () => void
  onBulkNo: () => void
  onBulkRemark: () => void
  onMoveGroup: (groupId: string) => void
  onBootScript: () => void
  onFileManager: () => void
  onTextDistribute: () => void
  onToggleAddress: () => void
  onProvision: () => void
  onDelete: () => void
}

export function DeviceContextMenu(p: DeviceContextMenuProps) {
  useEffect(() => {
    const fn = () => p.onClose()
    window.addEventListener('click', fn)
    window.addEventListener('contextmenu', fn)
    return () => {
      window.removeEventListener('click', fn)
      window.removeEventListener('contextmenu', fn)
    }
  }, [p.onClose])

  const left = Math.min(p.x, window.innerWidth - 220)
  const top = Math.min(p.y, window.innerHeight - 380)

  return (
    <div
      className="ctx-menu"
      style={{ left, top }}
      onClick={(e) => e.stopPropagation()}
      onContextMenu={(e) => e.preventDefault()}
    >
      <div className="ctx-title">
        {p.device.deviceNo ? `#${p.device.deviceNo} ` : ''}
        {p.device.alias || p.device.model || p.device.id}
        {p.selectedCount > 1 ? ` (已选 ${p.selectedCount} 台)` : ''}
      </div>
      <button className="ctx-item" onClick={() => { p.onOpenControl(); p.onClose() }}>
        打开大屏操控
      </button>
      {p.selectedCount > 1 && (
        <button className="ctx-item" onClick={() => { p.onBatchOpen(); p.onClose() }}>
          批量打开 ({p.selectedCount} 台)
        </button>
      )}
      <button className="ctx-item" onClick={() => { p.onRefresh(); p.onClose() }}>
        刷新列表
      </button>
      <div className="ctx-sep" />
      <button className="ctx-item" onClick={() => { p.onBulkNo(); p.onClose() }}>
        {p.selectedCount > 1 ? '批量修改序号' : '修改序号'}
      </button>
      <button className="ctx-item" onClick={() => { p.onBulkRemark(); p.onClose() }}>
        {p.selectedCount > 1 ? '批量修改备注' : '修改备注'}
      </button>
      <div className="ctx-sub-wrap">
        <div className="ctx-item ctx-has-sub">移动分组 ▸</div>
        <div className="ctx-submenu">
          {p.groups.map((g) => (
            <button
              key={g.id}
              className={`ctx-item ${p.device.groupId === g.id ? 'active' : ''}`}
              onClick={() => { p.onMoveGroup(g.id); p.onClose() }}
            >
              {g.name}
            </button>
          ))}
        </div>
      </div>
      <button className="ctx-item" onClick={() => { p.onBootScript(); p.onClose() }}>
        开机脚本设置
      </button>
      <div className="ctx-sep" />
      <button className="ctx-item" onClick={() => { p.onFileManager(); p.onClose() }}>
        双栏文件管理
      </button>
      <button className="ctx-item" onClick={() => { p.onTextDistribute(); p.onClose() }}>
        文本分发
      </button>
      <button className="ctx-item" onClick={() => { p.onToggleAddress(); p.onClose() }}>
        {p.showAddress ? '隐藏地址' : '显示地址'}
      </button>
      <button className="ctx-item" onClick={() => { p.onProvision(); p.onClose() }}>
        一键烧录 / 远程调试
      </button>
      <div className="ctx-sep" />
      <button className="ctx-item danger" onClick={() => { p.onDelete(); p.onClose() }}>
        删除设备
      </button>
    </div>
  )
}

export interface GroupContextMenuProps {
  x: number
  y: number
  group: DeviceGroup
  canMoveUp: boolean
  canMoveDown: boolean
  onClose: () => void
  onRename: () => void
  onMoveUp: () => void
  onMoveDown: () => void
  onClear: () => void
  onDelete: () => void
}

export function GroupContextMenu(p: GroupContextMenuProps) {
  useEffect(() => {
    const fn = () => p.onClose()
    window.addEventListener('click', fn)
    window.addEventListener('contextmenu', fn)
    return () => {
      window.removeEventListener('click', fn)
      window.removeEventListener('contextmenu', fn)
    }
  }, [p.onClose])

  const left = Math.min(p.x, window.innerWidth - 180)
  const top = Math.min(p.y, window.innerHeight - 220)
  const isDefault = p.group.id === 'default'

  return (
    <div
      className="ctx-menu"
      style={{ left, top }}
      onClick={(e) => e.stopPropagation()}
      onContextMenu={(e) => e.preventDefault()}
    >
      <div className="ctx-title">{p.group.name}</div>
      <button className="ctx-item" disabled={isDefault} onClick={() => { p.onRename(); p.onClose() }}>
        重命名分组
      </button>
      <button className="ctx-item" disabled={!p.canMoveUp} onClick={() => { p.onMoveUp(); p.onClose() }}>
        上移分组
      </button>
      <button className="ctx-item" disabled={!p.canMoveDown} onClick={() => { p.onMoveDown(); p.onClose() }}>
        下移分组
      </button>
      <div className="ctx-sep" />
      <button className="ctx-item" disabled={isDefault} onClick={() => { p.onClear(); p.onClose() }}>
        清空分组（移回默认）
      </button>
      <button className="ctx-item danger" disabled={isDefault} onClick={() => { p.onDelete(); p.onClose() }}>
        删除分组
      </button>
    </div>
  )
}

export interface UserMenuDropdownProps {
  cloud: CloudConfig
  settings: GlobalSettings
  onClose: () => void
  onToggleTheme: () => void
  onOpenSettings: () => void
  onOpenNetwork: () => void
  onOpenCloud: () => void
  onLogout: () => void
}

export function UserMenuDropdown(p: UserMenuDropdownProps) {
  useEffect(() => {
    const fn = () => p.onClose()
    window.addEventListener('click', fn)
    return () => window.removeEventListener('click', fn)
  }, [p.onClose])

  return (
    <div className="user-dropdown" onClick={(e) => e.stopPropagation()}>
      <div className="user-dd-head">
        <div className="user-dd-name">{p.cloud.username || '本地单机模式'}</div>
        <div className="user-dd-plan">
          {p.cloud.plan ? `会员方案：${p.cloud.plan}` : '未登录云端（本地全功能可用）'}
        </div>
      </div>
      <div className="ctx-sep" />
      <button className="ctx-item" onClick={() => { p.onToggleTheme(); p.onClose() }}>
        {p.settings.theme === 'dark' ? '切换亮色主题' : '切换暗色主题'}
      </button>
      <button className="ctx-item" onClick={() => { p.onOpenSettings(); p.onClose() }}>
        全局设置（画质 / 同步 / 快捷键）
      </button>
      <button className="ctx-item" onClick={() => { p.onOpenNetwork(); p.onClose() }}>
        网络设置（6 种连接模式）
      </button>
      <button className="ctx-item" onClick={() => { p.onOpenCloud(); p.onClose() }}>
        云转配置 / 账号登录与卡密
      </button>
      {p.cloud.username && (
        <>
          <div className="ctx-sep" />
          <button className="ctx-item danger" onClick={() => { p.onLogout(); p.onClose() }}>
            退出登录
          </button>
        </>
      )}
    </div>
  )
}
