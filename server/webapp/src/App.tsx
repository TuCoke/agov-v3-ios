import { useEffect } from 'react'
import { useStore } from './store'
import { Header } from './components/Header'
import { Sidebar } from './components/Sidebar'
import { BatchBar } from './components/BatchBar'
import { DeviceGrid } from './components/DeviceGrid'
import { Scripts } from './components/Scripts'
import { LogPanel } from './components/LogPanel'
import { Footer } from './components/Footer'
import { DeviceDetail } from './components/DeviceDetail'
import { Settings } from './components/Settings'

function Placeholder({ title, desc }: { title: string; desc: string }) {
  return (
    <main>
      <div className="empty" style={{ marginTop: 40 }}>
        <div style={{ fontSize: 16, fontWeight: 700, marginBottom: 8 }}>{title}</div>
        {desc}
      </div>
    </main>
  )
}

export function App() {
  const connect = useStore((s) => s.connect)
  const view = useStore((s) => s.view)
  const openId = useStore((s) => s.openId)
  const settingsOpen = useStore((s) => s.settingsOpen)

  useEffect(() => {
    connect()
  }, [connect])

  return (
    <div className="app-shell">
      <Sidebar />
      <div className="main-col">
        <Header />
        {view === 'devices' && (
          <>
            <BatchBar />
            <DeviceGrid />
            <LogPanel />
          </>
        )}
        {view === 'scripts' && <Scripts />}
        {view === 'content' && <Placeholder title="内容管理" desc="素材/数据表(标题+正文+图,一行一条),喂给脚本的变量槽。即将上线。" />}
        {view === 'tasks' && <Placeholder title="任务" desc="脚本 × 内容表 × 设备集 → 批量跑 + 进度墙。即将上线。" />}
        <Footer />
      </div>
      {openId && <DeviceDetail />}
      {settingsOpen && <Settings />}
    </div>
  )
}
