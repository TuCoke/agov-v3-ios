import { useStore, type View } from '../../app/store'

const TABS: { k: View; label: string }[] = [
  { k: 'devices', label: '设备' },
  { k: 'scripts', label: '自动化' },
  { k: 'content', label: '内容' },
]

// 后台导航:设备 / 脚本 / 内容。
// 没有单独的「任务」页 —— 任务就长在设备页上(勾选设备 → 跑脚本,进度显示在卡片角标),
// 否则为了看"这台在跑什么"要在两个页面之间来回切,很别扭。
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
