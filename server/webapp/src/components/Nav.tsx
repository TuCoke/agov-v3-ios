import { useStore, type View } from '../store'

const TABS: { k: View; label: string }[] = [
  { k: 'devices', label: '设备' },
  { k: 'scripts', label: '脚本' },
  { k: 'content', label: '内容' },
  { k: 'tasks', label: '任务' },
]

// 后台四块导航:设备 / 脚本 / 内容 / 任务
export function Nav() {
  const view = useStore((s) => s.view)
  const setView = useStore((s) => s.setView)
  return (
    <nav className="nav">
      {TABS.map((t) => (
        <button key={t.k} className={'navtab' + (view === t.k ? ' on' : '')} onClick={() => setView(t.k)}>
          {t.label}
        </button>
      ))}
    </nav>
  )
}
