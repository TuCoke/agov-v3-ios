import { useEffect } from 'react'
import { useStore } from './store'
import { Header } from './components/Header'
import { Sidebar } from './components/Sidebar'
import { BatchBar } from './components/BatchBar'
import { DeviceGrid } from './components/DeviceGrid'
import { Automation } from './components/Automation'
import { LogPanel } from './components/LogPanel'
import { Footer } from './components/Footer'
import { DeviceDetail } from './components/DeviceDetail'
import { Settings } from './components/Settings'
import { Materials } from './components/Materials'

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
        {view === 'scripts' && <Automation />}
        {view === 'content' && <Materials />}
        <Footer />
      </div>
      {openId && <DeviceDetail />}
      {settingsOpen && <Settings />}
    </div>
  )
}
