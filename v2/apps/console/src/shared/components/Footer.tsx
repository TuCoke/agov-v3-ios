import { useStore, serverLabel } from '../../app/store'

export function Footer() {
  const { conn, devices, selected, traffic, settings } = useStore()
  const state = conn === 'open' ? '正常' : conn === 'connecting' ? '连接中…' : '已断开'
  const color = conn === 'open' ? 'var(--ok)' : conn === 'closed' ? 'var(--off)' : 'var(--dim)'
  return (
    <footer>
      <span>状态: <b style={{ color }}>{state}</b></span>
      <span>在线AI员工: <b>{devices.length}</b></span>
      <span>已选: <b>{selected.size}</b></span>
      {/* 【不能用 location.host】。网页版里它恰好就是服务端(页面由服务端托管),
          但客户端壳里它是 tauri.localhost —— app 自己的来源,不是你连的那台。
          这一栏存在的意义就是"我现在连的是哪儿",显示错了比不显示更坏。 */}
      <span>服务端: <b>{serverLabel(settings)}</b></span>
      <span className="traffic">实时流量: <b>{traffic}</b></span>
      <span>版本: v0.2-react</span>
    </footer>
  )
}
