import { useEffect } from 'react'
import { useStore, inTauri } from './store'
import { Header } from './components/Header'
import { Sidebar } from './components/Sidebar'
import { BatchBar } from './components/BatchBar'
import { DeviceGrid } from './components/DeviceGrid'
import { GlobalChat } from './components/GlobalChat'
import { Automation } from './components/Automation'
import { LogPanel } from './components/LogPanel'
import { Footer } from './components/Footer'
import { DeviceDetail } from './components/DeviceDetail'
import { Settings } from './components/Settings'
import { Members } from './components/Members'
import { Customers } from './components/Customers'
import { Tokens } from './components/Tokens'
import { Audit } from './components/Audit'
import { Flash } from './components/Flash'
import { KernelUpdate } from './components/KernelUpdate'
import { ShellRun } from './components/ShellRun'
import { Materials } from './components/Materials'
import { Tasks } from './components/Tasks'
import { Models } from './components/Models'
import { TokenGate } from './components/TokenGate'

export function App() {
  const connect = useStore((s) => s.connect)
  const view = useStore((s) => s.view)
  const openId = useStore((s) => s.openId)
  const settingsOpen = useStore((s) => s.settingsOpen)
  const kernelOpen = useStore((s) => s.kernelOpen)
  const shellOpen = useStore((s) => s.shellOpen)
  const setShellOpen = useStore((s) => s.setShellOpen)
  const setKernelOpen = useStore((s) => s.setKernelOpen)

  const loadIdentity = useStore((s) => s.loadIdentity)

  useEffect(() => {
    connect()
    void loadIdentity() // 菜单和按钮显隐都依赖它,进来先拉一次
  }, [connect, loadIdentity])

  return (
    <TokenGate>
    <div className="app-shell">
      <Sidebar />
      <div className="main-col">
        <Header />
        {view === 'devices' && (
          <>
            <BatchBar />
            <DeviceGrid />
            {/* 群发指令坞放在网格【下面、日志上面】:勾选在上、说话在下,
                视线和操作顺序一致(先挑人再派活)。它自己可收起,不占地方。 */}
            <GlobalChat />
            <LogPanel />
          </>
        )}
        {view === 'scripts' && <Automation />}
        {view === 'content' && <Materials />}
        {view === 'tasks' && <Tasks />}
        {view === 'members' && <Members />}
        {view === 'customers' && <Customers />}
        {view === 'tokens' && <Tokens />}
        {view === 'models' && <Models />}
        {view === 'audit' && <Audit />}
        {/* 【装机页切走时只隐藏,不卸载】。
            卸载会把这一批的进度、日志、事件监听全清掉,而 Rust 那边【还在装】——
            切回来看到的是"插上手机"第一屏,人会以为没在跑,于是又点一次装同一台。
            其它页面无所谓,它们的状态丢了重新拉一次就有。 */}
        {inTauri() && (
          <div style={{ display: view === 'flash' ? 'contents' : 'none' }}>
            <Flash />
          </div>
        )}
        <Footer />
      </div>
      {openId && <DeviceDetail />}
      {settingsOpen && <Settings />}
      {kernelOpen && <KernelUpdate onClose={() => setKernelOpen(false)} />}
      {shellOpen && <ShellRun onClose={() => setShellOpen(false)} />}
    </div>
    </TokenGate>
  )
}
