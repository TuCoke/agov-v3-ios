import { useEffect } from 'react'
import { useStore } from './store'
import { Header } from './components/Header'
import { DeviceGrid } from './components/DeviceGrid'
import { LogPanel } from './components/LogPanel'
import { Footer } from './components/Footer'
import { DeviceDetail } from './components/DeviceDetail'

export function App() {
  const connect = useStore((s) => s.connect)
  const openId = useStore((s) => s.openId)

  useEffect(() => {
    connect()
  }, [connect])

  return (
    <div className="app">
      <Header />
      <DeviceGrid />
      <LogPanel />
      <Footer />
      {openId && <DeviceDetail />}
    </div>
  )
}
