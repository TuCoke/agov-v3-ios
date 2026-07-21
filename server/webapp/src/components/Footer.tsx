import { useStore } from '../store'

export function Footer() {
  const { conn, devices, selected, traffic } = useStore()
  const state = conn === 'open' ? '正常' : conn === 'connecting' ? '连接中…' : '已断开'
  const color = conn === 'open' ? 'var(--ok)' : conn === 'closed' ? 'var(--off)' : 'var(--dim)'
  return (
    <footer>
      <span>状态: <b style={{ color }}>{state}</b></span>
      <span>在线设备: <b>{devices.length}</b></span>
      <span>已选: <b>{selected.size}</b></span>
      <span>服务端: <b>{location.host}</b></span>
      <span className="traffic">实时流量: <b>{traffic}</b></span>
      <span>版本: v0.2-react</span>
    </footer>
  )
}
